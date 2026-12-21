package chaos

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// pickIncident chooses the next adaptive incident (varied chaos, FR-44). A
// run's chaosSeed makes the sequence reproducible; otherwise it is random.
func (e *Engine) pickIncident(ctx context.Context, run storegen.Run, m module.Module, tier int, ds DirectorState) (pkgchaos.Incident, bool) {
	rng := e.rng
	if seed, ok := seedOf(run); ok {
		rng = seededRNG(seed, ds.FiredCount)
	}
	return choose(e.incidents(ctx, m), ds, tier, rng)
}

func (e *Engine) findIncident(ctx context.Context, run storegen.Run, id string) (pkgchaos.Incident, bool) {
	// Resolve the incident across the run's chaos packs.
	packSlugs := jsonx.Strings(run.ChaosPacks)
	for _, slug := range packSlugs {
		p, err := e.packs(ctx, slug)
		if err != nil {
			continue
		}
		for _, in := range p.Incidents {
			if in.ID == id {
				return in, true
			}
		}
	}
	return pkgchaos.Incident{}, false
}

func (e *Engine) incidents(ctx context.Context, m module.Module) []pkgchaos.Incident {
	var out []pkgchaos.Incident
	for _, slug := range m.Chaos.Packs {
		p, err := e.packs(ctx, slug)
		if err != nil {
			continue
		}
		for _, in := range p.Incidents {
			if playsInModule(in, m) {
				out = append(out, in)
			}
		}
	}
	return out
}

// playsInModule reports whether an incident's target namespace belongs to the
// module's play area. Incidents with no namespace (false logs, DNS trouble)
// and modules that stage no namespaces are never filtered.
func playsInModule(in pkgchaos.Incident, m module.Module) bool {
	ns := in.Effect.Params["namespace"]
	if ns == "" || len(m.Staging.Namespaces) == 0 {
		return true
	}
	for _, n := range m.Staging.Namespaces {
		if n == ns {
			return true
		}
	}
	return false
}

func percent(budget, maxBudget int) int {
	if maxBudget <= 0 {
		return 0
	}
	return budget * 100 / maxBudget
}

// seedOf reads the replay chaos seed (FR-44) from the run's modifiers.
func seedOf(run storegen.Run) (int64, bool) {
	var mods api.ReplayModifiers
	if jsonx.Unmarshal(run.Modifiers, &mods) != nil || mods.ChaosSeed == nil {
		return 0, false
	}
	return int64(*mods.ChaosSeed), true
}

// intensityOf reads the run's chaos-intensity knob (0 = module default).
func intensityOf(run storegen.Run) int {
	var rs api.RunSettings
	if jsonx.Unmarshal(run.Settings, &rs) != nil || rs.Difficulty.ChaosIntensity == nil {
		return 0
	}
	return *rs.Difficulty.ChaosIntensity
}
