package runs

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Weights resolves the scoring weights (variant override or module default).
func (s *Service) Weights(ctx context.Context, row storegen.Run) map[string]float64 {
	if row.ScoringVariant != nil {
		variants, err := s.content.ScoringVariants(ctx)
		if err == nil {
			for _, v := range variants {
				if v.Slug == *row.ScoringVariant {
					return map[string]float64{
						"speed": float64(v.Weights.Speed), "correctness": float64(v.Weights.Correctness),
						"cost": float64(v.Weights.Cost), "style": float64(v.Weights.Style),
						"learning": float64(v.Weights.Learning), "teamwork": float64(v.Weights.Teamwork),
					}
				}
			}
		}
	}
	m, err := s.content.InternalModule(ctx, row.ModuleSlug)
	if err != nil {
		return weightsMap(module.ScoringWeights{Speed: 1.0 / 6, Correctness: 1.0 / 6, Cost: 1.0 / 6, Style: 1.0 / 6, Learning: 1.0 / 6, Teamwork: 1.0 / 6})
	}
	return weightsMap(m.ScoringWeights)
}

func mergeKnobs(base module.DifficultyKnobs, override api.DifficultyKnobs) module.DifficultyKnobs {
	if override.ConceptTier != nil {
		base.ConceptTier = *override.ConceptTier
	}
	if override.ChaosIntensity != nil {
		base.ChaosIntensity = *override.ChaosIntensity
	}
	if override.TimePressure != nil {
		base.TimePressure = *override.TimePressure
	}
	if override.InformationScarcity != nil {
		base.InformationScarcity = *override.InformationScarcity
	}
	if override.CoordinationComplexity != nil {
		base.CoordinationComplexity = *override.CoordinationComplexity
	}
	return base
}
