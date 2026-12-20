package chaos

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	apperr "github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

// Labels and annotations on cluster artifacts planted by the goose. They match
// the cluster feature's constants (kept local: the chaos engine does not
// import the cluster package).
const (
	playAreaLabel   = "goose.dev/play-area"
	managedByLabel  = "goose.dev/managed-by"
	managedByGoose  = "goose"
	incidentAnnot   = "goose.dev/incident"
	plantedKindAnno = "goose.dev/planted"
)

var nonDNSLabel = regexp.MustCompile(`[^a-z0-9-]+`)

// plantedName is the deterministic name of the artifact an incident plants, so
// applying twice is idempotent and undo can find it from the incident alone.
func plantedName(prefix, incidentID string) string {
	n := strings.Trim(nonDNSLabel.ReplaceAllString(strings.ToLower(incidentID), "-"), "-")
	name := prefix + "-" + n
	if len(name) > 63 {
		name = strings.TrimRight(name[:63], "-")
	}
	return name
}

func plantedMeta(name, ns, incidentID string) metav1.ObjectMeta {
	return metav1.ObjectMeta{
		Name: name, Namespace: ns,
		Labels:      map[string]string{managedByLabel: managedByGoose},
		Annotations: map[string]string{incidentAnnot: incidentID},
	}
}

// requirePlayArea refuses any namespace outside the isolated play area, so
// planted artifacts can never touch the rest of the cluster (FR-10).
func (e *Engine) requirePlayArea(ctx context.Context, ns string) error {
	var n corev1.Namespace
	if err := e.client.Get(ctx, types.NamespacedName{Name: ns}, &n); err != nil {
		if errors.IsNotFound(err) {
			return apperr.BadRequest(apperr.CodeInvalidRequest, "namespace is not part of the play area: "+ns)
		}
		return err
	}
	if n.Labels[playAreaLabel] != "true" {
		return apperr.BadRequest(apperr.CodeInvalidRequest, "namespace is not part of the play area: "+ns)
	}
	return nil
}

// plantFalseLog leaves a misleading log excerpt in a play-area ConfigMap that
// players can find with kubectl (FR-19). It never touches the real workload.
func (e *Engine) plantFalseLog(ctx context.Context, in pkgchaos.Incident) error {
	p := in.Effect.Params
	ns := p["namespace"]
	if ns == "" {
		return nil
	}
	if err := e.requirePlayArea(ctx, ns); err != nil {
		return err
	}
	if role := p["role"]; role != "" {
		return access.ApplyRoleClue(ctx, e.client, e.roleClue(in, role))
	}
	cm := &corev1.ConfigMap{
		ObjectMeta: plantedMeta(plantedName("goose-log", in.ID), ns, in.ID),
		Data:       map[string]string{"source": p["name"], "log": p["message"]},
	}
	cm.Annotations[plantedKindAnno] = "falseLog"
	return ignoreExists(e.client.Create(ctx, cm))
}

// roleClue is the role-only form of a false log (FR-69): a Secret readable
// only by the named role's group, via a per-role Role on that one name.
func (e *Engine) roleClue(in pkgchaos.Incident, role string) access.RoleClue {
	p := in.Effect.Params
	return access.RoleClue{
		Name: plantedName("goose-log", in.ID), Namespace: p["namespace"], RoleID: role,
		Data:        map[string]string{"source": p["name"], "log": p["message"]},
		ManagedBy:   managedByGoose,
		Annotations: map[string]string{incidentAnnot: in.ID, plantedKindAnno: "falseLog"},
	}
}

// plantDNSTrouble applies a reversible DNS breakage: a NetworkPolicy that
// blocks DNS egress for the named workload's pods (or the namespace when no
// name is given). Containing the incident deletes it.
func (e *Engine) plantDNSTrouble(ctx context.Context, in pkgchaos.Incident) error {
	p := in.Effect.Params
	ns := p["namespace"]
	if ns == "" {
		return nil
	}
	if err := e.requirePlayArea(ctx, ns); err != nil {
		return err
	}
	sel := metav1.LabelSelector{}
	if p["name"] != "" {
		sel.MatchLabels = map[string]string{"app": p["name"]}
	}
	np := &networkingv1.NetworkPolicy{
		ObjectMeta: plantedMeta(plantedName("goose-dns", in.ID), ns, in.ID),
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: sel,
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeEgress},
			// "Everything except port 53" as two port ranges per protocol.
			Egress: []networkingv1.NetworkPolicyEgressRule{{Ports: exceptDNSPorts()}},
		},
	}
	np.Annotations[plantedKindAnno] = "dnsTrouble"
	return ignoreExists(e.client.Create(ctx, np))
}

// exceptDNSPorts allows every TCP/UDP port but 53.
func exceptDNSPorts() []networkingv1.NetworkPolicyPort {
	var out []networkingv1.NetworkPolicyPort
	for _, proto := range []corev1.Protocol{corev1.ProtocolUDP, corev1.ProtocolTCP} {
		for _, r := range [][2]int32{{1, 52}, {54, 65535}} {
			port, end := intstr.FromInt32(r[0]), r[1]
			out = append(out, networkingv1.NetworkPolicyPort{Protocol: &proto, Port: &port, EndPort: &end})
		}
	}
	return out
}

func ignoreExists(err error) error {
	if errors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

// undoPlanted removes what applyEffect planted for the incident, if anything.
// Only objects labelled as goose-managed are ever deleted.
func (e *Engine) undoPlanted(ctx context.Context, in pkgchaos.Incident) error {
	ns := in.Effect.Params["namespace"]
	if ns == "" {
		return nil
	}
	var obj client.Object
	switch in.Effect.Kind {
	case "falseLog":
		if role := in.Effect.Params["role"]; role != "" {
			return access.RemoveRoleClue(ctx, e.client, e.roleClue(in, role))
		}
		obj = &corev1.ConfigMap{}
		obj.SetName(plantedName("goose-log", in.ID))
	case "dnsTrouble":
		obj = &networkingv1.NetworkPolicy{}
		obj.SetName(plantedName("goose-dns", in.ID))
	default:
		return nil
	}
	obj.SetNamespace(ns)
	if err := e.client.Get(ctx, client.ObjectKeyFromObject(obj), obj); err != nil {
		if errors.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("undo %s: %w", in.ID, err)
	}
	if obj.GetLabels()[managedByLabel] != managedByGoose {
		return nil
	}
	return client.IgnoreNotFound(e.client.Delete(ctx, obj))
}
