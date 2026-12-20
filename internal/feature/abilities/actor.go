package abilities

import (
	"context"
	"sort"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// actor is who is using an ability and the table they are playing at.
type actor struct {
	grant  storegen.AbilityGrant
	player storegen.Player
	flock  *storegen.Flock
	run    *storegen.Run
}

func (a *actor) runID() string {
	if a.run == nil {
		return ""
	}
	return a.run.ID
}

// actorFor resolves the player, their flock and its active run.
func (s *Service) actorFor(ctx context.Context, playerID string, grant storegen.AbilityGrant) (*actor, error) {
	pl, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return nil, apperr.NotFound("player-not-found", "no such player")
	}
	ac := &actor{grant: grant, player: pl}
	if pl.FlockID != nil {
		if f, ferr := s.st.Q.GetFlock(ctx, *pl.FlockID); ferr == nil {
			ac.flock = &f
			if f.ActiveRunID != nil {
				if r, rerr := s.st.Q.GetRun(ctx, *f.ActiveRunID); rerr == nil {
					ac.run = &r
				}
			}
		}
	}
	return ac, nil
}

// needRun refuses abilities that act on a run when the player has none.
func (a *actor) needRun() error {
	if a.run == nil {
		return apperr.Conflict(apperr.CodeConflict, "this ability needs an active run")
	}
	return nil
}

// namespaces are the play namespaces the actor's table works in: the flock's
// home territory plus the module's staged namespaces.
func (s *Service) namespaces(ctx context.Context, a *actor) []string {
	seen := map[string]bool{}
	var out []string
	add := func(ns ...string) {
		for _, n := range ns {
			if n != "" && !seen[n] {
				seen[n] = true
				out = append(out, n)
			}
		}
	}
	if a.flock != nil {
		add(jsonx.Strings(a.flock.HomeNamespaces)...)
	}
	if a.run != nil {
		if m, err := s.content.InternalModule(ctx, a.run.ModuleSlug); err == nil {
			add(m.Staging.Namespaces...)
		}
	}
	sort.Strings(out)
	return out
}

// activeAlerts are the run's uncontained goose incidents, newest first.
func (s *Service) activeAlerts(ctx context.Context, a *actor) []storegen.ChaosAlert {
	if a.run == nil {
		return nil
	}
	all, err := s.st.Q.ListActiveAlerts(ctx)
	if err != nil {
		return nil
	}
	var out []storegen.ChaosAlert
	for _, al := range all {
		if al.RunID == a.run.ID {
			out = append(out, al)
		}
	}
	return out
}

// openObjectives are the run's visible, unverified objectives.
func (s *Service) openObjectives(ctx context.Context, a *actor) []storegen.Objective {
	if a.run == nil {
		return nil
	}
	rows, err := s.st.Q.ListVisibleObjectivesByRun(ctx, a.run.ID)
	if err != nil {
		return nil
	}
	var out []storegen.Objective
	for _, o := range rows {
		if o.State != "verified" {
			out = append(out, o)
		}
	}
	return out
}
