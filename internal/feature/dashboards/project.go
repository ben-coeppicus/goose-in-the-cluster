package dashboards

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Service) fullRun(ctx context.Context, r storegen.Run) api.Run {
	run := api.Run{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase),
		StartedAt: timex.Parse(r.StartedAt), FlockId: &r.FlockID, CurrentBeatId: r.CurrentBeatID,
	}
	var cs api.ChaosState
	_ = jsonx.Unmarshal(r.Chaos, &cs)
	run.Chaos = cs
	var settings api.RunSettings
	_ = jsonx.Unmarshal(r.Settings, &settings)
	run.Settings = settings
	if objs, err := s.st.Q.ListObjectivesByRun(ctx, r.ID); err == nil {
		for _, o := range objs {
			run.Objectives = append(run.Objectives, projectObjective(o))
		}
	}
	run.Scoreboard, _ = s.scoring.Scoreboard(ctx, r.ID, s.weights(ctx, r))
	return run
}

func (s *Service) weights(_ context.Context, r storegen.Run) map[string]float64 {
	// Default equal weights; the runs service resolves variants for scoreboards.
	return map[string]float64{
		"speed": 1.0 / 6, "correctness": 1.0 / 6, "cost": 1.0 / 6,
		"style": 1.0 / 6, "learning": 1.0 / 6, "teamwork": 1.0 / 6,
	}
}

func runSummary(r storegen.Run) api.RunSummary {
	return api.RunSummary{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase), StartedAt: timex.Parse(r.StartedAt),
		FlockId: &r.FlockID,
	}
}

func projectObjective(o storegen.Objective) api.Objective {
	obj := api.Objective{
		Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
		Verification: api.VerificationMode(o.Verification), State: api.ObjectiveState(o.State),
		Progress: float32(o.Progress), Weight: float32(o.Weight), Scope: api.ObjectiveScope(o.Scope),
		Secret: o.Secret != 0,
	}
	if o.VerifiedAt != nil {
		t := timex.Parse(*o.VerifiedAt)
		obj.VerifiedAt = &t
	}
	if c := jsonx.Strings(o.Concepts); len(c) > 0 {
		obj.Concepts = &c
	}
	if e := jsonx.Strings(o.Evidence); len(e) > 0 {
		obj.Evidence = &e
	}
	return obj
}

func projectBeat(b storegen.Beat) api.Beat {
	beat := api.Beat{Id: b.ID, Title: b.Title, Kind: api.BeatKind(b.Kind), Body: b.Body}
	if b.RevealedAt != nil {
		t := timex.Parse(*b.RevealedAt)
		beat.RevealedAt = &t
	}
	return beat
}

func projectLine(l storegen.NarratorLine) api.NarratorLine {
	return api.NarratorLine{
		Id: l.ID, Speaker: api.NarratorLineSpeaker(l.Speaker), Text: l.Text,
		Tone: api.NarratorTone(l.Tone), At: timex.Parse(l.At), CharacterId: l.CharacterID,
	}
}

func projectAlert(a storegen.ChaosAlert) api.ChaosAlert {
	alert := api.ChaosAlert{
		Id: a.ID, IncidentId: a.IncidentID, Layer: api.ChaosLayer(a.Layer),
		Severity: api.ChaosAlertSeverity(a.Severity), Title: a.Title, Status: api.AlertStatus(a.Status),
		FiredAt: timex.Parse(a.FiredAt), TargetRef: a.TargetRef,
	}
	if a.ContainedAt != nil {
		t := timex.Parse(*a.ContainedAt)
		alert.ContainedAt = &t
	}
	return alert
}
