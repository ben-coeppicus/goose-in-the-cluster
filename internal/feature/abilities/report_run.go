package abilities

import (
	"context"
	"fmt"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// reportVitals summarizes current cluster vitals (SRE goose).
func reportVitals(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if s.vitals == nil {
		return s.needCluster()
	}
	v, err := s.vitals.Vitals(ctx)
	if err != nil {
		return err
	}
	var lines []string
	unhealthy := []string{}
	for _, w := range v.Workloads {
		if w.Health != api.VitalsHealthHealthy {
			unhealthy = append(unhealthy, w.Namespace+"/"+w.Name)
		}
		lines = append(lines, fmt.Sprintf("- `%s/%s`: %s, %d restart(s)", w.Namespace, w.Name, w.Health, w.Restarts))
	}
	for i, e := range v.RecentEvents {
		if i >= 5 {
			break
		}
		lines = append(lines, fmt.Sprintf("- event: %s %s", e.Reason, e.Message))
	}
	setReport(res, "Vitals Snapshot", fmt.Sprintf("Overall: **%s**.\n\n", v.Overall)+join("Workloads and recent events:", lines),
		map[string]any{"overall": string(v.Overall), "unhealthy": unhealthy})
	return nil
}

// reportClues orders the run's public evidence into a timeline: goose
// incidents, verified objectives and attributed actions (observability goose).
func reportClues(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	var lines []string
	alerts, _ := s.st.Q.ListChaosAlerts(ctx, a.run.ID)
	for i := len(alerts) - 1; i >= 0; i-- {
		al := alerts[i]
		lines = append(lines, fmt.Sprintf("- %s: incident **%s** (%s, %s)", al.FiredAt, al.Title, al.Layer, al.Status))
	}
	objs, _ := s.st.Q.ListVisibleObjectivesByRun(ctx, a.run.ID)
	for _, o := range objs {
		if o.State == "verified" && o.VerifiedAt != nil {
			lines = append(lines, fmt.Sprintf("- %s: objective verified: %s", *o.VerifiedAt, o.Title))
		}
	}
	lines = append(lines, trailLines(ctx, s, a.run.ID, 10)...)
	setReport(res, "Clue Trail", join("Timeline of what the evidence shows:", lines), nil)
	return nil
}

// reportChanges lists recent attributed changes (release goose / change record).
func reportChanges(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	setReport(res, "Change Record", join("Recent changes in the cluster:", trailLines(ctx, s, a.run.ID, 20)), nil)
	return nil
}

func trailLines(ctx context.Context, s *Service, runID string, limit int64) []string {
	entries, err := s.st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{RunID: runID, Limit: 1000})
	if err != nil {
		return nil
	}
	if int64(len(entries)) > limit {
		entries = entries[int64(len(entries))-limit:]
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		who := "someone"
		if e.Attribution != string(api.Hidden) && e.ActorPlayerID != nil {
			who = playerName(ctx, s, *e.ActorPlayerID)
		}
		out = append(out, fmt.Sprintf("- %s: %s %s", e.Time, who, e.Action))
	}
	return out
}

func playerName(ctx context.Context, s *Service, id string) string {
	if p, err := s.st.Q.GetPlayer(ctx, id); err == nil {
		return p.DisplayName
	}
	return id
}

// reportFreshEyes is the intern's second look: what is still open and the
// loudest incident, in plain words.
func reportFreshEyes(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	return reportRunSummary(ctx, s, a, res)
}

// reportRunSummary is the generic report: open objectives and live incidents.
func reportRunSummary(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	var lines []string
	open := s.openObjectives(ctx, a)
	for _, o := range open {
		lines = append(lines, fmt.Sprintf("- open: **%s** (%s, %.0f%%)", o.Title, o.Verb, o.Progress))
	}
	alerts := s.activeAlerts(ctx, a)
	for _, al := range alerts {
		lines = append(lines, fmt.Sprintf("- live incident: **%s** on %s", al.Title, targetOf(al)))
	}
	setReport(res, a.grant.Name, join(strings.TrimSpace(a.grant.Description)+"\n\nWhere things stand:", lines),
		map[string]any{"openObjectives": len(open), "liveIncidents": len(alerts)})
	return nil
}

func targetOf(al storegen.ChaosAlert) string {
	if al.TargetRef != nil {
		return *al.TargetRef
	}
	return "the cluster"
}
