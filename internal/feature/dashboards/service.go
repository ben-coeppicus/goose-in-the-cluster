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
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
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

// Alerts lists a run's chaos alert feed.
func (s *Service) Alerts(ctx context.Context, runID string) ([]api.ChaosAlert, error) {
	rows, err := s.st.Q.ListChaosAlerts(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ChaosAlert, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectAlert(r))
	}
	return out, nil
}

// Leaderboard builds a session or local leaderboard from personal bests (FR-71).
func (s *Service) Leaderboard(ctx context.Context, scope, moduleSlug string, limit int) (api.Leaderboard, error) {
	players, err := s.st.Q.ListPlayers(ctx)
	if err != nil {
		return api.Leaderboard{}, apperr.Wrap(err)
	}
	entries := []api.LeaderboardEntry{}
	for _, pl := range players {
		bests, berr := s.st.Q.ListPersonalBests(ctx, pl.ID)
		if berr != nil {
			continue
		}
		for _, b := range bests {
			if moduleSlug != "" && b.ModuleSlug != moduleSlug {
				continue
			}
			entries = append(entries, api.LeaderboardEntry{
				PlayerId: &pl.ID, DisplayName: pl.DisplayName, ModuleSlug: b.ModuleSlug,
				Score: float32(b.Score), AchievedAt: parseTime(b.AchievedAt), RunId: b.RunID,
			})
		}
	}
	// Sort by score desc, assign ranks.
	for i := 0; i < len(entries); i++ {
		for j := i + 1; j < len(entries); j++ {
			if entries[j].Score > entries[i].Score {
				entries[i], entries[j] = entries[j], entries[i]
			}
		}
	}
	for i := range entries {
		entries[i].Rank = i + 1
	}
	if limit > 0 && len(entries) > limit {
		entries = entries[:limit]
	}
	lb := api.Leaderboard{Scope: api.LeaderboardScope(scope), Items: entries}
	if moduleSlug != "" {
		lb.ModuleSlug = &moduleSlug
	}
	return lb, nil
}

func (s *Service) fullRun(ctx context.Context, r storegen.Run) api.Run {
	run := api.Run{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase),
		StartedAt: parseTime(r.StartedAt), FlockId: &r.FlockID, CurrentBeatId: r.CurrentBeatID,
	}
	var cs api.ChaosState
	_ = jsonx.Unmarshal(r.Chaos, &cs)
	run.Chaos = cs
	var settings api.RunSettings
	_ = jsonx.Unmarshal(r.Settings, &settings)
	run.Settings = settings
	if objs, err := s.st.Q.ListObjectivesByRun(ctx, r.ID); err == nil {
		for _, o := range objs {
			run.Objectives = append(run.Objectives, projectObjective(o))
		}
	}
	run.Scoreboard, _ = s.scoring.Scoreboard(ctx, r.ID, s.weights(ctx, r))
	return run
}

func (s *Service) weights(_ context.Context, r storegen.Run) map[string]float64 {
	// Default equal weights; the runs service resolves variants for scoreboards.
	return map[string]float64{
		"speed": 1.0 / 6, "correctness": 1.0 / 6, "cost": 1.0 / 6,
		"style": 1.0 / 6, "learning": 1.0 / 6, "teamwork": 1.0 / 6,
	}
}

func runSummary(r storegen.Run) api.RunSummary {
	return api.RunSummary{
		Id: r.ID, ModuleSlug: r.ModuleSlug, ModuleTitle: r.ModuleTitle,
		Frame: api.Frame(r.Frame), Phase: api.RunPhase(r.Phase), StartedAt: parseTime(r.StartedAt),
		FlockId: &r.FlockID,
	}
}

func projectObjective(o storegen.Objective) api.Objective {
	obj := api.Objective{
		Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
		Verification: api.VerificationMode(o.Verification), State: api.ObjectiveState(o.State),
		Progress: float32(o.Progress), Weight: float32(o.Weight), Scope: api.ObjectiveScope(o.Scope),
		Secret: o.Secret != 0,
	}
	if o.VerifiedAt != nil {
		t := parseTime(*o.VerifiedAt)
		obj.VerifiedAt = &t
	}
	if c := jsonx.Strings(o.Concepts); len(c) > 0 {
		obj.Concepts = &c
	}
	if e := jsonx.Strings(o.Evidence); len(e) > 0 {
		obj.Evidence = &e
	}
	return obj
}

func projectBeat(b storegen.Beat) api.Beat {
	beat := api.Beat{Id: b.ID, Title: b.Title, Kind: api.BeatKind(b.Kind), Body: b.Body}
	if b.RevealedAt != nil {
		t := parseTime(*b.RevealedAt)
		beat.RevealedAt = &t
	}
	return beat
}

func projectLine(l storegen.NarratorLine) api.NarratorLine {
	return api.NarratorLine{
		Id: l.ID, Speaker: api.NarratorLineSpeaker(l.Speaker), Text: l.Text,
		Tone: api.NarratorTone(l.Tone), At: parseTime(l.At), CharacterId: l.CharacterID,
	}
}

func projectAlert(a storegen.ChaosAlert) api.ChaosAlert {
	alert := api.ChaosAlert{
		Id: a.ID, IncidentId: a.IncidentID, Layer: api.ChaosLayer(a.Layer),
		Severity: api.ChaosAlertSeverity(a.Severity), Title: a.Title, Status: api.AlertStatus(a.Status),
		FiredAt: parseTime(a.FiredAt), TargetRef: a.TargetRef,
	}
	if a.ContainedAt != nil {
		t := parseTime(*a.ContainedAt)
		alert.ContainedAt = &t
	}
	return alert
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
