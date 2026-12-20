package scenario

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// transition advances the run arc: brief→adventure→reckoning→debrief.
func (e *Engine) transition(ctx context.Context, run storegen.Run, m module.Module, res verifier.Result) {
	switch api.RunPhase(run.Phase) {
	case api.RunPhaseBrief:
		// Once the brief beat has landed, open the adventure.
		if run.CurrentBeatID != nil {
			e.advance(ctx, run.ID, api.RunPhaseAdventure)
		}
	case api.RunPhaseAdventure:
		if res.AllVerified || e.timeBudgetElapsed(run, m) {
			e.advance(ctx, run.ID, api.RunPhaseReckoning)
		}
	case api.RunPhaseReckoning:
		e.finalize(ctx, run, m)
		e.advance(ctx, run.ID, api.RunPhaseDebrief)
		_, _ = e.bus.Publish(ctx, events.Input{
			Type: "debrief.ready", RunID: run.ID, Actor: "system",
			Payload: api.DebriefReadyPayload{RunId: run.ID},
		})
	}
}

func (e *Engine) advance(ctx context.Context, runID string, phase api.RunPhase) {
	_ = e.st.Q.SetRunPhase(ctx, storegen.SetRunPhaseParams{Phase: string(phase), ID: runID})
	_, _ = e.bus.Publish(ctx, events.Input{
		Type: "run.phase", RunID: runID, Actor: "system",
		Payload: api.RunPhasePayload{RunId: runID, Phase: phase},
	})
}

// timeBudgetElapsed reports whether the module's time-pressure budget is
// spent, counting only played time (paused time is excluded).
func (e *Engine) timeBudgetElapsed(run storegen.Run, m module.Module) bool {
	budget := m.DifficultyKnobs.TimePressure
	if budget <= 0 {
		return false
	}
	// TimePressure maps to a minutes budget (higher pressure = shorter).
	minutes := 120 - budget
	if minutes < 15 {
		minutes = 15
	}
	return activeElapsed(run, time.Now().UTC()) >= time.Duration(minutes)*time.Minute
}
