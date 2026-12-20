package cluster

import (
	corev1 "k8s.io/api/core/v1"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func nodeVital(n corev1.Node) api.NodeVital {
	health := api.VitalsHealthHealthy
	conds := []string{}
	for _, c := range n.Status.Conditions {
		conds = append(conds, string(c.Type))
		if c.Type == corev1.NodeReady && c.Status != corev1.ConditionTrue {
			health = api.VitalsHealthCritical
		}
		if (c.Type == corev1.NodeMemoryPressure || c.Type == corev1.NodeDiskPressure || c.Type == corev1.NodePIDPressure) && c.Status == corev1.ConditionTrue {
			health = api.VitalsHealthDegraded
		}
	}
	return api.NodeVital{Name: n.Name, Health: health, Conditions: &conds}
}

func nodeReady(n corev1.Node) bool {
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func workloadHealth(ready, desired int) api.VitalsHealth {
	if desired == 0 {
		return api.VitalsHealthHealthy
	}
	if ready == 0 {
		return api.VitalsHealthCritical
	}
	if ready < desired {
		return api.VitalsHealthDegraded
	}
	return api.VitalsHealthHealthy
}

func podReady(p corev1.Pod) bool {
	if p.Status.Phase != corev1.PodRunning {
		return false
	}
	for _, c := range p.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func podHealth(p corev1.Pod) api.VitalsHealth {
	if p.Status.Phase == corev1.PodSucceeded || podReady(p) {
		return api.VitalsHealthHealthy
	}
	if p.Status.Phase == corev1.PodFailed {
		return api.VitalsHealthCritical
	}
	for _, cs := range p.Status.ContainerStatuses {
		if cs.State.Waiting != nil && (cs.State.Waiting.Reason == "CrashLoopBackOff" || cs.State.Waiting.Reason == "ImagePullBackOff") {
			return api.VitalsHealthCritical
		}
	}
	return api.VitalsHealthDegraded
}

func podIssues(p corev1.Pod) []string {
	var issues []string
	for _, cs := range p.Status.ContainerStatuses {
		if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
			issues = append(issues, cs.State.Waiting.Reason)
		}
		if cs.State.Terminated != nil && cs.State.Terminated.Reason != "" {
			issues = append(issues, cs.State.Terminated.Reason)
		}
	}
	return issues
}

func overallHealth(v api.Vitals) api.VitalsHealth {
	overall := api.VitalsHealthHealthy
	for _, n := range v.Nodes {
		overall = worse(overall, n.Health)
	}
	for _, w := range v.Workloads {
		overall = worse(overall, w.Health)
	}
	return overall
}

func worse(a, b api.VitalsHealth) api.VitalsHealth {
	rank := map[api.VitalsHealth]int{
		api.VitalsHealthHealthy: 0, api.VitalsHealthUnknown: 1,
		api.VitalsHealthDegraded: 2, api.VitalsHealthCritical: 3,
	}
	if rank[b] > rank[a] {
		return b
	}
	return a
}

func healthScore(h string) float32 {
	switch api.VitalsHealth(h) {
	case api.VitalsHealthHealthy:
		return 1
	case api.VitalsHealthDegraded:
		return 0.5
	case api.VitalsHealthCritical:
		return 0
	}
	return 0.25
}
