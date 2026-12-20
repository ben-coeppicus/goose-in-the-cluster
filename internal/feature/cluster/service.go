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

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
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

// Readiness runs operator-side cluster checks (FR-82).
func (s *Service) Readiness(ctx context.Context) (api.ReadinessReport, error) {
	rep := api.ReadinessReport{CheckedAt: time.Now().UTC(), Checks: []api.ReadinessCheck{}}
	add := func(name string, passed, required bool, detail string) {
		rep.Checks = append(rep.Checks, api.ReadinessCheck{
			Name: name, Passed: passed, Required: required, Detail: ptr.OrNil(detail),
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

// --- health helpers ---
