package trail

import (
	"context"
	"strconv"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// View projects a stored trail entry, withholding the actor of a hidden entry
// from anyone but the host (race frames are not labeled live).
func View(r storegen.TrailEntry, revealActor bool) api.TrailEntry {
	e := api.TrailEntry{
		Seq: int(r.Seq), Time: timex.Parse(r.Time), Action: r.Action,
		Attribution: api.TrailAttribution(r.Attribution), ResourceRef: ptr.OrNil(r.ResourceRef),
		ActorFlockId: r.ActorFlockID,
	}
	if revealActor || r.Attribution != string(api.Hidden) {
		e.ActorPlayerId = r.ActorPlayerID
	}
	cf := r.CrossFlock != 0
	e.CrossFlock = &cf
	return e
}

// Unmask lets an investigator deduce who performed a hidden action (FR-28). A
// correct unmask publicly attributes the entry, rewards the investigator's
// detective work and costs the interferer their stealth; a wrong guess costs
// the investigator a little, and each player gets MaxGuessesPerEntry guesses
// per entry so suspects cannot be brute-forced. Evidence is public: the entry
// is already in the trail, unmasking only attributes it.
func (t *Trail) Unmask(ctx context.Context, runID string, seq int, investigatorID string, req api.UnmaskRequest) (api.UnmaskResult, error) {
	r, err := t.st.Q.GetTrailEntry(ctx, storegen.GetTrailEntryParams{RunID: runID, Seq: int64(seq)})
	if err != nil {
		return api.UnmaskResult{}, apperr.NotFound("trail-not-found", "no such trail entry")
	}
	if r.Attribution != string(api.Hidden) {
		// Already labeled (gatherings, or someone unmasked it first): nothing to deduce.
		return api.UnmaskResult{Correct: sameActor(r, req.SuspectPlayerId), Entry: View(r, true)}, nil
	}
	if investigatorID != "" {
		if err := t.spendGuess(ctx, runID, seq, investigatorID); err != nil {
			return api.UnmaskResult{}, err
		}
	}
	correct := sameActor(r, req.SuspectPlayerId)
	if !correct {
		t.add(ctx, t.runOf(ctx, investigatorID, runID), investigatorID, api.ScoringDimensionLearning, -WrongGuessCost)
		return api.UnmaskResult{Correct: false, Entry: View(r, false)}, nil
	}
	if err := t.st.Q.UnmaskTrailEntry(ctx, storegen.UnmaskTrailEntryParams{RunID: runID, Seq: int64(seq)}); err != nil {
		return api.UnmaskResult{}, apperr.Wrap(err)
	}
	r.Attribution = string(api.Unmasked)
	t.add(ctx, t.runOf(ctx, investigatorID, runID), investigatorID, api.ScoringDimensionLearning, UnmaskReward)
	t.add(ctx, runID, req.SuspectPlayerId, api.ScoringDimensionStyle, -UnmaskedStealthLoss)
	res := api.UnmaskResult{Correct: true, Entry: View(r, true), PointsAwarded: ptr.To(float32(UnmaskReward))}
	_, _ = t.bus.Publish(ctx, events.Input{
		Type: "trail.unmasked", RunID: runID, Actor: investigatorID,
		Payload: api.TrailUnmaskedPayload{
			ByPlayerId: investigatorID, Correct: true, Entry: res.Entry,
			Type: api.TrailUnmaskedPayloadTypeTrailUnmasked,
		},
	})
	return res, nil
}

func sameActor(r storegen.TrailEntry, suspect string) bool {
	return r.ActorPlayerID != nil && *r.ActorPlayerID == suspect
}

// spendGuess counts one guess for the investigator at this entry.
func (t *Trail) spendGuess(ctx context.Context, runID string, seq int, investigatorID string) error {
	key := "trail:guess:" + runID + ":" + strconv.Itoa(seq) + ":" + investigatorID
	used := 0
	if kv, err := t.st.Q.GetKV(ctx, key); err == nil {
		used, _ = strconv.Atoi(kv.Value)
	}
	if used >= MaxGuessesPerEntry {
		return apperr.Conflict(apperr.CodeConflict, "no unmask guesses left for this entry")
	}
	return apperr.Wrap(t.st.Q.SetKV(ctx, storegen.SetKVParams{
		Key: key, Value: strconv.Itoa(used + 1), UpdatedAt: time.Now().UTC().Format(time.RFC3339),
	}))
}

// runOf returns the run the player is scored in (their flock's active run),
// falling back to the entry's run for a player not in a flock run.
func (t *Trail) runOf(ctx context.Context, playerID, fallback string) string {
	if pl, err := t.st.Q.GetPlayer(ctx, playerID); err == nil && pl.FlockID != nil {
		if f, ferr := t.st.Q.GetFlock(ctx, *pl.FlockID); ferr == nil && f.ActiveRunID != nil {
			return *f.ActiveRunID
		}
	}
	return fallback
}
