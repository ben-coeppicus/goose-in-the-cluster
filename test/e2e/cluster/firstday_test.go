//go:build e2e_cluster

package cluster

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// First Day on the Job: a bad ConfigMap value crash-loops hello-goose; the
// player corrects it and restarts the rollout.
func TestFirstDayOnTheJob(t *testing.T) {
	g := start(t, "first-day-on-the-job", "onboarding")
	ctx := context.Background()

	// The clue is real: the container exits 2 and the pod is not running.
	eventually(t, 3*time.Minute, "hello-goose to crash with exit code 2", func() string {
		var pods corev1.PodList
		_ = g.k.List(ctx, &pods, client.InNamespace("onboarding"), client.MatchingLabels{"app": "hello-goose"})
		for _, p := range pods.Items {
			for _, cs := range p.Status.ContainerStatuses {
				if t := cs.LastTerminationState.Terminated; t != nil && t.ExitCode == 2 {
					return ""
				}
				if w := cs.State.Terminated; w != nil && w.ExitCode == 2 {
					return ""
				}
			}
		}
		return "no container has exited with code 2 yet"
	})
	g.assertNotVerified("fix", "confirm")

	// The player's fix: correct the value, then restart the rollout.
	var cm corev1.ConfigMap
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "onboarding", Name: "hello-config"}, &cm); err != nil {
		t.Fatal(err)
	}
	cm.Data["STARTUP_ARG"] = "--greet=world"
	if err := g.k.Update(ctx, &cm); err != nil {
		t.Fatal(err)
	}
	var d appsv1.Deployment
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "onboarding", Name: "hello-goose"}, &d); err != nil {
		t.Fatal(err)
	}
	if d.Spec.Template.Annotations == nil {
		d.Spec.Template.Annotations = map[string]string{}
	}
	d.Spec.Template.Annotations["kubectl.kubernetes.io/restartedAt"] = time.Now().Format(time.RFC3339)
	if err := g.k.Update(ctx, &d); err != nil {
		t.Fatal(err)
	}

	g.verify(3*time.Minute, "diagnose", "fix", "confirm")
}
