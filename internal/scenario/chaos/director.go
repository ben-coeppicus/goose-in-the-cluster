package chaos

import (
	"math/rand"
	"sort"
	"time"

	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
)

// DirectorState is the engine's private chaos bookkeeping (runs.director_state).
// All fields are additive over earlier versions; zero values are safe.
type DirectorState struct {
	Budget      int       `json:"budget"`
	MaxBudget   int       `json:"maxBudget"`
	LastFireAt  time.Time `json:"lastFireAt"`
	LastRegenAt time.Time `json:"lastRegenAt"`
	FiredCount  int       `json:"firedCount"`
	Defeated    bool      `json:"defeated"`
	FrozenUntil time.Time `json:"frozenUntil"`
	LastTier    int       `json:"lastTier"`
	// TierOverride pins the tier when a host tunes it (0 = follow the director).
	TierOverride int `json:"tierOverride,omitempty"`
	// FiredIDs and LayerCounts drive varied chaos: the director avoids repeats
	// and rotates across the four mischief layers (FR-19/44).
	FiredIDs    []string       `json:"firedIds,omitempty"`
	LayerCounts map[string]int `json:"layerCounts,omitempty"`
}

const (
	maxTier = 5
	// warmup is how long the director waits before it trusts performance.
	warmup = 5 * time.Minute
	// neutralPerformance is assumed while the flock is still warming up.
	neutralPerformance = 0.5
	// boostAbove / mercyBelow are the performance bands that shift the tier.
	boostAbove = 0.75
	mercyBelow = 0.25
)

// timeTier is the scripted escalation tier for the elapsed minutes (FR-20).
func timeTier(thresholds map[int]int, elapsedMinutes int) int {
	tier := 1
	for t, at := range thresholds {
		if t > tier && t <= maxTier && elapsedMinutes >= at {
			tier = t
		}
	}
	return tier
}

// effectiveTier lets the adaptive director read performance: a flock that is
// cruising is pushed one tier harder, a flock that is drowning gets mercy.
// A host override always wins. Performance is ignored during warm-up.
func effectiveTier(base int, performance float64, elapsed time.Duration, override int) int {
	if override > 0 {
		return clampTier(override)
	}
	if elapsed < warmup {
		return clampTier(base)
	}
	switch {
	case performance >= boostAbove:
		base++
	case performance < mercyBelow:
		base--
	}
	return clampTier(base)
}

func clampTier(t int) int {
	switch {
	case t < 1:
		return 1
	case t > maxTier:
		return maxTier
	}
	return t
}

// fireInterval is the gap between adaptive incidents: higher tiers fire more
// often, a struggling flock gets breathing room, and the module's chaos
// intensity knob (0–100, 0 = module default 50) scales the cadence.
func fireInterval(tier int, performance float64, intensity int) time.Duration {
	base := time.Duration(6-clampTier(tier)) * time.Minute
	if base < time.Minute {
		base = time.Minute
	}
	if performance < mercyBelow {
		base *= 2
	}
	if intensity <= 0 {
		intensity = 50
	}
	scaled := float64(base) * (1.5 - float64(intensity)/100)
	if min := float64(30 * time.Second); scaled < min {
		scaled = min
	}
	return time.Duration(scaled)
}

// regenBudget refills the budget for each whole minute since the last refill,
// capped at MaxBudget. It reports whether anything changed.
func regenBudget(ds *DirectorState, now time.Time, perMinute int) {
	if perMinute <= 0 {
		perMinute = 5
	}
	if ds.LastRegenAt.IsZero() {
		ds.LastRegenAt = now
		return
	}
	minutes := int(now.Sub(ds.LastRegenAt) / time.Minute)
	if minutes <= 0 {
		return
	}
	ds.LastRegenAt = ds.LastRegenAt.Add(time.Duration(minutes) * time.Minute)
	ds.Budget += minutes * perMinute
	if ds.Budget > ds.MaxBudget {
		ds.Budget = ds.MaxBudget
	}
}

// choose picks the next incident for varied chaos: only affordable, tier-
// eligible incidents; never a repeat until the pool is exhausted; and from
// the least-used mischief layer. rng makes the choice reproducible for a seed.
func choose(cands []pkgchaos.Incident, ds DirectorState, tier int, rng *rand.Rand) (pkgchaos.Incident, bool) {
	eligible := make([]pkgchaos.Incident, 0, len(cands))
	for _, in := range cands {
		if in.Cost <= ds.Budget && (in.MinTier == 0 || tier >= in.MinTier) {
			eligible = append(eligible, in)
		}
	}
	if len(eligible) == 0 {
		return pkgchaos.Incident{}, false
	}
	sort.SliceStable(eligible, func(i, j int) bool { return eligible[i].ID < eligible[j].ID })
	fresh := make([]pkgchaos.Incident, 0, len(eligible))
	fired := map[string]bool{}
	for _, id := range ds.FiredIDs {
		fired[id] = true
	}
	for _, in := range eligible {
		if !fired[in.ID] {
			fresh = append(fresh, in)
		}
	}
	if len(fresh) > 0 {
		eligible = fresh
	}
	least := -1
	for _, in := range eligible {
		if c := ds.LayerCounts[in.Layer]; least < 0 || c < least {
			least = c
		}
	}
	pool := eligible[:0:0]
	for _, in := range eligible {
		if ds.LayerCounts[in.Layer] == least {
			pool = append(pool, in)
		}
	}
	return pool[rng.Intn(len(pool))], true
}

// seededRNG returns a deterministic generator for a chaos seed, advanced by
// how many incidents already fired so each pick differs yet replays exactly.
func seededRNG(seed int64, fired int) *rand.Rand {
	return rand.New(rand.NewSource(seed*7919 + int64(fired)))
}

// clampTo keeps a stored timestamp from lying in the future of the play clock
// (state written before the pause-aware clock existed used wall time).
func clampTo(t, now time.Time) time.Time {
	if t.After(now) {
		return now
	}
	return t
}
