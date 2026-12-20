package cluster

import (
	"context"
	"fmt"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Service) collectWorkloads(ctx context.Context, ns string, v *api.Vitals) {
	inNS := client.InNamespace(ns)
	var deps appsv1.DeploymentList
	if err := s.client.List(ctx, &deps, inNS); err == nil {
		for _, d := range deps.Items {
			desired := int32(1)
			if d.Spec.Replicas != nil {
				desired = *d.Spec.Replicas
			}
			v.Workloads = append(v.Workloads, api.WorkloadVital{
				Namespace: ns, Kind: "Deployment", Name: d.Name,
				DesiredReplicas: int(desired), ReadyReplicas: int(d.Status.ReadyReplicas),
				Health: workloadHealth(int(d.Status.ReadyReplicas), int(desired)),
			})
		}
	}
	var sts appsv1.StatefulSetList
	if err := s.client.List(ctx, &sts, inNS); err == nil {
		for _, d := range sts.Items {
			desired := int32(1)
			if d.Spec.Replicas != nil {
				desired = *d.Spec.Replicas
			}
			v.Workloads = append(v.Workloads, api.WorkloadVital{
				Namespace: ns, Kind: "StatefulSet", Name: d.Name,
				DesiredReplicas: int(desired), ReadyReplicas: int(d.Status.ReadyReplicas),
				Health: workloadHealth(int(d.Status.ReadyReplicas), int(desired)),
			})
		}
	}
	var pods corev1.PodList
	if err := s.client.List(ctx, &pods, inNS); err == nil {
		restarts := map[string]int{}
		for _, p := range pods.Items {
			r := 0
			for _, cs := range p.Status.ContainerStatuses {
				r += int(cs.RestartCount)
			}
			restarts[p.Name] = r
			issues := podIssues(p)
			v.Workloads = append(v.Workloads, api.WorkloadVital{
				Namespace: ns, Kind: "Pod", Name: p.Name,
				DesiredReplicas: 1, ReadyReplicas: dbx.BoolInt[int](podReady(p)),
				Restarts: r, Health: podHealth(p), Issues: ptr.SliceOrNil(issues),
			})
		}
	}
}

func (s *Service) collectEvents(ctx context.Context, ns string, v *api.Vitals) {
	var events corev1.EventList
	if err := s.client.List(ctx, &events, client.InNamespace(ns)); err != nil {
		return
	}
	for _, e := range events.Items {
		typ := api.Normal
		if e.Type == corev1.EventTypeWarning {
			typ = api.Warning
		}
		at := e.LastTimestamp.Time
		if at.IsZero() {
			at = e.CreationTimestamp.Time
		}
		v.RecentEvents = append(v.RecentEvents, api.ClusterEvent{
			Type: typ, Reason: e.Reason, Message: e.Message,
			ObjectRef: fmt.Sprintf("%s/%s/%s", e.InvolvedObject.Namespace, e.InvolvedObject.Kind, e.InvolvedObject.Name),
			At:        at.UTC(),
		})
	}
}
