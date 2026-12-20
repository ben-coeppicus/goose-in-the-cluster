package chaos

import (
	"math/rand"
	"testing"
	"time"

	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

func TestTimeTier(t *testing.T) {
	th := map[int]int{2: 15, 3: 35, 4: 60, 5: 90}
	for _, tc := range []struct{ elapsed, want int }{{0, 1}, {14, 1}, {15, 2}, {40, 3}, {61, 4}, {500, 5}} {
		if got := timeTier(th, tc.elapsed); got != tc.want {
			t.Errorf("elapsed %d: got %d want %d", tc.elapsed, got, tc.want)
		}
	}
	if got := timeTier(map[int]int{9: 1}, 10); got != 1 {
		t.Errorf("out-of-range tier must be ignored, got %d", got)
	}
}

func TestEffectiveTierReadsPerformance(t *testing.T) {
	for _, tc := range []struct {
		name     string
		base     int
		perf     float64
		elapsed  time.Duration
		override int
		want     int
	}{
		{"warmup ignores performance", 2, 1, time.Minute, 0, 2},
		{"cruising escalates", 2, 0.9, 10 * time.Minute, 0, 3},
		{"cap at five", 5, 0.9, 10 * time.Minute, 0, 5},
		{"drowning gets mercy", 3, 0.1, 10 * time.Minute, 0, 2},
		{"floor at one", 1, 0, 10 * time.Minute, 0, 1},
		{"middling unchanged", 3, 0.5, 10 * time.Minute, 0, 3},
		{"host override wins", 2, 0.9, 10 * time.Minute, 5, 5},
	} {
		if got := effectiveTier(tc.base, tc.perf, tc.elapsed, tc.override); got != tc.want {
			t.Errorf("%s: got %d want %d", tc.name, got, tc.want)
		}
	}
}

func TestFireInterval(t *testing.T) {
	if fireInterval(5, 0.5, 50) >= fireInterval(1, 0.5, 50) {
		t.Error("higher tiers must fire more often")
	}
	if fireInterval(3, 0.1, 50) != 2*fireInterval(3, 0.5, 50) {
		t.Error("a struggling flock gets double breathing room")
	}
	if fireInterval(3, 0.5, 100) >= fireInterval(3, 0.5, 20) {
		t.Error("higher chaos intensity must fire more often")
	}
	if fireInterval(3, 0.5, 0) != fireInterval(3, 0.5, 50) {
		t.Error("intensity 0 means the module default (50)")
	}
	if got := fireInterval(5, 0.5, 100); got < 30*time.Second {
		t.Errorf("interval floor violated: %v", got)
	}
}

func TestRegenBudget(t *testing.T) {
	t0 := time.Now().UTC()
	ds := DirectorState{Budget: 10, MaxBudget: 30}
	regenBudget(&ds, t0, 5) // first call only anchors the clock
	if ds.Budget != 10 {
		t.Fatalf("first call must not regen: %d", ds.Budget)
	}
	regenBudget(&ds, t0.Add(30*time.Second), 5)
	if ds.Budget != 10 {
		t.Fatalf("partial minute must not regen: %d", ds.Budget)
	}
	regenBudget(&ds, t0.Add(150*time.Second), 5) // two whole minutes
	if ds.Budget != 20 {
		t.Fatalf("want 20 got %d", ds.Budget)
	}
	regenBudget(&ds, t0.Add(20*time.Minute), 5)
	if ds.Budget != 30 {
		t.Fatalf("regen must cap at max: %d", ds.Budget)
	}
}

func inc(id, layer string, cost, minTier int) pkgchaos.Incident {
	return pkgchaos.Incident{ID: id, Layer: layer, Cost: cost, MinTier: minTier}
}

func TestChooseRespectsBudgetAndTier(t *testing.T) {
	cands := []pkgchaos.Incident{inc("cheap", "workload", 5, 0), inc("pricey", "workload", 50, 0), inc("late", "security", 5, 3)}
	rng := rand.New(rand.NewSource(1))
	for i := 0; i < 20; i++ {
		got, ok := choose(cands, DirectorState{Budget: 10}, 1, rng)
		if !ok || got.ID != "cheap" {
			t.Fatalf("want only cheap, got %+v %v", got, ok)
		}
	}
	if _, ok := choose(cands, DirectorState{Budget: 1}, 5, rng); ok {
		t.Error("nothing affordable must yield no incident")
	}
	if got, _ := choose([]pkgchaos.Incident{inc("late", "security", 5, 3)}, DirectorState{Budget: 9}, 3, rng); got.ID != "late" {
		t.Error("min tier reached must unlock the incident")
	}
}

func TestChooseVariesChaos(t *testing.T) {
	cands := []pkgchaos.Incident{
		inc("a", "workload", 1, 0), inc("b", "workload", 1, 0),
		inc("c", "security", 1, 0), inc("d", "misinformation", 1, 0),
	}
	rng := rand.New(rand.NewSource(7))
	ds := DirectorState{Budget: 100, LayerCounts: map[string]int{}}
	seen := map[string]bool{}
	layers := map[string]bool{}
	for i := 0; i < 4; i++ {
		got, ok := choose(cands, ds, 5, rng)
		if !ok {
			t.Fatal("no pick")
		}
		if seen[got.ID] {
			t.Fatalf("repeated %s before pool exhausted", got.ID)
		}
		seen[got.ID] = true
		layers[got.Layer] = true
		ds.FiredIDs = append(ds.FiredIDs, got.ID)
		ds.LayerCounts[got.Layer]++
	}
	if len(layers) != 3 {
		t.Errorf("expected all layers rotated, got %v", layers)
	}
	// Pool exhausted: repeats are allowed again.
	if _, ok := choose(cands, ds, 5, rng); !ok {
		t.Error("exhausted pool must reset")
	}
}

func TestSeededChaosIsReproducible(t *testing.T) {
	cands := []pkgchaos.Incident{inc("a", "workload", 1, 0), inc("b", "workload", 1, 0), inc("c", "workload", 1, 0), inc("d", "workload", 1, 0)}
	run := func(seed int64) []string {
		ds := DirectorState{Budget: 100, LayerCounts: map[string]int{}}
		var out []string
		for i := 0; i < 4; i++ {
			got, _ := choose(cands, ds, 5, seededRNG(seed, ds.FiredCount))
			out = append(out, got.ID)
			ds.FiredIDs = append(ds.FiredIDs, got.ID)
			ds.FiredCount++
			ds.LayerCounts[got.Layer]++
		}
		return out
	}
	a, b := run(42), run(42)
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("same seed diverged: %v vs %v", a, b)
		}
	}
	differs := false
	for s := int64(1); s < 20 && !differs; s++ {
		o := run(s)
		for i := range a {
			if o[i] != a[i] {
				differs = true
			}
		}
	}
	if !differs {
		t.Error("different seeds should vary the sequence")
	}
}
