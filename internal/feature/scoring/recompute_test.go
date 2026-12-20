package scoring

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type fixture struct {
	svc    *Service
	ctx    context.Context
	run    storegen.Run
	player storegen.Player
	obj    storegen.Objective
	q      *storegen.Queries
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	st := testutil.NewStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	fl, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{ID: ids.New(), Name: "F", HomeNamespaces: "[]", CreatedAt: now})
	if err != nil {
		t.Fatal(err)
	}
	p, err := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: "Ada", Role: "sre", FlockID: &fl.ID, Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: fl.ID, ModuleSlug: "m", ModuleTitle: "M", Frame: "coop", Phase: "adventure",
		StartedAt: now, Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: p.ID, Role: "sre"}); err != nil {
		t.Fatal(err)
	}
	obj, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
		ID: ids.New(), RunID: run.ID, Title: "O", Verb: "fix", Verification: "monitoring", State: "active",
		Weight: 1, Scope: "flock", AssignedRoleIds: "[]", Concepts: `["observability"]`, CheckSpec: "{}",
	})
	if err != nil {
		t.Fatal(err)
	}
	return fixture{svc: New(st, testutil.NewBus(st)), ctx: ctx, run: run, player: p, obj: obj, q: st.Q}
}

func (f fixture) verify(t *testing.T) {
	t.Helper()
	at := time.Now().UTC().Format(time.RFC3339)
	if err := f.q.UpdateObjectiveState(f.ctx, storegen.UpdateObjectiveStateParams{
		State: "verified", Progress: 100, VerifiedAt: &at, Evidence: "[]", ID: f.obj.ID,
	}); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) raw(t *testing.T, dim api.ScoringDimension) float64 {
	t.Helper()
	rows, err := f.q.ListScoresByPlayer(f.ctx, storegen.ListScoresByPlayerParams{RunID: f.run.ID, PlayerID: f.player.ID})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Dimension == string(dim) {
			return r.Raw
		}
	}
	return -1
}

func TestRecomputeDerivesAllSixDimensions(t *testing.T) {
	f := newFixture(t)
	f.svc.Recompute(f.ctx, f.run.ID)
	for _, d := range Dimensions {
		if got := f.raw(t, d); got != 0 {
			t.Errorf("%s before any verified play = %v, want 0 (declarations never score)", d, got)
		}
	}

	f.verify(t)
	// Quiz, badge from this run, instructor rating and a table message add evidence.
	f.q.AwardBadge(f.ctx, storegen.AwardBadgeParams{PlayerID: f.player.ID, BadgeID: "observability", AwardedAt: time.Now().UTC().Format(time.RFC3339), RunID: &f.run.ID, Evidence: "[]"})
	f.q.UpsertQuizAnswers(f.ctx, storegen.UpsertQuizAnswersParams{ID: ids.New(), RunID: f.run.ID, PlayerID: f.player.ID, Phase: "post", Answers: "[]", Score: 100, Correct: 2, Total: 2, At: "2026-01-01T00:00:00Z"})
	rating := int64(5)
	f.q.CreateFeedback(f.ctx, storegen.CreateFeedbackParams{ID: ids.New(), RunID: f.run.ID, AuthorID: "host", PlayerID: &f.player.ID, Text: "elegant", Rating: &rating, At: "2026-01-01T00:00:00Z"})
	f.q.CreateMessage(f.ctx, storegen.CreateMessageParams{ID: ids.New(), RunID: f.run.ID, PlayerID: f.player.ID, DisplayName: "Ada", Channel: "table", Text: "on it", At: "2026-01-01T00:00:00Z"})

	f.svc.Recompute(f.ctx, f.run.ID)
	want := map[api.ScoringDimension]func(float64) bool{
		api.ScoringDimensionSpeed:       func(v float64) bool { return v > 90 },
		api.ScoringDimensionCorrectness: func(v float64) bool { return v == 100 },
		api.ScoringDimensionCost:        func(v float64) bool { return v == 70 },
		api.ScoringDimensionStyle:       func(v float64) bool { return v == 100 },
		api.ScoringDimensionLearning:    func(v float64) bool { return v == 10+20+20 },
		api.ScoringDimensionTeamwork:    func(v float64) bool { return v == 25+2 },
	}
	for d, ok := range want {
		if got := f.raw(t, d); !ok(got) {
			t.Errorf("%s = %v", d, got)
		}
	}
}

func TestAdjustmentsSurviveRecompute(t *testing.T) {
	f := newFixture(t)
	f.verify(t)
	if err := f.svc.Adjudicate(f.ctx, f.run.ID, f.player.ID, "host", api.ScoreAdjustmentRequest{
		Reason: "elegant rollback",
		Adjustments: []struct {
			Delta     float32              `json:"delta"`
			Dimension api.ScoringDimension `json:"dimension"`
		}{{Delta: -20, Dimension: api.ScoringDimensionCorrectness}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.RecordDelta(f.ctx, f.run.ID, f.player.ID, api.ScoringDimensionLearning, 2); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ { // idempotent
		f.svc.Recompute(f.ctx, f.run.ID)
		if got := f.raw(t, api.ScoringDimensionCorrectness); got != 80 {
			t.Fatalf("correctness after adjudication = %v, want 80", got)
		}
		if got := f.raw(t, api.ScoringDimensionLearning); got != 2 {
			t.Fatalf("learning after system delta = %v, want 2", got)
		}
	}
	sb, err := f.svc.Scoreboard(f.ctx, f.run.ID, map[string]float64{"correctness": 1})
	if err != nil || len(sb.Players) != 1 || sb.Players[0].Total != 80 {
		t.Fatalf("scoreboard: %v %+v", err, sb)
	}
}
