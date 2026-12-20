package chaos

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func (e *Engine) pickIncident(ctx context.Context, m module.Module, tier, budget int) (pkgchaos.Incident, bool) {
	candidates := e.incidents(ctx, m)
	affordable := make([]pkgchaos.Incident, 0, len(candidates))
	for _, in := range candidates {
		if in.Cost <= budget && (in.MinTier == 0 || tier >= in.MinTier) {
			affordable = append(affordable, in)
		}
	}
	if len(affordable) == 0 {
		return pkgchaos.Incident{}, false
	}
	return affordable[e.rng.Intn(len(affordable))], true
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
		out = append(out, p.Incidents...)
	}
	return out
}

func fireInterval(tier int, performance float64) time.Duration {
	base := time.Duration(6-tier) * time.Minute // higher tier = more frequent
	if base < time.Minute {
		base = time.Minute
	}
	// Adaptive: ease off when performance is low (flock drowning).
	if performance < 0.3 {
		base *= 2
	}
	return base
}

func percent(budget, maxBudget int) int {
	if maxBudget <= 0 {
		return 0
	}
	return budget * 100 / maxBudget
}
