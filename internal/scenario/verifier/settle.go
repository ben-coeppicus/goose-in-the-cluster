package verifier

import (
	"context"
	"math"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// SlippedPrefix marks settled gap evidence so the debrief can tell what slipped
// from what was proven.
const SlippedPrefix = "slipped: "

func prefixed(prefix string, in []string) []string {
	out := make([]string, len(in))
	for i, s := range in {
		out[i] = prefix + s
	}
	return out
}

// Settle takes the final reading at the reckoning: every objective that did
// not verify is scored as partial (real measured progress) or missed, with the
// gaps recorded as its evidence. There is no hard fail (FR-34): the ending and
// debrief reflect exactly what the cluster shows, and what slipped is named.
// Objectives with no monitoring evidence, such as bare declarations, can only
// be missed — declarations never earn points (FR-31).
func (e *Engine) Settle(ctx context.Context, runID string) error {
	objectives, err := e.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil {
		return err
	}
	for _, o := range objectives {
		if o.State == string(api.ObjectiveStateVerified) {
			continue
		}
		var check module.Check
		_ = jsonx.Unmarshal(o.CheckSpec, &check)
		declaration := o.Verification == string(api.VerificationModeDeclaration)
		out := e.evaluate(ctx, check)
		if out.Verified && !declaration {
			// The cluster caught up at the last moment: it counts.
			now := time.Now().UTC().Format(time.RFC3339)
			if err := e.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
				State: string(api.ObjectiveStateVerified), Progress: 100, VerifiedAt: &now,
				Evidence: jsonx.ToString(out.Evidence), ID: o.ID,
			}); err != nil {
				return err
			}
			continue
		}
		progress := math.Max(out.Progress, o.Progress)
		if declaration {
			progress = 0 // a declaration is never partial credit
		}
		state, gaps := api.ObjectiveStateMissed, out.Gaps
		if progress > 0 {
			state = api.ObjectiveStatePartial
		}
		if len(gaps) == 0 {
			gaps = []string{"no monitored evidence by the reckoning"}
		}
		gaps = prefixed(SlippedPrefix, gaps)
		if err := e.st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
			State: string(state), Progress: progress, Evidence: jsonx.ToString(gaps), ID: o.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}
