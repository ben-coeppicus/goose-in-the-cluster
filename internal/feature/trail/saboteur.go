package trail

import (
	"context"
	"strconv"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// SaboteurKey is the kv key holding a saboteur run's hidden goose (host-side
// bookkeeping; never projected to players).
func SaboteurKey(runID string) string { return "saboteur:" + runID }

// CheckSabotageActs is the secret-objective check kind the trail drives: the
// saboteur completes it by performing params["acts"] damaging actions.
const CheckSabotageActs = "saboteurActs"

// bumpSaboteur advances the saboteur's secret "acts" objectives when the actor
// is the hidden goose and the action did damage. Progress comes from what the
// monitoring saw, never from a declaration (FR-31); the public trail shows the
// act like any other (FR-27).
func (t *Trail) bumpSaboteur(ctx context.Context, runID string, a Action) {
	if !a.Destructive {
		return
	}
	kv, err := t.st.Q.GetKV(ctx, SaboteurKey(runID))
	if err != nil || kv.Value != a.PlayerID {
		return
	}
	objectives, err := t.st.Q.ListSecretObjectivesByPlayer(ctx, storegen.ListSecretObjectivesByPlayerParams{
		RunID: runID, AssigneePlayerID: &a.PlayerID,
	})
	if err != nil {
		return
	}
	for _, o := range objectives {
		var check module.Check
		_ = jsonx.Unmarshal(o.CheckSpec, &check)
		if check.Kind != CheckSabotageActs || o.Progress >= 100 {
			continue
		}
		acts, _ := strconv.Atoi(check.Params["acts"])
		if acts <= 0 {
			acts = 3
		}
		progress := min(100, o.Progress+100/float64(acts))
		if progress > 99 && progress < 100 {
			progress = 100 // rounding: the last act completes it
		}
		_ = t.st.Q.SetObjectiveProgress(ctx, storegen.SetObjectiveProgressParams{Progress: progress, ID: o.ID})
	}
}
