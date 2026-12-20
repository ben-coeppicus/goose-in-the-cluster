package abilities

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// moduleObjective finds the authored declaration behind a stored objective.
func (s *Service) moduleObjective(ctx context.Context, a *actor, o storegen.Objective) (module.Objective, bool) {
	m, err := s.content.InternalModule(ctx, a.run.ModuleSlug)
	if err != nil {
		return module.Objective{}, false
	}
	ref := o.Ref
	if ref == "" {
		ref = o.ID
	}
	for _, mo := range m.Objectives {
		if mo.ID == ref {
			return mo, true
		}
	}
	return module.Objective{}, false
}

// favorInterview pulls the intended behaviour from the workload's author NPC
// for the player's first open objective (developer goose).
func favorInterview(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	open := s.openObjectives(ctx, a)
	if len(open) == 0 {
		return apperr.Conflict(apperr.CodeConflict, "there is nothing left to ask the author about")
	}
	o := open[0]
	intent := o.Description
	if mo, ok := s.moduleObjective(ctx, a, o); ok && mo.Description != "" {
		intent = mo.Description
	}
	if intent == "" {
		intent = o.Title
	}
	setLine(res, api.NarratorLineSpeakerHonkbert, fmt.Sprintf("The author says what they meant: %s", intent))
	return nil
}

// favorMentor delivers the next guided hint for the player's objective without
// the usual hint cost; mentoring is rewarded, not charged (intern goose).
func favorMentor(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	given, _ := s.st.Q.ListHintsByPlayer(ctx, storegen.ListHintsByPlayerParams{RunID: a.run.ID, PlayerID: a.player.ID})
	for _, o := range s.openObjectives(ctx, a) {
		mo, ok := s.moduleObjective(ctx, a, o)
		if !ok {
			continue
		}
		level := 0
		for _, h := range given {
			if h.ObjectiveID != nil && *h.ObjectiveID == o.ID && int(h.Level) > level {
				level = int(h.Level)
			}
		}
		if level >= len(mo.Hints) {
			continue
		}
		oid := o.ID
		if _, err := s.st.Q.CreateHint(ctx, storegen.CreateHintParams{
			ID: ids.New(), RunID: a.run.ID, PlayerID: a.player.ID, ObjectiveID: &oid,
			Level: int64(level + 1), Text: mo.Hints[level], At: res.At.Format(time.RFC3339),
		}); err != nil {
			return apperr.Wrap(err)
		}
		setLine(res, api.NarratorLineSpeakerHonkbert, "A mentor leans over: "+mo.Hints[level])
		return nil
	}
	return apperr.Conflict(apperr.CodeConflict, "your mentor has no further hints for what is open")
}

// favorBreachRuling rules on the security incidents on record: what is a real
// breach and whether it is still live (security goose). Only facts.
func favorBreachRuling(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	alerts, _ := s.st.Q.ListChaosAlerts(ctx, a.run.ID)
	text := "Nothing on record counts as a breach so far."
	for _, al := range alerts {
		if al.Layer != "security" {
			continue
		}
		state := "still live"
		if al.Status != "active" {
			state = "contained"
		}
		text = fmt.Sprintf("Ruling: %s is a real breach (%s) on %s.", al.Title, state, targetOf(al))
		break
	}
	setLine(res, api.NarratorLineSpeakerHonkbert, text)
	return nil
}

// favorDelegate hands one of the lead's open objectives to the goose with the
// lightest load, formally (lead goose). The new owner is told by name.
func favorDelegate(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	var mine *storegen.Objective
	load := map[string]int{}
	open := s.openObjectives(ctx, a)
	for i, o := range open {
		if o.AssigneePlayerID == nil {
			continue
		}
		load[*o.AssigneePlayerID]++
		if *o.AssigneePlayerID == a.player.ID && mine == nil {
			mine = &open[i]
		}
	}
	if mine == nil {
		return apperr.Conflict(apperr.CodeConflict, "you hold no open objective to delegate")
	}
	players, _ := s.st.Q.ListRunPlayers(ctx, a.run.ID)
	var others []string
	for _, p := range players {
		if p.PlayerID != a.player.ID {
			others = append(others, p.PlayerID)
		}
	}
	if len(others) == 0 {
		return apperr.Conflict(apperr.CodeConflict, "there is no one at the table to delegate to")
	}
	sort.SliceStable(others, func(i, j int) bool { return load[others[i]] < load[others[j]] })
	target := others[0]
	if err := s.st.Q.SetObjectiveAssignee(ctx, storegen.SetObjectiveAssigneeParams{AssigneePlayerID: &target, ID: mine.ID}); err != nil {
		return apperr.Wrap(err)
	}
	setLine(res, api.NarratorLineSpeakerHonkbert, fmt.Sprintf("%q is now with %s. Explain it to them: handoffs that are explained earn teamwork for both of you.", mine.Title, playerName(ctx, s, target)))
	return nil
}

// favorHonk calls for aid on the flock's behalf (lead goose).
func favorHonk(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if s.honk == nil || a.flock == nil {
		return apperr.Conflict(apperr.CodeConflict, "there is no gathering to call for aid in")
	}
	msg := a.player.DisplayName + " calls for aid"
	if _, err := s.honk(ctx, a.flock.ID, api.HonkRequest{Message: &msg}); err != nil {
		return err
	}
	setLine(res, api.NarratorLineSpeakerHonkbert, "Your honk goes out across the cluster. Another flock may answer.")
	return nil
}

// favorGeneric is the narrative favor of a community role: Honkbert pulls the
// record the ability describes.
func favorGeneric(_ context.Context, _ *Service, a *actor, res *api.AbilityResult) error {
	setLine(res, api.NarratorLineSpeakerHonkbert, fmt.Sprintf("Honkbert pulls the record: %s. %s", a.grant.Name, a.grant.Description))
	return nil
}
