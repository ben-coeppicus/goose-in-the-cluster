package runs

import (
	"math"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// targetPerformance is the flock score (0–1) the capstone aims to hold the
// table at: challenging but fair (FR-107).
const targetPerformance = 0.6

// adaptKnobs eases or tightens the next chapter's difficulty from how the flock
// performed in the last one. A strong table meets more chaos, less time and
// scarcer information; a struggling one gets breathing room. The concept tier
// is authored per chapter and never moves; every knob stays within 0–100.
func adaptKnobs(base module.DifficultyKnobs, performance float64) module.DifficultyKnobs {
	delta := int(math.Round((performance - targetPerformance) * 40))
	base.ChaosIntensity = clampKnob(base.ChaosIntensity + delta)
	base.TimePressure = clampKnob(base.TimePressure + delta/2)
	base.InformationScarcity = clampKnob(base.InformationScarcity + delta/2)
	base.CoordinationComplexity = clampKnob(base.CoordinationComplexity + delta/4)
	return base
}

func clampKnob(v int) int { return max(0, min(100, v)) }

// lastChapterPerformance is the mean of the players' latest chapter scores in
// the campaign standings as a 0–1 fraction. ok is false before any chapter
// has been scored.
func lastChapterPerformance(st api.Standings) (perf float64, ok bool) {
	sum, n := 0.0, 0
	for _, e := range st.Entries {
		if e.ChapterScores == nil || len(*e.ChapterScores) == 0 {
			continue
		}
		scores := *e.ChapterScores
		sum += float64(scores[len(scores)-1].Score)
		n++
	}
	if n == 0 {
		return 0, false
	}
	return math.Max(0, math.Min(1, sum/float64(n)/100)), true
}
