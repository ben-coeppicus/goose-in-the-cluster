package scoring

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

const defaultBudget = 60 * time.Minute

// timeBudget mirrors the engine's time-pressure mapping (higher pressure =
// shorter budget, floor 15 min) so speed is scored against the same clock.
func (s *Service) timeBudget(ctx context.Context, run storegen.Run) time.Duration {
	m, err := s.content.InternalModule(ctx, run.ModuleSlug)
	if err != nil || m.DifficultyKnobs.TimePressure <= 0 {
		return defaultBudget
	}
	minutes := 120 - m.DifficultyKnobs.TimePressure
	if minutes < 15 {
		minutes = 15
	}
	return time.Duration(minutes) * time.Minute
}

// runEvidence gathers the flock-level monitored evidence for a run.
func (s *Service) runEvidence(ctx context.Context, run storegen.Run) (RunEvidence, error) {
	ev := RunEvidence{
		Started: timex.Parse(run.StartedAt), Solo: run.Solo != 0, Budget: s.timeBudget(ctx, run),
	}
	objs, err := s.st.Q.ListObjectivesByRun(ctx, run.ID)
	if err != nil {
		return ev, err
	}
	for _, o := range objs {
		if o.Secret != 0 { // the saboteur's secret objectives never count for the flock
			continue
		}
		f := ObjectiveFact{Weight: o.Weight, Progress: o.Progress, Verified: o.State == string(api.ObjectiveStateVerified)}
		if o.VerifiedAt != nil {
			f.VerifiedAt = timex.Parse(*o.VerifiedAt)
		}
		if f.Verified && f.VerifiedAt.IsZero() {
			f.VerifiedAt = ev.Started.Add(ev.Budget)
		}
		ev.Objectives = append(ev.Objectives, f)
	}
	alerts, err := s.st.Q.ListChaosAlerts(ctx, run.ID)
	if err != nil {
		return ev, err
	}
	for _, a := range alerts {
		f := AlertFact{FiredAt: timex.Parse(a.FiredAt)}
		if a.ContainedAt != nil {
			f.ContainedAt = timex.Parse(*a.ContainedAt)
		}
		ev.Alerts = append(ev.Alerts, f)
	}
	ev.Resources = s.resourceEvidence(ctx)
	return ev, nil
}

// resourceEvidence reads the latest persisted cluster vitals event.
func (s *Service) resourceEvidence(ctx context.Context) ResourceFact {
	rows, err := s.st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "cluster.vitals", Limit: 1})
	if err != nil || len(rows) == 0 {
		return ResourceFact{}
	}
	var p struct {
		Vitals api.Vitals `json:"vitals"`
	}
	if json.Unmarshal(jsonx.Raw(rows[0].Payload), &p) != nil {
		return ResourceFact{}
	}
	r := ResourceFact{Measured: true}
	for _, n := range p.Vitals.Nodes {
		r.Utilization = append(r.Utilization, float64(n.CpuPercent+n.MemoryPercent)/2)
	}
	for _, w := range p.Vitals.Workloads {
		r.Restarts += w.Restarts
		r.Desired += w.DesiredReplicas
		r.Ready += w.ReadyReplicas
	}
	return r
}
