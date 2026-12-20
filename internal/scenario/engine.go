// Package scenario is the automated goose-master: a tick loop that drives live
// runs — clockwork chaos, the reactive director, objective verification against
// real cluster state, scoring, beat progression and phase transitions. A human
// host can take the wheel at any time (FR-47); the engine yields to manual mode.
package scenario

import (
	"context"
	"time"

	"github.com/go-logr/logr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Engine is the goose-master tick loop. It implements manager.Runnable.
type Engine struct {
	st       *store.Store
	bus      *events.Bus
	content  *content.Service
	runs     *runs.Service
	chaos    *chaos.Engine
	verifier *verifier.Engine
	story    *story.Director
	scoring  *scoring.Service
	cluster  *cluster.Service
	interval time.Duration
	log      logr.Logger
}

// New builds the engine.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service, runsSvc *runs.Service,
	ch *chaos.Engine, v *verifier.Engine, dir *story.Director, sc *scoring.Service, cl *cluster.Service,
	interval time.Duration, log logr.Logger) *Engine {
	if interval <= 0 {
		interval = 5 * time.Second
	}
	return &Engine{st: st, bus: bus, content: contentSvc, runs: runsSvc, chaos: ch,
		verifier: v, story: dir, scoring: sc, cluster: cl, interval: interval, log: log}
}

// Start runs the tick loop until ctx is cancelled.
func (e *Engine) Start(ctx context.Context) error {
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()
	vitalsTicker := time.NewTicker(15 * time.Second)
	defer vitalsTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-vitalsTicker.C:
			if _, err := e.cluster.Collect(ctx); err != nil {
				e.log.V(1).Info("vitals collect", "err", err.Error())
			}
		case <-ticker.C:
			if err := e.tick(ctx); err != nil {
				e.log.V(1).Info("scenario tick", "err", err.Error())
			}
		}
	}
}

func (e *Engine) tick(ctx context.Context) error {
	live, err := e.st.Q.ListLiveRuns(ctx)
	if err != nil {
		return err
	}
	for _, run := range live {
		m, merr := e.content.InternalModule(ctx, run.ModuleSlug)
		if merr != nil {
			continue
		}
		performance := e.performance(ctx, run.ID)
		if err := e.chaos.Tick(ctx, run, m, performance); err != nil {
			e.log.V(1).Info("chaos tick", "run", run.ID, "err", err.Error())
		}
		if err := e.story.Tick(ctx, run, m); err != nil {
			e.log.V(1).Info("story tick", "run", run.ID, "err", err.Error())
		}
		res, err := e.verifier.VerifyRun(ctx, run.ID, e.runs.Weights(ctx, run))
		if err != nil {
			e.log.V(1).Info("verify", "run", run.ID, "err", err.Error())
		}
		e.syncMood(ctx, run)
		e.transition(ctx, run, m, res)
	}
	return nil
}

// performance is the verified-objective fraction, feeding the adaptive director.
func (e *Engine) performance(ctx context.Context, runID string) float64 {
	objectives, err := e.st.Q.ListObjectivesByRun(ctx, runID)
	if err != nil || len(objectives) == 0 {
		return 0.5
	}
	verified, total := 0, 0
	for _, o := range objectives {
		if o.Verification == string(api.VerificationModeDeclaration) {
			continue
		}
		total++
		if o.State == string(api.ObjectiveStateVerified) {
			verified++
		}
	}
	if total == 0 {
		return 0.5
	}
	return float64(verified) / float64(total)
}

func (e *Engine) syncMood(ctx context.Context, run storegen.Run) {
	var cs api.ChaosState
	if jsonx.Unmarshal(run.Chaos, &cs) != nil {
		return
	}
	mood := story.MoodForTier(cs.Tier)
	if string(mood) != run.NarratorMood {
		_ = e.story.SetMood(ctx, run.ID, mood)
	}
}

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
	started := parseTime(run.StartedAt)
	return time.Now().UTC().Sub(started) >= time.Duration(minutes)*time.Minute
}

// finalize awards badges for verified concepts and records personal bests.
func (e *Engine) finalize(ctx context.Context, run storegen.Run, _ module.Module) {
	objectives, _ := e.st.Q.ListObjectivesByRun(ctx, run.ID)
	players, _ := e.st.Q.ListRunPlayers(ctx, run.ID)
	now := time.Now().UTC().Format(time.RFC3339)
	for _, o := range objectives {
		if o.State != string(api.ObjectiveStateVerified) {
			continue
		}
		for _, concept := range jsonx.Strings(o.Concepts) {
			for _, rp := range players {
				_ = e.st.Q.AwardBadge(ctx, storegen.AwardBadgeParams{
					PlayerID: rp.PlayerID, BadgeID: concept, AwardedAt: now, RunID: &run.ID, Evidence: "[]",
				})
			}
		}
	}
	// Personal best from the flock score.
	if sb, err := e.scoring.Scoreboard(ctx, run.ID, e.runs.Weights(ctx, run)); err == nil {
		for _, ps := range sb.Players {
			_ = e.st.Q.UpsertPersonalBest(ctx, storegen.UpsertPersonalBestParams{
				PlayerID: ps.PlayerId, ModuleSlug: run.ModuleSlug, Score: float64(ps.Total),
				AchievedAt: now, RunID: &run.ID,
			})
			_ = e.st.Q.AddCareerPoints(ctx, storegen.AddCareerPointsParams{
				CareerPoints: int64(ps.Total / 10), GooseRank: rankForPoints(int(ps.Total)), ID: ps.PlayerId,
			})
		}
	}
	_ = e.st.Q.SetRunDebriefAvailable(ctx, storegen.SetRunDebriefAvailableParams{DebriefAvailable: 1, ID: run.ID})
}

func rankForPoints(total int) string {
	switch {
	case total >= 90:
		return "chief-goose"
	case total >= 75:
		return "principal-goose"
	case total >= 60:
		return "staff-goose"
	case total >= 45:
		return "senior-goose"
	case total >= 25:
		return "goose"
	case total >= 10:
		return "gosling"
	default:
		return "intern-goose"
	}
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
