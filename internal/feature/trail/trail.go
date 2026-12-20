// Package trail is the monitoring-attributed action trail (FR-28/32): who did
// what, to whose territory, and what the rules say about it. Gatherings label
// every action; races keep actors hidden until players unmask them with
// evidence. Cross-flock actions are classified by the frame — helping is
// scored mutual aid, meddling is flagged for the host, and in a race
// interference is a legal, scored, investigable move.
package trail

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Scorer is the slice of the scoring service the trail needs.
type Scorer interface {
	RecordDelta(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64) error
}

// Trail records and investigates attributed actions.
type Trail struct {
	st        *store.Store
	bus       *events.Bus
	scorer    Scorer
	gathering *gathering.Service
}

// New builds the trail. gathering may be nil (cross-flock flags and mutual-aid
// scoring are then skipped); scorer may be nil in tests.
func New(st *store.Store, bus *events.Bus, scorer Scorer, g *gathering.Service) *Trail {
	return &Trail{st: st, bus: bus, scorer: scorer, gathering: g}
}

// Scoring policy (modes.md "Full-contact races"). Deltas apply to one player.
const (
	// InterferenceStyle rewards a rival-targeting move in a race: sabotage is a
	// scored strategy, not anonymous griefing.
	InterferenceStyle = 3.0
	// UnmaskReward is the investigator's learning award for a correct unmask.
	UnmaskReward = 5.0
	// UnmaskedStealthLoss is what an exposed interferer forfeits in style.
	UnmaskedStealthLoss = 3.0
	// WrongGuessCost discourages brute-forcing suspects.
	WrongGuessCost = 1.0
	// MaxGuessesPerEntry caps one player's guesses at a single trail entry.
	MaxGuessesPerEntry = 2
)

func (t *Trail) add(ctx context.Context, runID, playerID string, dim api.ScoringDimension, delta float64) {
	if t.scorer != nil && playerID != "" {
		_ = t.scorer.RecordDelta(ctx, runID, playerID, dim, delta)
	}
}
