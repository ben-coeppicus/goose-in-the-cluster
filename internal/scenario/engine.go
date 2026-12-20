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
	badges   BadgeAwarder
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
		if _, err := e.runs.SyncTrail(ctx, run.ID); err != nil {
			e.log.V(1).Info("trail sync", "run", run.ID, "err", err.Error())
		}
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

// BadgeAwarder grants verified-play badges for a finished run (FR-51). The
// learning service satisfies it; an interface keeps the engine decoupled.
type BadgeAwarder interface {
	AwardVerifiedPlayBadges(ctx context.Context, runID string) (int, error)
}

// WithBadges sets the badge awarder used when a run finishes.
func (e *Engine) WithBadges(b BadgeAwarder) *Engine { e.badges = b; return e }
