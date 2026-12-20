package chaos

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"

	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

// applyEffect interprets the incident effect against the real cluster.
func (e *Engine) applyEffect(ctx context.Context, in pkgchaos.Incident) (string, error) {
	eff := in.Effect
	p := eff.Params
	ns, name := p["namespace"], p["name"]
	target := fmt.Sprintf("%s/%s/%s", ns, effKindResource(eff.Kind), name)
	switch eff.Kind {
	case "scaleDown":
		replicas := int64(0)
		if r, ok := p["replicas"]; ok {
			_, _ = fmt.Sscanf(r, "%d", &replicas)
		}
		obj := &unstructured.Unstructured{Object: map[string]any{}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"})
		obj.SetName(name)
		obj.SetNamespace(ns)
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, obj); err != nil {
			return target, err
		}
		_ = unstructured.SetNestedField(obj.Object, replicas, "spec", "replicas")
		return target, e.client.Update(ctx, obj)
	case "deletePod":
		pod := &corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Delete(ctx, pod); err != nil && !errors.IsNotFound(err) {
			return target, err
		}
		return target, nil
	case "badConfig":
		cm := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, cm); err != nil {
			return target, err
		}
		if cm.Data == nil {
			cm.Data = map[string]string{}
		}
		cm.Data["GOOSE_SABOTAGE"] = "true"
		return target, e.client.Update(ctx, cm)
	case "leakSecret":
		secret := &corev1.Secret{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: ns}}
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, secret); err != nil {
			return target, err
		}
		if secret.Annotations == nil {
			secret.Annotations = map[string]string{}
		}
		secret.Annotations["goose.dev/leaked"] = "true"
		return target, e.client.Update(ctx, secret)
	case "overpermissiveRBAC":
		obj := &unstructured.Unstructured{Object: map[string]any{}}
		obj.SetGroupVersionKind(schema.GroupVersionKind{Group: "rbac.authorization.k8s.io", Version: "v1", Kind: "Role"})
		obj.SetName(name)
		obj.SetNamespace(ns)
		if err := e.client.Get(ctx, types.NamespacedName{Namespace: ns, Name: name}, obj); err != nil {
			return target, err
		}
		_ = unstructured.SetNestedSlice(obj.Object, []any{map[string]any{
			"apiGroups": []any{"*"}, "resources": []any{"*"}, "verbs": []any{"*"},
		}}, "rules")
		return target, e.client.Update(ctx, obj)
	case "falseLog":
		return target, e.plantFalseLog(ctx, in)
	case "dnsTrouble":
		return target, e.plantDNSTrouble(ctx, in)
	default:
		return target, nil
	}
}

func effKindResource(kind string) string {
	switch kind {
	case "scaleDown":
		return "Deployment"
	case "deletePod":
		return "Pod"
	case "badConfig":
		return "ConfigMap"
	case "leakSecret":
		return "Secret"
	case "overpermissiveRBAC":
		return "Role"
	case "falseLog", "dnsTrouble":
		return "Deployment" // the workload the clue or outage points at
	default:
		return "Resource"
	}
}

func withTarget(params map[string]string, target string) map[string]string {
	out := map[string]string{}
	for k, v := range params {
		out[k] = v
	}
	// target is namespace/kind/name
	parts := strings.Split(target, "/")
	if len(parts) == 3 {
		out["namespace"], out["name"] = parts[0], parts[2]
	}
	return out
}
