//go:build e2e_cluster

package cluster

import (
	"context"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// floodJob runs the staged telemetry-generator CronJob once, now.
func (g *game) floodJob(name string) {
	g.t.Helper()
	ctx := context.Background()
	var cj batchv1.CronJob
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "featherworks", Name: "telemetry-generator"}, &cj); err != nil {
		g.t.Fatal(err)
	}
	job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "featherworks"}, Spec: cj.Spec.JobTemplate.Spec}
	if err := g.k.Create(ctx, job); err != nil {
		g.t.Fatal(err)
	}
}

func (g *game) stopJob(name string) {
	bg := metav1.DeletePropagationBackground
	_ = g.k.Delete(context.Background(), &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: "featherworks"}}, &client.DeleteOptions{PropagationPolicy: &bg})
}

func (g *game) ingestPods() []corev1.Pod {
	var pods corev1.PodList
	_ = g.k.List(context.Background(), &pods, client.InNamespace("featherworks"), client.MatchingLabels{"app": "telemetry-ingest"})
	return pods.Items
}

func oomKilled(p corev1.Pod) bool {
	for _, cs := range p.Status.ContainerStatuses {
		if x := cs.LastTerminationState.Terminated; x != nil && x.Reason == "OOMKilled" {
			return true
		}
		if x := cs.State.Terminated; x != nil && x.Reason == "OOMKilled" {
			return true
		}
	}
	return false
}

func restarts(pods []corev1.Pod) (n int32) {
	for _, p := range pods {
		for _, cs := range p.Status.ContainerStatuses {
			n += cs.RestartCount
		}
	}
	return n
}

// Fleet Fever: the scheduled telemetry flood really OOM-kills a 64Mi ingest;
// the player right-sizes it and the ingest survives the next flood.
func TestFleetFever(t *testing.T) {
	g := start(t, "fleet-fever", "featherworks")
	ctx := context.Background()
	t.Cleanup(func() { g.stopJob("flood-1"); g.stopJob("flood-2") })

	eventually(t, 3*time.Minute, "ingest and registry ready", func() string {
		for _, n := range []string{"telemetry-ingest", "fleet-registry"} {
			var d appsv1.Deployment
			if err := g.k.Get(ctx, client.ObjectKey{Namespace: "featherworks", Name: n}, &d); err != nil || d.Status.ReadyReplicas < 1 {
				return n + " not ready"
			}
		}
		return ""
	})

	// The surge: a real flood OOM-kills the 64Mi ingest.
	g.floodJob("flood-1")
	eventually(t, 4*time.Minute, "telemetry-ingest to be OOMKilled by the flood", func() string {
		for _, p := range g.ingestPods() {
			if oomKilled(p) {
				return ""
			}
		}
		return "no OOMKilled yet"
	})
	g.assertNotVerified("restore-ingest", "right-size", "survive-flood")
	g.stopJob("flood-1")

	// The fix: right-size the memory (what the hints say), then wait for a stable pod.
	var d appsv1.Deployment
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "featherworks", Name: "telemetry-ingest"}, &d); err != nil {
		t.Fatal(err)
	}
	c := &d.Spec.Template.Spec.Containers[0]
	c.Resources.Requests[corev1.ResourceMemory] = resource.MustParse("256Mi")
	c.Resources.Limits[corev1.ResourceMemory] = resource.MustParse("512Mi")
	if err := g.k.Update(ctx, &d); err != nil {
		t.Fatal(err)
	}
	var baseline int32
	eventually(t, 3*time.Minute, "a single stable ingest pod on the new limits", func() string {
		pods := g.ingestPods()
		live := 0
		for _, p := range pods {
			if p.DeletionTimestamp != nil {
				continue
			}
			live++
			if p.Spec.Containers[0].Resources.Limits.Memory().Value() != 512<<20 {
				return "old pod still present"
			}
			for _, cs := range p.Status.ContainerStatuses {
				if cs.State.Running == nil || time.Since(cs.State.Running.StartedAt.Time) < 15*time.Second {
					return "new pod not stable yet"
				}
			}
		}
		if live != 1 {
			return "rollout not finished"
		}
		baseline = restarts(pods)
		return ""
	})

	// The next surge: with 512Mi the ingest rides out a whole flush window.
	g.floodJob("flood-2")
	time.Sleep(100 * time.Second)
	if now := restarts(g.ingestPods()); now != baseline {
		t.Fatalf("ingest restarted during the second flood (restarts %d -> %d); 512Mi should hold", baseline, now)
	}
	g.verify(2*time.Minute, "restore-ingest", "right-size", "survive-flood")
}
