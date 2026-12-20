package chaos

import (
	"context"
	"sort"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// restartedAtAnnotation is what `kubectl rollout restart` sets on the pod template.
const restartedAtAnnotation = "kubectl.kubernetes.io/restartedAt"

// deletePodFor deletes the pod called name or, when no such pod exists (the
// content names the workload, not a generated pod name), one pod of the
// workload labelled app=<name> — a Ready one first. Finding nothing to delete
// is not an error: the goose simply swung at air.
func (e *Engine) deletePodFor(ctx context.Context, ns, name string) error {
	pod := &corev1.Pod{}
	err := e.client.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, pod)
	if errors.IsNotFound(err) {
		var list corev1.PodList
		if err := e.client.List(ctx, &list, client.InNamespace(ns), client.MatchingLabels{"app": name}); err != nil {
			return err
		}
		if len(list.Items) == 0 {
			return nil
		}
		sort.SliceStable(list.Items, func(i, j int) bool { return podReady(list.Items[i]) && !podReady(list.Items[j]) })
		pod = &list.Items[0]
	} else if err != nil {
		return err
	}
	if err := e.client.Delete(ctx, pod); err != nil && !errors.IsNotFound(err) {
		return err
	}
	return nil
}

func podReady(p corev1.Pod) bool {
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

// restartDependents rolls every Deployment in ns whose pods read the ConfigMap
// (envFrom or volume), so a sabotaged value takes effect the way a real bad
// config does: on the next pod start.
func (e *Engine) restartDependents(ctx context.Context, ns, cmName string) error {
	var deps appsv1.DeploymentList
	if err := e.client.List(ctx, &deps, client.InNamespace(ns)); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range deps.Items {
		d := &deps.Items[i]
		if !usesConfigMap(d.Spec.Template.Spec, cmName) {
			continue
		}
		// A merge patch, not an Update: the Deployment controller rewrites
		// status constantly and a full Update from a listed copy can conflict.
		patch := client.MergeFrom(d.DeepCopy())
		if d.Spec.Template.Annotations == nil {
			d.Spec.Template.Annotations = map[string]string{}
		}
		d.Spec.Template.Annotations[restartedAtAnnotation] = now
		if err := e.client.Patch(ctx, d, patch); err != nil {
			return err
		}
	}
	return nil
}

func usesConfigMap(spec corev1.PodSpec, name string) bool {
	for _, c := range spec.Containers {
		for _, ef := range c.EnvFrom {
			if ef.ConfigMapRef != nil && ef.ConfigMapRef.Name == name {
				return true
			}
		}
	}
	for _, v := range spec.Volumes {
		if v.ConfigMap != nil && v.ConfigMap.Name == name {
			return true
		}
	}
	return false
}
