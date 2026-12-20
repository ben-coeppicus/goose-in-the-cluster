package story

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// SetMood updates the narrator mood (driven by chaos tier, FR-59). Once the
// goose is defeated the story has moved to its finale and aftermath, so the
// mood stays calm regardless of the stale escalation tier (FR-21).
func (d *Director) SetMood(ctx context.Context, runID string, mood api.NarratorMood) error {
	if cur, err := d.loadCursor(ctx, runID); err == nil && cur.Finale {
		mood = api.NarratorMoodCalm
	}
	return apperr.Wrap(d.st.Q.SetRunNarratorMood(ctx, storegen.SetRunNarratorMoodParams{
		NarratorMood: string(mood), ID: runID,
	}))
}

func (d *Director) currentMood(ctx context.Context, runID string) api.NarratorMood {
	run, err := d.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.NarratorMoodCalm
	}
	return api.NarratorMood(run.NarratorMood)
}

// MoodForTier maps escalation tier to narrator mood (FR-59).
func MoodForTier(tier int) api.NarratorMood {
	switch {
	case tier <= 1:
		return api.NarratorMoodCalm
	case tier == 2:
		return api.NarratorMoodWry
	case tier == 3:
		return api.NarratorMoodCryptic
	case tier == 4:
		return api.NarratorMoodTaunting
	default:
		return api.NarratorMoodChaotic
	}
}

// toneFor maps a mood to the API narrator tone.
func toneFor(m api.NarratorMood) string {
	switch m {
	case api.NarratorMoodCalm:
		return "warm"
	case api.NarratorMoodWry:
		return "dry"
	case api.NarratorMoodCryptic:
		return "cryptic"
	default:
		return "taunting"
	}
}

func speakerOf(s string) string {
	if s == "" {
		return "honkbert"
	}
	return s
}
