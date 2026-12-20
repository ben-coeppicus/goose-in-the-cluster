package gathering

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// table seats two co-op flocks, each with one player in a live run, and wires
// the real scoring service so teamwork deltas are observable.
type table struct {
	s              *Service
	st             *store.Store
	ctx            context.Context
	flockA, flockB storegen.Flock
	pA, pB         storegen.Player
	runA, runB     storegen.Run
}

func newTable(t *testing.T) *table {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	tb := &table{st: st, ctx: context.Background(), s: New(st, bus, WithScorer(scoring.New(st, bus)))}
	tb.flockA = testutil.SeedFlock(t, st, "A", "ns-a")
	tb.flockB = testutil.SeedFlock(t, st, "B", "ns-b")
	tb.pA = testutil.SeedPlayer(t, st, "alice", "sre", tb.flockA.ID)
	tb.pB = testutil.SeedPlayer(t, st, "bob", "dev", tb.flockB.ID)
	tb.runA = testutil.SeedRun(t, st, tb.flockA.ID, "coop", "adventure", tb.pA)
	tb.runB = testutil.SeedRun(t, st, tb.flockB.ID, "coop", "adventure", tb.pB)
	return tb
}

func (tb *table) teamwork(t *testing.T, run storegen.Run, p storegen.Player) float64 {
	return testutil.Raw(t, tb.st, run.ID, p.ID, string(api.ScoringDimensionTeamwork))
}

func TestAnsweringHonkScoresTeamwork(t *testing.T) {
	tb := newTable(t)
	h, err := tb.s.CallHonk(tb.ctx, tb.flockA.ID, api.HonkRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if h.ExpiresAt == nil {
		t.Fatal("honk should carry an expiry")
	}
	if _, err := tb.s.AnswerHonk(tb.ctx, h.Id, api.HonkAnswerRequest{FlockId: tb.flockB.ID}); err != nil {
		t.Fatal(err)
	}
	if got := tb.teamwork(t, tb.runB, tb.pB); got != HonkAnswerPoints {
		t.Fatalf("answerer teamwork = %v, want %v", got, HonkAnswerPoints)
	}
	if got := tb.teamwork(t, tb.runA, tb.pA); got != 0 {
		t.Fatalf("caller should earn nothing, got %v", got)
	}
}

func TestHonkExpires(t *testing.T) {
	tb := newTable(t)
	h, _ := tb.s.CallHonk(tb.ctx, tb.flockA.ID, api.HonkRequest{})
	past := time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)
	if _, err := tb.st.DB.ExecContext(tb.ctx, "UPDATE honks SET expires_at = ? WHERE id = ?", past, h.Id); err != nil {
		t.Fatal(err)
	}
	_, err := tb.s.AnswerHonk(tb.ctx, h.Id, api.HonkAnswerRequest{FlockId: tb.flockB.ID})
	wantCode(t, err, "conflict")
	expired := api.HonkStatusExpired
	list, _ := tb.s.ListHonks(tb.ctx, &expired)
	if len(list) != 1 {
		t.Fatalf("expected the lapsed honk listed as expired, got %d", len(list))
	}
}

func TestDebriefSettlementPenalizesIgnoredHonks(t *testing.T) {
	tb := newTable(t)
	// A calls for aid; B never answers.
	if _, err := tb.s.CallHonk(tb.ctx, tb.flockA.ID, api.HonkRequest{}); err != nil {
		t.Fatal(err)
	}
	_ = tb.s.scorer.RecordDelta(tb.ctx, tb.runB.ID, tb.pB.ID, api.ScoringDimensionTeamwork, 50)
	res, err := tb.s.SettleDebrief(tb.ctx, tb.runB.ID)
	if err != nil || !res.IgnoredPenalty {
		t.Fatalf("settle: %+v err=%v", res, err)
	}
	if got := tb.teamwork(t, tb.runB, tb.pB); got != 50-IgnoredHonkPenalty {
		t.Fatalf("teamwork = %v, want %v", got, 50-IgnoredHonkPenalty)
	}
	// Idempotent.
	_, _ = tb.s.SettleDebrief(tb.ctx, tb.runB.ID)
	if got := tb.teamwork(t, tb.runB, tb.pB); got != 50-IgnoredHonkPenalty {
		t.Fatalf("second settle must not double-charge, got %v", got)
	}
	// The caller's flock is not penalized for its own honk.
	res, _ = tb.s.SettleDebrief(tb.ctx, tb.runA.ID)
	if res.IgnoredPenalty {
		t.Fatal("caller should not be penalized")
	}
}

func TestDebriefSettlementSparesFlockThatAnswered(t *testing.T) {
	tb := newTable(t)
	h, _ := tb.s.CallHonk(tb.ctx, tb.flockA.ID, api.HonkRequest{})
	_, _ = tb.s.AnswerHonk(tb.ctx, h.Id, api.HonkAnswerRequest{FlockId: tb.flockB.ID})
	res, _ := tb.s.SettleDebrief(tb.ctx, tb.runB.ID)
	if res.IgnoredPenalty || res.HonksAnswered != 1 {
		t.Fatalf("answering flock must be spared: %+v", res)
	}
}

func TestMutualAidScoring(t *testing.T) {
	tests := []struct {
		name  string
		kind  AidKind
		cross bool
		want  float64
	}{
		{"cross-flock fix", AidFix, true, CrossFlockFixPoints},
		{"shared finding", AidFinding, true, SharedFindingPoints},
		{"cross-flock mentoring counts double", AidMentoring, true, MentoringPoints * 2},
		{"same-flock aid is not mutual aid", AidFix, false, 0},
		{"unknown kind", AidKind("x"), true, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := AidPoints(tc.kind, tc.cross); got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
	tb := newTable(t)
	pts, err := tb.s.RecordAid(tb.ctx, AidMentoring, tb.pA.ID, tb.flockB.ID)
	if err != nil || pts != MentoringPoints*2 {
		t.Fatalf("RecordAid = %v, %v", pts, err)
	}
	if got := tb.teamwork(t, tb.runA, tb.pA); got != MentoringPoints*2 {
		t.Fatalf("teamwork = %v", got)
	}
	if pts, _ := tb.s.RecordAid(tb.ctx, AidFix, tb.pA.ID, tb.flockA.ID); pts != 0 {
		t.Fatalf("same-flock aid should score 0, got %v", pts)
	}
}

func TestSharedFatePaysOnlyWhenWholeClusterVerifies(t *testing.T) {
	tb := newTable(t)
	for _, run := range []storegen.Run{tb.runA, tb.runB} {
		if _, err := tb.st.Q.CreateObjective(tb.ctx, storegen.CreateObjectiveParams{
			ID: "fate-" + run.ID, RunID: run.ID, Title: "Whole cluster healthy", Verb: "fix",
			Verification: "monitoring", State: "pending", Weight: 1, Scope: "session",
			AssignedRoleIds: "[]", Concepts: "[]", CheckSpec: "{}",
		}); err != nil {
			t.Fatal(err)
		}
	}
	verify := func(run storegen.Run) {
		if err := tb.st.Q.UpdateObjectiveState(tb.ctx, storegen.UpdateObjectiveStateParams{
			State: "verified", Progress: 100, Evidence: "[]", ID: "fate-" + run.ID,
		}); err != nil {
			t.Fatal(err)
		}
	}
	verify(tb.runA)
	if paid, _ := tb.s.SettleSharedFate(tb.ctx); len(paid) != 0 {
		t.Fatal("a lone flock finishing must not collect the shared-fate payout")
	}
	verify(tb.runB)
	paid, err := tb.s.SettleSharedFate(tb.ctx)
	if err != nil || len(paid) != 1 {
		t.Fatalf("paid=%v err=%v", paid, err)
	}
	for _, c := range []struct {
		run storegen.Run
		p   storegen.Player
	}{{tb.runA, tb.pA}, {tb.runB, tb.pB}} {
		if got := tb.teamwork(t, c.run, c.p); got != SharedFatePoints {
			t.Fatalf("shared-fate payout = %v, want %v", got, SharedFatePoints)
		}
	}
	if again, _ := tb.s.SettleSharedFate(tb.ctx); len(again) != 0 {
		t.Fatal("shared fate must pay once")
	}
}

func TestAdjudicationAccidentVersusGrief(t *testing.T) {
	tb := newTable(t)
	accident, _ := tb.s.RaiseFlag(tb.ctx, api.FlagKindMeddling, tb.flockA.ID, tb.pA.ID, 1, "scaled a deployment")
	got, err := tb.s.AdjudicateFlag(tb.ctx, accident.Id, api.FlagRulingRequest{Ruling: api.FlagRulingRequestRulingAccident})
	if err != nil || got.Ruling == nil || *got.Ruling != api.FlagRulingAccident {
		t.Fatalf("accident ruling: %+v %v", got, err)
	}
	if pens, _ := tb.s.ListPenalties(tb.ctx, tb.flockA.ID); len(pens) != 0 {
		t.Fatal("accidents are not crimes: no penalty")
	}
	_, err = tb.s.AdjudicateFlag(tb.ctx, accident.Id, api.FlagRulingRequest{Ruling: api.FlagRulingRequestRulingGrief})
	wantCode(t, err, "conflict")

	grief, _ := tb.s.RaiseFlag(tb.ctx, api.FlagKindInterference, tb.flockA.ID, tb.pA.ID, 2, "deleted B's service")
	if _, err := tb.s.AdjudicateFlag(tb.ctx, grief.Id, api.FlagRulingRequest{Ruling: api.FlagRulingRequestRulingGrief}); err != nil {
		t.Fatal(err)
	}
	if pens, _ := tb.s.ListPenalties(tb.ctx, tb.flockA.ID); len(pens) != 1 || pens[0].Points != float32(GriefPenaltyPoints) {
		t.Fatalf("grief should draw one penalty: %+v", pens)
	}
	if sess, _ := tb.st.Q.GetSession(tb.ctx); sess.RulesMode != "coop" {
		t.Fatal("one grief ruling must not change the rules")
	}
	_, err = tb.s.AdjudicateFlag(tb.ctx, "missing", api.FlagRulingRequest{Ruling: api.FlagRulingRequestRulingGrief})
	wantCode(t, err, "flag-not-found")
}

func TestRepeatedGriefShiftsSessionToRaceRules(t *testing.T) {
	tb := newTable(t)
	for i := 0; i < GriefEscalationThreshold; i++ {
		f, _ := tb.s.RaiseFlag(tb.ctx, api.FlagKindInterference, tb.flockA.ID, tb.pA.ID, int64(i+1), "grief")
		if _, err := tb.s.AdjudicateFlag(tb.ctx, f.Id, api.FlagRulingRequest{Ruling: api.FlagRulingRequestRulingGrief}); err != nil {
			t.Fatal(err)
		}
	}
	if sess, _ := tb.st.Q.GetSession(tb.ctx); sess.RulesMode != "race" {
		t.Fatalf("rules mode = %s, want race", sess.RulesMode)
	}
}

func TestPenaltyDeductsTeamwork(t *testing.T) {
	tb := newTable(t)
	_ = tb.s.scorer.RecordDelta(tb.ctx, tb.runA.ID, tb.pA.ID, api.ScoringDimensionTeamwork, 40)
	if _, err := tb.s.PenalizeFlock(tb.ctx, tb.flockA.ID, api.PenaltyRequest{Reason: "meddling", Points: 15}); err != nil {
		t.Fatal(err)
	}
	if got := tb.teamwork(t, tb.runA, tb.pA); got != 25 {
		t.Fatalf("teamwork after penalty = %v, want 25", got)
	}
}
