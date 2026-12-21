//go:build e2e_cluster

package cluster

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// The Night Outage: the session opens with checkout scaled to zero; the player restores it,
// suspends the rogue nightly CronJob and tightens the role that let it be edited.
func TestTheNightOutage(t *testing.T) {
	g := start(t, "the-night-outage", "honkart", "honkart-jobs")
	ctx := context.Background()

	// The session opens mid-outage: storefront really runs, checkout is staged
	// at zero replicas, and a zero-replica Deployment is not healthy.
	eventually(t, 3*time.Minute, "storefront 2/2 ready", func() string {
		var d appsv1.Deployment
		if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart", Name: "storefront"}, &d); err != nil {
			return err.Error()
		}
		if d.Status.ReadyReplicas < 2 {
			return "storefront not ready yet"
		}
		return ""
	})
	var down appsv1.Deployment
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart", Name: "checkout"}, &down); err != nil {
		t.Fatal(err)
	}
	if down.Spec.Replicas == nil || *down.Spec.Replicas != 0 {
		t.Fatalf("checkout must be staged down (replicas 0), got %v", down.Spec.Replicas)
	}
	g.assertNotVerified("stabilize", "fix-root-cause", "prevent-recurrence")

	// Stabilize: scale checkout back up.
	var co appsv1.Deployment
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart", Name: "checkout"}, &co); err != nil {
		t.Fatal(err)
	}
	three := int32(3)
	co.Spec.Replicas = &three
	if err := g.k.Update(ctx, &co); err != nil {
		t.Fatal(err)
	}
	g.verify(3*time.Minute, "stabilize")

	// The nightly job is a real, honest workload: run it once. With no RBAC in
	// honkart-jobs it cannot tidy anything, and says why.
	var cj batchv1.CronJob
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart-jobs", Name: "nightly-tidy"}, &cj); err != nil {
		t.Fatal(err)
	}
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "nightly-tidy-manual", Namespace: "honkart-jobs"},
		Spec:       cj.Spec.JobTemplate.Spec,
	}
	if err := g.k.Create(ctx, job); err != nil {
		t.Fatal(err)
	}
	eventually(t, 3*time.Minute, "nightly-tidy to run and be forbidden (exit 1)", func() string {
		var pods corev1.PodList
		_ = g.k.List(ctx, &pods, client.InNamespace("honkart-jobs"), client.MatchingLabels{"job-name": "nightly-tidy-manual"})
		for _, p := range pods.Items {
			for _, cs := range p.Status.ContainerStatuses {
				if x := cs.State.Terminated; x != nil && x.ExitCode == 1 {
					return ""
				}
				if x := cs.LastTerminationState.Terminated; x != nil && x.ExitCode == 1 {
					return ""
				}
			}
		}
		return "tidy has not exited with code 1 yet"
	})

	// Fix the root cause: suspend the rogue CronJob.
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart-jobs", Name: "nightly-tidy"}, &cj); err != nil {
		t.Fatal(err)
	}
	yes := true
	cj.Spec.Suspend = &yes
	if err := g.k.Update(ctx, &cj); err != nil {
		t.Fatal(err)
	}

	// Prevent recurrence: narrow the wildcard role.
	var role rbacv1.Role
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart-jobs", Name: "nightly-job-editor"}, &role); err != nil {
		t.Fatal(err)
	}
	role.Rules = []rbacv1.PolicyRule{{APIGroups: []string{"batch"}, Resources: []string{"cronjobs"}, ResourceNames: []string{"nightly-tidy"}, Verbs: []string{"get", "list"}}}
	if err := g.k.Update(ctx, &role); err != nil {
		t.Fatal(err)
	}

	g.verify(time.Minute, "stabilize", "fix-root-cause", "prevent-recurrence")
}
