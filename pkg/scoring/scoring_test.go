package scoring

import (
	"math"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func TestWeightsNormalizeAndLookup(t *testing.T) {
	w := module.ScoringWeights{Speed: 1, Correctness: 3, Cost: 0, Style: 0, Learning: 2, Teamwork: 2}
	n := Normalize(w)
	if math.Abs(Sum(n)-1) > 1e-9 {
		t.Fatalf("normalized sum = %v", Sum(n))
	}
	if Weight(n, Correctness) != 3.0/8 || Weight(n, "bogus") != 0 {
		t.Fatalf("weight lookup: %v", n)
	}
	if z := Normalize(module.ScoringWeights{}); math.Abs(Sum(z)-1) > 1e-9 {
		t.Fatalf("zero weights should fall back to equal: %v", z)
	}
	for _, d := range Dimensions() {
		if Weight(Normalize(module.ScoringWeights{}), d) == 0 {
			t.Fatalf("dimension %s unweighted", d)
		}
	}
}
