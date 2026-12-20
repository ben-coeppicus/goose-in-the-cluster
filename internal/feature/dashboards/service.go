// Package dashboards builds the read-only aggregates: the stage dashboard (one
// payload for the TV, FR-48) and the host dashboard (full overview). Hot reads
// support compact/fields projection and ETag (NFR-1).
package dashboards

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/flocks"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/session"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service builds dashboard aggregates.
type Service struct {
	st      *store.Store
	session *session.Service
	flocks  *flocks.Service
	cluster *cluster.Service
	scoring *scoring.Service
}

// New builds the dashboards service.
func New(st *store.Store, sess *session.Service, fl *flocks.Service, cl *cluster.Service, sc *scoring.Service) *Service {
	return &Service{st: st, session: sess, flocks: fl, cluster: cl, scoring: sc}
}

// Stage builds the big-screen aggregate (read-only).
func (s *Service) Stage(ctx context.Context, _ httpx.Principal) (api.StageDashboard, error) {
	sess, err := s.session.Get(ctx, httpx.Principal{Kind: api.PrincipalView})
	if err != nil {
		return api.StageDashboard{}, err
	}
	d := api.StageDashboard{
		Session: sess, GeneratedAt: time.Now().UTC(),
		Geese: []api.GooseAvatar{}, Objectives: []api.Objective{},
		Narration: []api.NarratorLine{}, Alerts: []api.ChaosAlert{},
	}
	if v, verr := s.cluster.Vitals(ctx); verr == nil {
		d.Vitals = v
	}
	run, err := s.st.Q.GetActiveRun(ctx)
	if err == nil && run.ID != "" {
		rs := runSummary(run)
		d.Run = &rs
		d.Scoreboard, _ = s.scoring.Scoreboard(ctx, run.ID, s.weights(ctx, run))
		if objs, oerr := s.st.Q.ListVisibleObjectivesByRun(ctx, run.ID); oerr == nil {
			for _, o := range objs {
				d.Objectives = append(d.Objectives, projectObjective(o))
			}
		}
		if run.CurrentBeatID != nil {
			if b, berr := s.st.Q.GetBeat(ctx, *run.CurrentBeatID); berr == nil {
				beat := projectBeat(b)
				d.CurrentBeat = &beat
			}
		}
		if lines, lerr := s.st.Q.ListNarratorLines(ctx, storegen.ListNarratorLinesParams{RunID: run.ID, Limit: 10}); lerr == nil {
			for i := len(lines) - 1; i >= 0; i-- {
				d.Narration = append(d.Narration, projectLine(lines[i]))
			}
		}
		if alerts, aerr := s.st.Q.ListChaosAlerts(ctx, run.ID); aerr == nil {
			for _, a := range alerts {
				d.Alerts = append(d.Alerts, projectAlert(a))
			}
		}
	}
	// The live flock across all flocks.
	if fl, ferr := s.flocks.List(ctx); ferr == nil {
		for _, f := range fl {
			if geese, gerr := s.flocks.Geese(ctx, f.Id); gerr == nil {
				d.Geese = append(d.Geese, geese...)
			}
		}
	}
	return d, nil
}

// Host builds the host's full overview.
func (s *Service) Host(ctx context.Context) (api.HostDashboard, error) {
	sess, err := s.session.Get(ctx, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil {
		return api.HostDashboard{}, err
	}
	d := api.HostDashboard{Session: sess, GeneratedAt: time.Now().UTC(), Flocks: []api.Flock{}, Runs: []api.Run{}}
	if fl, ferr := s.flocks.List(ctx); ferr == nil {
		d.Flocks = fl
	}
	runs, err := s.st.Q.ListRuns(ctx)
	if err == nil {
		chaos := []struct {
			Chaos api.ChaosState `json:"chaos"`
			RunId api.ULID       `json:"runId"`
		}{}
		for _, r := range runs {
			if r.Phase == string(api.RunPhaseEnded) {
				continue
			}
			full := s.fullRun(ctx, r)
			d.Runs = append(d.Runs, full)
			chaos = append(chaos, struct {
				Chaos api.ChaosState `json:"chaos"`
				RunId api.ULID       `json:"runId"`
			}{Chaos: full.Chaos, RunId: r.ID})
		}
		d.Chaos = &chaos
	}
	// Pending counts.
	if rr, rerr := s.st.Q.ListPendingRoleRequests(ctx); rerr == nil {
		d.Pending.RoleRequests = len(rr)
	}
	if honks, herr := s.st.Q.ListOpenHonks(ctx); herr == nil {
		d.Pending.OpenHonks = len(honks)
	}
	if flags, ferr := s.st.Q.ListFlags(ctx); ferr == nil {
		d.Pending.Flags = len(flags)
	}
	d.Pending.MetricsConsent = sess.MetricsConsent
	return d, nil
}
