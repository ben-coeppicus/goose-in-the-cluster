// Package cluster watches the real play cluster — the game's source of truth
// (FR-16). It collects vitals (nodes, workloads, events), inventory and
// readiness from the isolated play area, and keeps a persisted time-series for
// charts. Monitoring is the scoring authority (FR-31).
package cluster

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// PlayAreaLabel marks namespaces inside the isolated play area (FR-10).
const PlayAreaLabel = "goose.dev/play-area"

// ManagedByLabel attributes a resource to the game or a player (FR-28 trail).
const ManagedByLabel = "goose.dev/managed-by"

// Service collects cluster truth.
type Service struct {
	client client.Client
	st     *store.Store
	bus    *events.Bus

	mu     sync.Mutex
	latest api.Vitals
	has    bool
}

// New builds the cluster service.
func New(c client.Client, st *store.Store, bus *events.Bus) *Service {
	return &Service{client: c, st: st, bus: bus}
}

// PlayNamespaces lists the isolated play-area namespaces.
func (s *Service) PlayNamespaces(ctx context.Context) ([]string, error) {
	var nsList corev1.NamespaceList
	if err := s.client.List(ctx, &nsList, client.MatchingLabels{PlayAreaLabel: "true"}); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(nsList.Items))
	for _, ns := range nsList.Items {
		out = append(out, ns.Name)
	}
	sort.Strings(out)
	return out, nil
}

// Collect gathers vitals, persists a sample, and emits cluster.vitals.
func (s *Service) Collect(ctx context.Context) (api.Vitals, error) {
	v := api.Vitals{
		CollectedAt: time.Now().UTC(), Overall: api.VitalsHealthHealthy,
		Nodes: []api.NodeVital{}, Workloads: []api.WorkloadVital{}, RecentEvents: []api.ClusterEvent{},
	}

	var nodes corev1.NodeList
	if err := s.client.List(ctx, &nodes); err == nil {
		for _, n := range nodes.Items {
			v.Nodes = append(v.Nodes, nodeVital(n))
		}
	}

	namespaces, err := s.PlayNamespaces(ctx)
	if err != nil {
		return v, apperr.Wrap(fmt.Errorf("list play namespaces: %w", err))
	}
	for _, ns := range namespaces {
		s.collectWorkloads(ctx, ns, &v)
		s.collectEvents(ctx, ns, &v)
	}

	v.Overall = overallHealth(v)
	s.cache(v)
	s.persist(ctx, v)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "cluster.vitals", Actor: "system",
		Payload: api.VitalsPayload{Vitals: v},
	})
	return v, nil
}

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
				DesiredReplicas: 1, ReadyReplicas: boolToInt(podReady(p)),
				Restarts: r, Health: podHealth(p), Issues: strSlicePtr(issues),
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

// Vitals returns the most recent vitals, collecting if none is cached.
func (s *Service) Vitals(ctx context.Context) (api.Vitals, error) {
	s.mu.Lock()
	if s.has {
		v := s.latest
		s.mu.Unlock()
		return v, nil
	}
	s.mu.Unlock()
	return s.Collect(ctx)
}

// Inventory lists resources inside the play area with attribution.
func (s *Service) Inventory(ctx context.Context) ([]api.InventoryItem, error) {
	namespaces, err := s.PlayNamespaces(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := []api.InventoryItem{}
	for _, ns := range namespaces {
		var pods corev1.PodList
		if err := s.client.List(ctx, &pods, client.InNamespace(ns)); err == nil {
			for _, p := range pods.Items {
				out = append(out, inventoryItem(ns, "Pod", p.Name, p.CreationTimestamp.Time, p.Labels))
			}
		}
		var deps appsv1.DeploymentList
		if err := s.client.List(ctx, &deps, client.InNamespace(ns)); err == nil {
			for _, d := range deps.Items {
				out = append(out, inventoryItem(ns, "Deployment", d.Name, d.CreationTimestamp.Time, d.Labels))
			}
		}
		var svcs corev1.ServiceList
		if err := s.client.List(ctx, &svcs, client.InNamespace(ns)); err == nil {
			for _, svc := range svcs.Items {
				out = append(out, inventoryItem(ns, "Service", svc.Name, svc.CreationTimestamp.Time, svc.Labels))
			}
		}
	}
	return out, nil
}

// Readiness runs operator-side cluster checks (FR-82).
func (s *Service) Readiness(ctx context.Context) (api.ReadinessReport, error) {
	rep := api.ReadinessReport{CheckedAt: time.Now().UTC(), Checks: []api.ReadinessCheck{}}
	add := func(name string, passed, required bool, detail string) {
		rep.Checks = append(rep.Checks, api.ReadinessCheck{
			Name: name, Passed: passed, Required: required, Detail: strPtr(detail),
		})
	}
	var nodes corev1.NodeList
	if err := s.client.List(ctx, &nodes); err != nil {
		add("cluster-reachable", false, true, err.Error())
	} else {
		add("cluster-reachable", true, true, fmt.Sprintf("%d node(s)", len(nodes.Items)))
		ready := 0
		for _, n := range nodes.Items {
			if nodeReady(n) {
				ready++
			}
		}
		add("nodes-ready", ready > 0, true, fmt.Sprintf("%d/%d ready", ready, len(nodes.Items)))
	}
	rep.Ready = true
	for _, c := range rep.Checks {
		if c.Required && !c.Passed {
			rep.Ready = false
		}
	}
	return rep, nil
}

// History returns a downsampled vitals time series.
func (s *Service) History(ctx context.Context, window string, resolution int) (api.VitalsHistory, error) {
	if resolution <= 0 {
		resolution = 15
	}
	dur := parseWindow(window)
	since := time.Now().UTC().Add(-dur)
	rows, err := s.st.Q.ListVitalsSince(ctx, since.Format(time.RFC3339))
	if err != nil {
		return api.VitalsHistory{}, apperr.Wrap(err)
	}
	h := api.VitalsHistory{Window: window, ResolutionSeconds: resolution, Series: []api.VitalsSeries{}}
	overall := api.VitalsSeries{Metric: "overall.health"}
	for _, r := range rows {
		t := parseTime(r.At)
		overall.Points = append(overall.Points, struct {
			Time  time.Time `json:"time"`
			Value float32   `json:"value"`
		}{Time: t, Value: healthScore(r.Overall)})
	}
	h.Series = append(h.Series, overall)
	return h, nil
}

// Trim removes old samples (call periodically).
func (s *Service) Trim(ctx context.Context, olderThan time.Duration) error {
	cutoff := time.Now().UTC().Add(-olderThan).Format(time.RFC3339)
	return apperr.Wrap(s.st.Q.TrimVitalsBefore(ctx, cutoff))
}

func (s *Service) cache(v api.Vitals) {
	s.mu.Lock()
	s.latest = v
	s.has = true
	s.mu.Unlock()
}

func (s *Service) persist(ctx context.Context, v api.Vitals) {
	_ = s.st.Q.InsertVitalsSample(ctx, storegen.InsertVitalsSampleParams{
		At: v.CollectedAt.Format(time.RFC3339), Overall: string(v.Overall), Sample: jsonx.ToString(v),
	})
}

// --- health helpers ---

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

func inventoryItem(ns, kind, name string, created time.Time, labels map[string]string) api.InventoryItem {
	managed := api.InventoryItemManagedByUnknown
	switch labels[ManagedByLabel] {
	case "game":
		managed = api.InventoryItemManagedByGame
	case "player":
		managed = api.InventoryItemManagedByPlayer
	}
	item := api.InventoryItem{
		Namespace: ns, Kind: kind, Name: name, CreatedAt: created.UTC(), ManagedBy: managed,
	}
	if len(labels) > 0 {
		item.Labels = &labels
	}
	return item
}

func parseWindow(w string) time.Duration {
	switch w {
	case "1h":
		return time.Hour
	case "run":
		return 24 * time.Hour
	default:
		return 15 * time.Minute
	}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func strSlicePtr(s []string) *[]string {
	if len(s) == 0 {
		return nil
	}
	return &s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
