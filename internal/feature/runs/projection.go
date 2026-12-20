// Package runs owns run lifecycle: host-started playthroughs with replay
// modifiers, chaos packs, scoring variants and skins; pause/resume/advance;
// host controls (FR-47/49); debrief, replay and the attributed trail (FR-32);
// snapshots for multi-day epics (FR-39/107). One active run per flock.
package runs

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// weightsMap converts module weights to a dimension→weight map.
func weightsMap(w module.ScoringWeights) map[string]float64 {
	return map[string]float64{
		"speed": w.Speed, "correctness": w.Correctness, "cost": w.Cost,
		"style": w.Style, "learning": w.Learning, "teamwork": w.Teamwork,
	}
}

// summary projects a run row to RunSummary.
func summary(r storegen.Run, playerCount int) api.RunSummary {
	s := api.RunSummary{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase),
		PlayerCount: playerCount, StartedAt: parseTime(r.StartedAt),
		FlockId: &r.FlockID,
	}
	if r.DayIndex != nil {
		d := int(*r.DayIndex)
		s.DayIndex = &d
	}
	if r.EndedAt != nil {
		t := parseTime(*r.EndedAt)
		s.EndedAt = &t
	}
	paused := r.Paused != 0
	s.Paused = &paused
	return s
}

// baseRun projects a run row to Run (objectives/scoreboard filled by Get).
func baseRun(r storegen.Run, playerCount int) api.Run {
	run := api.Run{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase),
		PlayerCount: playerCount, StartedAt: parseTime(r.StartedAt),
		FlockId: &r.FlockID, CurrentBeatId: r.CurrentBeatID,
		CampaignSlug: r.CampaignSlug, ChapterId: r.ChapterID,
	}
	if r.DayIndex != nil {
		d := int(*r.DayIndex)
		run.DayIndex = &d
	}
	if r.EndedAt != nil {
		t := parseTime(*r.EndedAt)
		run.EndedAt = &t
	}
	paused := r.Paused != 0
	run.Paused = &paused
	debrief := r.DebriefAvailable != 0
	run.DebriefAvailable = &debrief

	var cs api.ChaosState
	if jsonx.Unmarshal(r.Chaos, &cs) == nil {
		run.Chaos = cs
	}
	var settings api.RunSettings
	if jsonx.Unmarshal(r.Settings, &settings) == nil {
		run.Settings = settings
	} else {
		run.Settings = api.RunSettings{Frame: api.Frame(r.Frame)}
	}
	return run
}

// objective projects an objective row to the API Objective.
func objective(o storegen.Objective) api.Objective {
	obj := api.Objective{
		Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
		Verification: api.VerificationMode(o.Verification), State: api.ObjectiveState(o.State),
		Progress: float32(o.Progress), Weight: float32(o.Weight), Scope: api.ObjectiveScope(o.Scope),
		Secret: o.Secret != 0, Description: strPtr(o.Description),
		AssigneePlayerId: o.AssigneePlayerID,
	}
	if o.VerifiedAt != nil {
		t := parseTime(*o.VerifiedAt)
		obj.VerifiedAt = &t
	}
	if concepts := jsonx.Strings(o.Concepts); len(concepts) > 0 {
		obj.Concepts = &concepts
	}
	if evidence := jsonx.Strings(o.Evidence); len(evidence) > 0 {
		obj.Evidence = &evidence
	}
	if roles := jsonx.Strings(o.AssignedRoleIds); len(roles) > 0 {
		rr := make([]api.RoleId, 0, len(roles))
		for _, r := range roles {
			rr = append(rr, api.RoleId(r))
		}
		obj.AssignedRoleIds = &rr
	}
	return obj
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
