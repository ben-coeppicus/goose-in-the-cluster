package abilities

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// freeze describes a chaos freeze intervention.
type freeze struct {
	duration time.Duration
	effect   string
}

var (
	freezeStorm    = freeze{duration: 3 * time.Minute, effect: "chaos-frozen"}
	freezeReleases = freeze{duration: 2 * time.Minute, effect: "releases-frozen"}
)

// interveneFreeze freezes the chaos director for a short while: no new
// incidents fire until it lapses (SRE goose / release goose).
func interveneFreeze(f freeze) effect {
	return func(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
		if err := a.needRun(); err != nil {
			return err
		}
		if s.chaos == nil {
			return apperr.Conflict(apperr.CodeConflict, "the chaos engine is not running")
		}
		if err := s.chaos.Freeze(ctx, a.run.ID, f.duration); err != nil {
			return err
		}
		setEffect(res, f.effect)
		return nil
	}
}

// interveneContain contains the loudest live incident in the given layers
// (network goose: infrastructure/network; security goose: security).
func interveneContain(layers ...string) effect {
	return func(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
		if err := a.needRun(); err != nil {
			return err
		}
		if s.chaos == nil {
			return apperr.Conflict(apperr.CodeConflict, "the chaos engine is not running")
		}
		pick := loudest(s.activeAlerts(ctx, a), layers)
		if pick == nil {
			return apperr.Conflict(apperr.CodeConflict, "no live incident in your domain to contain")
		}
		if err := s.chaos.ContainAlert(ctx, pick.ID); err != nil {
			return err
		}
		setEffect(res, "incident-contained:"+pick.IncidentID)
		return nil
	}
}

var severityRank = map[string]int{"low": 1, "medium": 2, "high": 3, "critical": 4}

// loudest picks the most severe alert in the layers (newest on ties).
func loudest(alerts []storegen.ChaosAlert, layers []string) *storegen.ChaosAlert {
	var best *storegen.ChaosAlert
	for i := range alerts {
		al := &alerts[i]
		if !inLayers(al.Layer, layers) {
			continue
		}
		if best == nil || severityRank[al.Severity] > severityRank[best.Severity] {
			best = al
		}
	}
	return best
}

func inLayers(layer string, layers []string) bool {
	for _, l := range layers {
		if l == layer {
			return true
		}
	}
	return false
}

// interveneVote forces the endgame now: the hidden goose is revealed and the
// accusation, race and reveal scoring resolve (lead goose). Refused when the
// run has no hidden saboteur, so the use is not wasted.
func interveneVote(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	if err := a.needRun(); err != nil {
		return err
	}
	if s.endgame == nil {
		return apperr.Conflict(apperr.CodeConflict, "there is no endgame to force")
	}
	saboteur, err := s.endgame(ctx, a.run.ID)
	if err != nil {
		return err
	}
	if saboteur == "" {
		return apperr.Conflict(apperr.CodeConflict, "this run has no hidden saboteur to reveal")
	}
	setEffect(res, "vote-forced")
	return nil
}
