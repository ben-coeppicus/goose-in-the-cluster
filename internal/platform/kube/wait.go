package kube

import (
	"context"
	"fmt"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// DeploymentReady reports whether a Deployment has fully rolled out: the
// controller observed the latest generation and all replicas are updated and
// available.
func DeploymentReady(d *appsv1.Deployment) bool {
	want := int32(1)
	if d.Spec.Replicas != nil {
		want = *d.Spec.Replicas
	}
	return d.Status.ObservedGeneration >= d.Generation &&
		d.Status.UpdatedReplicas >= want &&
		d.Status.AvailableReplicas >= want &&
		d.Status.Replicas <= want
}

// WaitDeploymentReady polls until the Deployment is fully rolled out or the
// timeout/context expires.
func WaitDeploymentReady(ctx context.Context, c client.Client, namespace, name string, timeout time.Duration) error {
	var last string
	err := wait.PollUntilContextTimeout(ctx, time.Second, timeout, true, func(ctx context.Context) (bool, error) {
		var d appsv1.Deployment
		if err := c.Get(ctx, types.NamespacedName{Namespace: namespace, Name: name}, &d); err != nil {
			last = err.Error()
			return false, nil // not found yet / transient
		}
		last = fmt.Sprintf("%d/%d available", d.Status.AvailableReplicas, d.Status.Replicas)
		return DeploymentReady(&d), nil
	})
	if err != nil {
		return fmt.Errorf("deployment %s/%s not ready (%s): %w", namespace, name, last, err)
	}
	return nil
}
