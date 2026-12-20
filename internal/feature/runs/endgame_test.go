package runs

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func TestResolveMixesMechanisms(t *testing.T) {
	all := []string{MechVote, MechRace, MechReveal}
	tests := []struct {
		name       string
		in         Inputs
		wantWinner string
		wantCaught bool
		wantRace   bool
	}{
		{"flock names the saboteur", Inputs{Saboteur: "s", Eligible: 4, Votes: map[string]int{"s": 3}, Mechanisms: all, SecretTotal: 1, SecretDone: 1}, "flock", true, false},
		{"catching them voids the race win", Inputs{Saboteur: "s", Eligible: 4, Votes: map[string]int{"s": 2}, SecretTotal: 1, SecretDone: 1}, "flock", true, false},
		{"wrong accusation hands the saboteur the win", Inputs{Saboteur: "s", Eligible: 4, Votes: map[string]int{"x": 3}, Mechanisms: all}, "saboteur", false, false},
		{"a tie is inconclusive, race decides", Inputs{Saboteur: "s", Eligible: 4, Votes: map[string]int{"s": 2, "x": 2}, SecretTotal: 2, SecretDone: 2}, "saboteur", false, true},
		{"too few votes is inconclusive", Inputs{Saboteur: "s", Eligible: 6, Votes: map[string]int{"s": 2}, SecretTotal: 1, SecretDone: 0}, "flock", false, false},
		{"vote-only module: never identified", Inputs{Saboteur: "s", Eligible: 4, Mechanisms: []string{MechVote}}, "saboteur", false, false},
		{"race-only module: unfinished objectives lose", Inputs{Saboteur: "s", Eligible: 4, Mechanisms: []string{MechRace}, SecretTotal: 2, SecretDone: 1}, "flock", false, false},
		{"reveal-only: heavy damage, little evidence", Inputs{Saboteur: "s", Eligible: 4, Mechanisms: []string{MechReveal}, Damage: 100}, "saboteur", false, false},
		{"reveal-only: read from the evidence", Inputs{Saboteur: "s", Eligible: 4, Mechanisms: []string{MechReveal}, Damage: 10, Evidence: 80, Suspicion: 60}, "flock", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := Resolve(tc.in)
			if out.Winner != tc.wantWinner || out.Caught != tc.wantCaught || out.RaceWon != tc.wantRace {
				t.Fatalf("got %+v", out)
			}
		})
	}
}

func TestRevealScoreBounds(t *testing.T) {
	if got := revealScore(100, 0, 0); got != 15 {
		t.Errorf("max = %v", got)
	}
	if got := revealScore(0, 100, 100); got != -10 {
		t.Errorf("min = %v", got)
	}
	if revealScore(60, 10, 10) <= revealScore(60, 60, 60) {
		t.Error("more evidence/suspicion must lower the saboteur's reveal score")
	}
}

func TestAdaptKnobsEasesAndTightens(t *testing.T) {
	base := module.DifficultyKnobs{ConceptTier: 3, ChaosIntensity: 50, TimePressure: 50, InformationScarcity: 50, CoordinationComplexity: 50}
	if up := adaptKnobs(base, 1.0); up.ChaosIntensity <= 50 || up.TimePressure <= 50 || up.ConceptTier != 3 {
		t.Errorf("a strong table should meet more pressure: %+v", up)
	}
	if down := adaptKnobs(base, 0.1); down.ChaosIntensity >= 50 || down.InformationScarcity >= 50 {
		t.Errorf("a struggling table should be eased: %+v", down)
	}
	if same := adaptKnobs(base, targetPerformance); same != base {
		t.Errorf("on target nothing changes: %+v", same)
	}
	hot := module.DifficultyKnobs{ChaosIntensity: 99}
	if got := adaptKnobs(hot, 1); got.ChaosIntensity != 100 {
		t.Errorf("knobs clamp at 100, got %d", got.ChaosIntensity)
	}
}

func TestLastChapterPerformance(t *testing.T) {
	if _, ok := lastChapterPerformance(api.Standings{}); ok {
		t.Fatal("no chapter scored yet")
	}
	scores := []struct {
		ChapterId api.Slug `json:"chapterId"`
		Score     float32  `json:"score"`
	}{{"day-1", 40}, {"day-2", 80}}
	st := api.Standings{}
	st.Entries = append(st.Entries, struct {
		ChapterScores *[]struct {
			ChapterId api.Slug `json:"chapterId"`
			Score     float32  `json:"score"`
		} `json:"chapterScores,omitempty"`
		DisplayName string    `json:"displayName"`
		FlockId     *api.ULID `json:"flockId,omitempty"`
		PlayerId    *api.ULID `json:"playerId,omitempty"`
		Rank        int       `json:"rank"`
		Total       float32   `json:"total"`
	}{ChapterScores: &scores})
	if perf, ok := lastChapterPerformance(st); !ok || perf != 0.8 {
		t.Fatalf("perf=%v ok=%v, want the latest day's 0.8", perf, ok)
	}
}

func TestChooseSaboteurRotation(t *testing.T) {
	seats := []seat{{PlayerID: "a"}, {PlayerID: "b"}, {PlayerID: "c"}}
	old := pickIndex
	defer func() { pickIndex = old }()
	pickIndex = func(int) int { return 0 }
	if got := chooseSaboteur(seats, []string{"a"}, true); got != "b" {
		t.Errorf("rotation skips recent saboteurs, got %s", got)
	}
	if got := chooseSaboteur(seats, []string{"a"}, false); got != "a" {
		t.Errorf("without rotation anyone may be picked again, got %s", got)
	}
	if got := chooseSaboteur(seats, []string{"a", "b", "c"}, true); got != "a" {
		t.Errorf("when everyone has had a turn the pool resets, got %s", got)
	}
}

// saboteurTable seats four geese in one saboteur-frame run through populate.
type saboteurTable struct {
	s       *Service
	st      *store.Store
	ctx     context.Context
	run     storegen.Run
	players []storegen.Player
	sab     string
}

func newSaboteurTable(t *testing.T) *saboteurTable {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	sc := scoring.New(st, bus)
	s := &Service{st: st, bus: bus, content: content.New(st), scoring: sc,
		story: story.New(st, bus), trail: trail.New(st, bus, sc, nil)}
	flock := testutil.SeedFlock(t, st, "table", "ns-t")
	tb := &saboteurTable{s: s, st: st, ctx: context.Background()}
	for _, n := range []string{"ann", "bo", "cy", "di"} {
		tb.players = append(tb.players, testutil.SeedPlayer(t, st, n, "sre", flock.ID))
	}
	tb.run = testutil.SeedRun(t, st, flock.ID, "saboteur", "adventure")
	old := pickIndex
	pickIndex = func(int) int { return 1 }
	t.Cleanup(func() { pickIndex = old })
	m := module.Module{Slug: "m", Objectives: []module.Objective{{ID: "fix-it", Title: "Fix it", Verb: "fix", Verification: "monitoring", Weight: 1}}}
	if err := s.populate(tb.ctx, tb.run.ID, m, "saboteur", flock.ID, "", false); err != nil {
		t.Fatal(err)
	}
	tb.sab = kvValue(s, tb.ctx, trail.SaboteurKey(tb.run.ID))
	return tb
}

func TestPopulateAssignsSecretObjectivesToTheSaboteur(t *testing.T) {
	tb := newSaboteurTable(t)
	if tb.sab == "" {
		t.Fatal("a saboteur must be chosen")
	}
	secrets, _ := tb.st.Q.ListSecretObjectivesByPlayer(tb.ctx, storegen.ListSecretObjectivesByPlayerParams{RunID: tb.run.ID, AssigneePlayerID: &tb.sab})
	if len(secrets) != 2 {
		t.Fatalf("saboteur should hold the default secret objectives, got %d", len(secrets))
	}
	for _, o := range secrets {
		if o.Verification != "declaration" {
			t.Errorf("secret objectives must not block the table's completion: %+v", o)
		}
	}
	// A bystander sees none of it; the host sees the secrets.
	run, err := tb.s.Get(tb.ctx, tb.run.ID, httpxPlayer(tb.players[0].ID))
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range run.Objectives {
		if o.Secret {
			t.Errorf("secret objective leaked to a player: %+v", o)
		}
	}
}

func TestSaboteurActsDriveSecretProgressAndEndgame(t *testing.T) {
	tb := newSaboteurTable(t)
	// The saboteur wrecks three things; public evidence, nothing masked.
	for i := 0; i < 3; i++ {
		if _, _, err := tb.s.trail.Record(tb.ctx, trail.Action{PlayerID: tb.sab, Verb: "deleted", Namespace: "ns-t", Kind: "pods", Name: "p", Destructive: true}); err != nil {
			t.Fatal(err)
		}
	}
	secrets, _ := tb.st.Q.ListSecretObjectivesByPlayer(tb.ctx, storegen.ListSecretObjectivesByPlayerParams{RunID: tb.run.ID, AssigneePlayerID: &tb.sab})
	var chaosObj storegen.Objective
	for _, o := range secrets {
		if o.Progress >= 100 {
			chaosObj = o
		}
	}
	if chaosObj.ID == "" {
		t.Fatalf("three damaging acts should complete the chaos objective: %+v", secrets)
	}
	// Nobody votes: the saboteur finishes the race uncaught and wins.
	out, saboteur, err := tb.s.ResolveEndgame(tb.ctx, tb.run.ID)
	if err != nil || saboteur != tb.sab {
		t.Fatalf("resolve: %v %q", err, saboteur)
	}
	if out.Winner != "saboteur" || !out.RaceWon {
		t.Fatalf("outcome = %+v", out)
	}
	if got := testutil.Raw(t, tb.st, tb.run.ID, tb.sab, string(api.ScoringDimensionSpeed)); got != raceSpeedPerObj {
		t.Errorf("race speed = %v", got)
	}
	if got := testutil.Raw(t, tb.st, tb.run.ID, tb.sab, string(api.ScoringDimensionStyle)); got < saboteurWinStyle {
		t.Errorf("saboteur style = %v", got)
	}
	// Idempotent: a second resolve neither re-scores nor changes the outcome.
	before := testutil.Raw(t, tb.st, tb.run.ID, tb.sab, string(api.ScoringDimensionStyle))
	again, _, _ := tb.s.ResolveEndgame(tb.ctx, tb.run.ID)
	if again.Winner != out.Winner || testutil.Raw(t, tb.st, tb.run.ID, tb.sab, string(api.ScoringDimensionStyle)) != before {
		t.Error("endgame must resolve exactly once")
	}
}

func TestEndgameFlockWinsWhenSaboteurNamed(t *testing.T) {
	tb := newSaboteurTable(t)
	for _, p := range tb.players {
		if p.ID == tb.sab {
			continue
		}
		if _, err := tb.st.Q.CastVote(tb.ctx, storegen.CastVoteParams{RunID: tb.run.ID, VoterID: p.ID, AccusedID: tb.sab, At: "2026-01-01T00:00:00Z"}); err != nil {
			t.Fatal(err)
		}
	}
	out, _, err := tb.s.ResolveEndgame(tb.ctx, tb.run.ID)
	if err != nil || out.Winner != "flock" || !out.Caught {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	for _, p := range tb.players {
		if p.ID == tb.sab {
			continue
		}
		if got := testutil.Raw(t, tb.st, tb.run.ID, p.ID, string(api.ScoringDimensionTeamwork)); got != flockWinTeamwork {
			t.Errorf("%s teamwork = %v", p.DisplayName, got)
		}
		if got := testutil.Raw(t, tb.st, tb.run.ID, p.ID, string(api.ScoringDimensionLearning)); got != rightAccusation {
			t.Errorf("%s learning = %v", p.DisplayName, got)
		}
	}
	// The "stay unaccused" objective fails, the secrets are revealed as missed.
	secrets, _ := tb.st.Q.ListSecretObjectivesByPlayer(tb.ctx, storegen.ListSecretObjectivesByPlayerParams{RunID: tb.run.ID, AssigneePlayerID: &tb.sab})
	for _, o := range secrets {
		if o.State != string(api.ObjectiveStateMissed) {
			t.Errorf("objective %s should be revealed as missed, got %s", o.Title, o.State)
		}
	}
	if err := tb.s.RevealSaboteur(tb.ctx, tb.run.ID); err != nil {
		t.Fatalf("host reveal after resolution: %v", err)
	}
}

func TestRevealSaboteurRequiresOne(t *testing.T) {
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	s := &Service{st: st, bus: bus, content: content.New(st), scoring: scoring.New(st, bus), story: story.New(st, bus)}
	flock := testutil.SeedFlock(t, st, "f")
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
	if err := s.RevealSaboteur(context.Background(), run.ID); err == nil {
		t.Fatal("a run without a hidden saboteur has nothing to reveal")
	}
}

func httpxPlayer(id string) httpx.Principal {
	return httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: id}
}
