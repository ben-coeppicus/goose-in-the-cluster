package story

import (
	"context"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// FoldedEvidence is the evidence line a solo-folded objective is born with
// (FR-25). The runs feature writes it; the director recognises it so a beat
// does not fire the moment the run starts.
const FoldedEvidence = "folded into the lone goose's mission by solo auto-scaling"

// IsFolded reports whether an objective was folded away by solo auto-scaling.
func IsFolded(o storegen.Objective) bool {
	return strings.Contains(o.Evidence, FoldedEvidence)
}

// liveProgressReached reports whether the share of verified live (not folded)
// objectives has reached the beat's position in the spine. A folded objective
// is verified from the first second, so on its own it says nothing about how
// far the table has actually got.
func (d *Director) liveProgressReached(ctx context.Context, runID string, position float64) bool {
	rows, err := d.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return false
	}
	live, done := 0, 0
	for _, o := range rows {
		if IsFolded(o) {
			continue
		}
		live++
		if o.State == string(api.ObjectiveStateVerified) {
			done++
		}
	}
	if live == 0 {
		return true
	}
	return float64(done)/float64(live) >= position
}
