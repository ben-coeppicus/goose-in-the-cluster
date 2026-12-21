package staging

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// applyModule creates namespaces, manifests and role RBAC templates.
func (s *Service) applyModule(ctx context.Context, m module.Module, namespaces []string, opt Options) error {
	for _, ns := range namespaces {
		if err := s.ensureNamespace(ctx, ns); err != nil {
			return err
		}
	}
	for _, mf := range m.Staging.LiveManifests(opt.Folded) {
		if err := s.applyManifest(ctx, mf); err != nil {
			return fmt.Errorf("stage %s/%s: %w", mf.Kind, mf.Name, err)
		}
	}
	for roleID, ref := range m.Staging.RBAC {
		if err := s.applyRBAC(ctx, roleID, ref, namespaces); err != nil {
			return fmt.Errorf("stage rbac for %s: %w", roleID, err)
		}
	}
	for _, rc := range m.Staging.RoleClues {
		if err := access.ApplyRoleClue(ctx, s.client, access.RoleClue{
			Name: rc.ID, Namespace: rc.Namespace, RoleID: rc.Role, Data: rc.Data, ManagedBy: "game",
		}); err != nil {
			return fmt.Errorf("stage role clue %s: %w", rc.ID, err)
		}
	}
	return nil
}

func (s *Service) ensureNamespace(ctx context.Context, ns string) error {
	obj := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{
		Name: ns, Labels: map[string]string{cluster.PlayAreaLabel: "true", cluster.ManagedByLabel: "game"},
	}}
	err := s.client.Create(ctx, obj)
	if errors.IsAlreadyExists(err) {
		return nil
	}
	return err
}

func (s *Service) applyManifest(ctx context.Context, mf module.Manifest) error {
	obj := &unstructured.Unstructured{Object: map[string]any{}}
	obj.SetAPIVersion(mf.APIVersion)
	obj.SetKind(mf.Kind)
	obj.SetName(mf.Name)
	if mf.Namespace != "" {
		obj.SetNamespace(mf.Namespace)
	}
	labels := map[string]string{cluster.ManagedByLabel: "game"}
	obj.SetLabels(labels)
	if mf.Kind == "Secret" {
		stampSecretFingerprint(obj, mf.Spec)
	}
	switch {
	case topLevelBody[mf.Kind]:
		for k, v := range mf.Spec {
			obj.Object[k] = v
		}
	case specBody[mf.Kind]:
		obj.Object["spec"] = mf.Spec
	default:
		return fmt.Errorf("unsupported manifest kind %q (%s %s): add it to topLevelBody or specBody", mf.Kind, mf.Namespace, mf.Name)
	}
	return s.apply(ctx, obj)
}

// topLevelBody lists the kinds whose fields live at the top level of the
// object (data, rules, subjects, ...) rather than under `spec`. A module
// manifest's `spec:` is the object body: for these kinds it is merged into
// the object; for the kinds in specBody it becomes the object's real `spec`.
// Any other kind is refused rather than guessed at.
var topLevelBody = map[string]bool{
	"ConfigMap": true, "Secret": true, "ServiceAccount": true,
	"Role": true, "ClusterRole": true, "RoleBinding": true, "ClusterRoleBinding": true,
}

// specBody lists the kinds whose manifest `spec:` is the object's real spec.
var specBody = map[string]bool{
	"Pod": true, "Deployment": true, "StatefulSet": true, "DaemonSet": true, "ReplicaSet": true,
	"Job": true, "CronJob": true, "Service": true, "Ingress": true, "NetworkPolicy": true,
	"HorizontalPodAutoscaler": true, "PodDisruptionBudget": true, "PersistentVolumeClaim": true,
	"ResourceQuota": true, "LimitRange": true,
}

// apply stages an object idempotently: create when absent, update when present.
// Create-or-update works against both real clusters and the fake client (which
// does not support server-side apply of unstructured objects).
func (s *Service) apply(ctx context.Context, obj *unstructured.Unstructured) error {
	existing := &unstructured.Unstructured{}
	existing.SetGroupVersionKind(obj.GroupVersionKind())
	err := s.client.Get(ctx, client.ObjectKeyFromObject(obj), existing)
	if errors.IsNotFound(err) {
		return s.client.Create(ctx, obj)
	}
	if err != nil {
		return err
	}
	obj.SetResourceVersion(existing.GetResourceVersion())
	return s.client.Update(ctx, obj)
}

// stampSecretFingerprint annotates a staged Secret with the fingerprint of its
// original data, so the verifier can tell a real rotation (the data changed)
// from an untouched leaked credential.
func stampSecretFingerprint(obj *unstructured.Unstructured, spec map[string]any) {
	sd, _ := spec["stringData"].(map[string]any)
	data := make(map[string]string, len(sd))
	for k, v := range sd {
		data[k] = fmt.Sprint(v)
	}
	ann := obj.GetAnnotations()
	if ann == nil {
		ann = map[string]string{}
	}
	ann[cluster.OriginalHashAnnotation] = cluster.FingerprintStrings(data)
	ann[cluster.OriginalKeyHashesAnnotation] = cluster.KeyHashesStrings(data)
	obj.SetAnnotations(ann)
}
