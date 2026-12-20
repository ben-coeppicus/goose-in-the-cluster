// Package verifier verifies objectives against real cluster state (FR-16/31).
// Monitoring is the scoring authority: an objective verifies only when the
// cluster actually shows the fix. Declarations steer the story but never score
// on their own. Objectives are scored, never pass/fail (FR-34).
package verifier

import (
	"context"
	"math"
	"strings"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Engine verifies objectives.
type Engine struct {
	client  client.Client
	st      *store.Store
	bus     *events.Bus
	scoring *scoring.Service
}

// New builds the verifier.
func New(c client.Client, st *store.Store, bus *events.Bus, sc *scoring.Service) *Engine {
	return &Engine{client: c, st: st, bus: bus, scoring: sc}
}

// Result reports a verification pass.
type Result struct {
	AllVerified bool
	Verified    int
	Total       int
}

const (
	// gateParam, set on a check's params, holds a health objective back until
	// the verifier has observed the target unhealthy at least once.
	gateParam             = "requireObservedFailure"
	observedFailureMarker = "observedFailure"
)

// VerifyRun evaluates all monitoring objectives for a run, updating progress
// and scoring. It returns whether every monitoring objective is verified.
func (e *Engine) VerifyRun(ctx context.Context, runID string, weights map[string]float64) (Result, error) {
	objectives, err := e.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return Result{}, err
	}
	res := Result{}
	totalWeight, verifiedWeight := 0.0, 0.0
	for _, o := range objectives {
		if o.Verification == string(api.VerificationModeDeclaration) {
			continue // declarations verify via the story layer
		}
		res.Total++
		totalWeight += o.Weight
		if o.State == string(api.ObjectiveStateVerified) {
			res.Verified++
			verifiedWeight += o.Weight
			continue
		}
		var check module.Check
		_ = jsonx.Unmarshal(o.CheckSpec, &check)
		out := e.evaluate(ctx, check)
		progress, verified, evidence := out.Progress, out.Verified, out.Evidence
		if check.Params[gateParam] == "true" {
			// A restore/survive objective only counts once the verifier has
			// watched the target fail: a healthy world at staging time is not
			// a victory. The sighting is persisted in the objective's evidence.
			seen := strings.Contains(o.Evidence, observedFailureMarker)
			switch {
			case !out.Verified && !seen:
				_ = e.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
					State: o.State, Progress: o.Progress, VerifiedAt: o.VerifiedAt, Evidence: observedFailureMarker, ID: o.ID,
				})
			case out.Verified && !seen:
				verified, progress = false, 0
			}
		}
		if verified {
			res.Verified++
			verifiedWeight += o.Weight
			now := time.Now().UTC().Format(time.RFC3339)
			if err := e.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
				State: "verified", Progress: 100, VerifiedAt: &now, Evidence: jsonx.ToString(evidence), ID: o.ID,
			}); err != nil {
				return res, err
			}
			_, _ = e.bus.Publish(ctx, events.Input{
				Type: "objective.verified", RunID: runID, Actor: "system",
				Payload: api.ObjectiveVerifiedPayload{ObjectiveId: o.ID, Evidence: evidence},
			})
		} else {
			verifiedWeight += o.Weight * partialCredit(math.Max(progress, o.Progress))
			if progress <= o.Progress {
				continue
			}
			if err := e.st.Q.SetObjectiveProgress(ctx, storegen.SetObjectiveProgressParams{
				Progress: progress, ID: o.ID,
			}); err != nil {
				return res, err
			}
			_, _ = e.bus.Publish(ctx, events.Input{
				Type: "objective.progress", RunID: runID, Actor: "system",
				Payload: api.ObjectiveProgressPayload{
					ObjectiveId: o.ID, Progress: float32(progress), State: api.ObjectiveStateActive,
				},
			})
		}
	}
	res.AllVerified = res.Total > 0 && res.Verified == res.Total

	// Correctness = weighted fraction of verified objectives, with partial
	// credit for real measured progress (FR-31/34). Declarations add nothing.
	if totalWeight > 0 {
		correctness := verifiedWeight / totalWeight * 100
		players, err := e.st.Q.ListRunPlayers(ctx, runID)
		if err == nil {
			for _, rp := range players {
				_ = e.scoring.SetRaw(ctx, runID, rp.PlayerID, api.ScoringDimensionCorrectness, correctness)
			}
		}
	}
	return res, nil
}

// partialCredit converts measured progress (0..100) into a credit fraction.
func partialCredit(progress float64) float64 {
	switch {
	case progress <= 0:
		return 0
	case progress >= 100:
		return 1
	}
	return progress / 100
}
