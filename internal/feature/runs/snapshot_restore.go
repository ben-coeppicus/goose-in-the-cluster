package runs

import (
	"context"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// restoreEngines re-arms the story and chaos engines for a resumed run: beats
// are staged again, every beat the table already saw is marked revealed (so it
// never replays) and the cursor lands on the current one, and the chaos
// tier/budget come back from the snapshot, so the goose picks up where it
// stopped instead of going quiet.
func (s *Service) restoreEngines(ctx context.Context, runID string, m module.Module, src api.Run, revealed []string, injected []injectedBeat) error {
	if err := s.story.InitBeats(ctx, runID, m); err != nil {
		return err
	}
	if err := s.restoreInjectedBeats(ctx, runID, injected); err != nil {
		return err
	}
	at := timex.Ptr(time.Now())
	beatRow := func(ref string) (storegen.Beat, bool) {
		b, err := s.st.Q.GetBeatByRef(ctx, storegen.GetBeatByRefParams{RunID: runID, Ref: ref, ID: ref})
		return b, err == nil
	}
	for _, ref := range revealed {
		if b, ok := beatRow(ref); ok {
			_ = s.st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: at, ID: b.ID})
		}
	}
	for _, ib := range injected {
		if b, ok := beatRow(ib.Ref); ok && ib.Revealed {
			_ = s.st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: at, ID: b.ID})
		}
	}
	if src.CurrentBeatId != nil {
		if b, ok := beatRow(authoredID(*src.CurrentBeatId)); ok {
			_ = s.st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{CurrentBeatID: &b.ID, NarratorMood: "calm", ID: runID})
		}
	}
	if err := s.chaos.Init(ctx, runID, m); err != nil {
		return err
	}
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return apperr.Wrap(err)
	}
	var cs api.ChaosState
	var ds chaos.DirectorState
	_ = jsonx.Unmarshal(row.Chaos, &cs)
	_ = jsonx.Unmarshal(row.DirectorState, &ds)
	if src.Chaos.Tier > 0 {
		cs.Tier, ds.LastTier = src.Chaos.Tier, src.Chaos.Tier
	}
	cs.BudgetRemaining = src.Chaos.BudgetRemaining
	ds.Budget = ds.MaxBudget * src.Chaos.BudgetRemaining / 100
	if src.Chaos.DirectorMode != "" {
		cs.DirectorMode = src.Chaos.DirectorMode
	}
	return apperr.Wrap(s.st.Q.SetRunChaos(ctx, storegen.SetRunChaosParams{
		Chaos: jsonx.ToString(cs), DirectorState: jsonx.ToString(ds), ID: runID,
	}))
}

// authoredID recovers an objective's authored (module) id from its run-scoped
// id: createObjective suffixes "~<run>" when the plain id is already taken.
func authoredID(id string) string {
	base, _, _ := strings.Cut(id, "~")
	return base
}

// restoreObjectives recreates a snapshot's objectives in the new run with
// run-scoped ids and authored refs, exactly like a fresh start would, then
// restores each one's state. Secret flags, assignees, roles and the module's
// verification check all survive.
func (s *Service) restoreObjectives(ctx context.Context, runID string, m module.Module, objs []api.Objective) error {
	authored := map[string]module.Objective{}
	for _, o := range m.Objectives {
		authored[o.ID] = o
	}
	for _, o := range objs {
		ref := authoredID(o.Id)
		d := draft{Objective: authored[ref]}
		d.ID = ref
		d.Title, d.Verb, d.Verification = o.Title, string(o.Verb), string(o.Verification)
		d.Description, d.Weight, d.Scope = ptr.Deref(o.Description), float64(o.Weight), string(o.Scope)
		d.Secret, d.Assignee = o.Secret, ptr.Deref(o.AssigneePlayerId)
		if o.Concepts != nil {
			d.Concepts = *o.Concepts
		}
		d.RoleIDs = nil
		if o.AssignedRoleIds != nil {
			for _, r := range *o.AssignedRoleIds {
				d.RoleIDs = append(d.RoleIDs, string(r))
			}
		}
		id, err := s.insertObjective(ctx, runID, d)
		if err != nil {
			return err
		}
		if o.State == api.ObjectiveStatePending && o.Progress == 0 {
			continue
		}
		var verified *string
		if o.VerifiedAt != nil {
			verified = timex.Ptr(*o.VerifiedAt)
		}
		var evidence []string
		if o.Evidence != nil {
			evidence = *o.Evidence
		}
		if err := s.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
			State: string(o.State), Progress: float64(o.Progress), VerifiedAt: verified,
			Evidence: jsonx.ToString(evidence), ID: id,
		}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}

// restoreInjectedBeats recreates the host-injected beats a snapshot carried,
// with their stable refs and run-scoped ids. Snapshots from before injected
// beats were carried have none, and simply lose them as before.
func (s *Service) restoreInjectedBeats(ctx context.Context, runID string, injected []injectedBeat) error {
	for _, ib := range injected {
		id := ib.Ref + "~" + runID[max(0, len(runID)-8):]
		if _, err := s.st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
			ID: id, RunID: runID, Ord: story.InjectedOrd, Title: ib.Title, Kind: "reactive",
			Body: ib.Body, Choices: "[]",
		}); err != nil {
			return apperr.Wrap(err)
		}
		if err := s.st.Q.SetBeatRef(ctx, storegen.SetBeatRefParams{Ref: ib.Ref, ID: id}); err != nil {
			return apperr.Wrap(err)
		}
	}
	return nil
}
