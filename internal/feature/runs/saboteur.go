package runs

import (
	"context"
	"math/rand"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// pickIndex chooses among n candidates; tests replace it for determinism.
var pickIndex = rand.Intn

func historyKey(flockID string) string { return "saboteur:history:" + flockID }

// chooseSaboteur picks the hidden goose among the seats. With saboteur
// rotation (FR-44) the flock's recent saboteurs sit out until everyone has had
// a turn; otherwise anyone may be picked again, but never a solo table.
func chooseSaboteur(seats []seat, history []string, rotate bool) string {
	candidates := make([]string, 0, len(seats))
	for _, s := range seats {
		candidates = append(candidates, s.PlayerID)
	}
	if rotate {
		recent := map[string]bool{}
		for _, id := range history {
			recent[id] = true
		}
		fresh := candidates[:0:0]
		for _, id := range candidates {
			if !recent[id] {
				fresh = append(fresh, id)
			}
		}
		if len(fresh) > 0 {
			candidates = fresh
		}
	}
	return candidates[pickIndex(len(candidates))]
}

// defaultSecretObjectives give the saboteur direction and a win condition when
// the module authors none: sow plausible chaos (driven by the public trail) and
// stay unaccused (decided at the endgame).
func defaultSecretObjectives(runID string) []module.Objective {
	suffix := runID[max(0, len(runID)-8):]
	return []module.Objective{
		{
			ID: "sabotage-chaos-" + suffix, Title: "Sow plausible chaos",
			Description: "Cause three damaging acts that pass for the goose's ordinary mischief.",
			Verb:        "fix", Verification: "declaration", Weight: 1, Secret: true,
			Check: module.Check{Kind: trail.CheckSabotageActs, Params: map[string]string{"acts": "3"}},
		},
		{
			ID: "sabotage-unaccused-" + suffix, Title: "Stay unaccused",
			Description: "Reach the end of the module without the flock naming you.",
			Verb:        "investigate", Verification: "declaration", Weight: 1, Secret: true,
			Check: module.Check{Kind: "unaccused"},
		},
	}
}

// assignSaboteur secretly picks the saboteur, records them (host-side kv) and
// returns the secret objectives assigned to them. Authored secret objectives
// are used when the module has them. Secret objectives never block the table's
// own completion, so they are declaration-verified: their progress still comes
// from monitored play, never from a claim (FR-27/31).
func (s *Service) assignSaboteur(ctx context.Context, runID, flockID string, m module.Module, seats []seat) ([]draft, error) {
	history := jsonx.Strings(kvValue(s, ctx, historyKey(flockID)))
	saboteur := chooseSaboteur(seats, history, m.AvailableMods.SaboteurRotation)
	now := time.Now().UTC().Format(time.RFC3339)
	for key, val := range map[string]string{
		trail.SaboteurKey(runID): saboteur,
		historyKey(flockID):      jsonx.ToString(append(history, saboteur)),
	} {
		if err := s.st.Q.SetKV(ctx, storegen.SetKVParams{Key: key, Value: val, UpdatedAt: now}); err != nil {
			return nil, apperr.Wrap(err)
		}
	}
	var secrets []module.Objective
	for _, o := range m.Objectives {
		if o.Secret {
			secrets = append(secrets, o)
		}
	}
	if len(secrets) == 0 {
		secrets = defaultSecretObjectives(runID)
	}
	out := make([]draft, 0, len(secrets))
	for _, o := range secrets {
		o.Secret, o.Verification = true, string("declaration")
		out = append(out, draft{Objective: o, Assignee: saboteur})
	}
	return out, nil
}

// kvValue reads a kv value, "" when absent.
func kvValue(s *Service, ctx context.Context, key string) string {
	if kv, err := s.st.Q.GetKV(ctx, key); err == nil {
		return kv.Value
	}
	return ""
}
