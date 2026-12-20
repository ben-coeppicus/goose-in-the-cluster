package runs

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// populate seats the table and creates the run's objectives, shaped for the
// table: solo auto-scaling for one goose (FR-25), adaptive personal objectives
// for a mixed-level table (FR-24), and the hidden saboteur's secret objectives
// in the saboteur frame (FR-27).
func (s *Service) populate(ctx context.Context, runID string, m module.Module, frame, flockID, hostPlayerID string, solo bool) error {
	seats, err := s.seedPlayers(ctx, runID, flockID, hostPlayerID, m, solo)
	if err != nil {
		return err
	}
	drafts := buildPlan(m.Objectives, seats, planOpts{Solo: solo, StoryCritical: criticalObjectives(m)})
	if frame == string(api.FrameSaboteur) && len(seats) >= 2 {
		secret, serr := s.assignSaboteur(ctx, runID, flockID, m, seats)
		if serr != nil {
			return serr
		}
		drafts = append(drafts, secret...)
	}
	for _, d := range drafts {
		if err := s.createObjective(ctx, runID, d); err != nil {
			return err
		}
	}
	return nil
}

// criticalObjectives are the objectives a beat waits on.
func criticalObjectives(m module.Module) map[string]bool {
	out := map[string]bool{}
	for _, b := range m.Beats {
		if b.Trigger.On == "objective" && b.Trigger.ObjectiveID != "" {
			out[b.Trigger.ObjectiveID] = true
		}
	}
	return out
}

// createObjective stores one planned objective under a run-scoped id (the
// authored id is kept in ref so every flock can play the same module).
func (s *Service) createObjective(ctx context.Context, runID string, d draft) error {
	id, err := s.insertObjective(ctx, runID, d)
	if err != nil {
		return err
	}
	if !d.Folded {
		return nil
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return apperr.Wrap(s.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
		State: string(api.ObjectiveStateVerified), Progress: 100, VerifiedAt: &now,
		Evidence: jsonx.ToString([]string{story.FoldedEvidence}), ID: id,
	}))
}

// insertObjective writes the pending, run-scoped objective row (plus its
// authored ref) and returns the stored id.
func (s *Service) insertObjective(ctx context.Context, runID string, d draft) (string, error) {
	id := d.ID
	if _, err := s.st.Q.GetObjective(ctx, id); err == nil {
		id = d.ID + "~" + runID[max(0, len(runID)-8):]
	}
	scope := d.Scope
	if scope == "" {
		scope = "flock"
	}
	var assignee *string
	if d.Assignee != "" {
		assignee = &d.Assignee
	}
	if _, err := s.st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
		ID: id, RunID: runID, Title: d.Title, Description: d.Description,
		Verb: d.Verb, Verification: d.Verification, State: "pending", Progress: 0,
		Weight: d.Weight, Scope: scope, AssigneePlayerID: assignee,
		AssignedRoleIds: jsonx.ToString(d.RoleIDs), Concepts: jsonx.ToString(d.Concepts),
		Secret: dbx.BoolInt[int64](d.Secret), CheckSpec: jsonx.ToString(d.Check),
	}); err != nil {
		return "", apperr.Wrap(err)
	}
	if err := s.st.Q.SetObjectiveRef(ctx, storegen.SetObjectiveRefParams{Ref: d.ID, ID: id}); err != nil {
		return "", apperr.Wrap(err)
	}
	return id, nil
}
