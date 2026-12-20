package learning

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestFeedbackValidation(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	in := seedPlayer(t, st, ctx, "In", f.ID)
	out := seedPlayer(t, st, ctx, "Out", f.ID)
	if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: in.ID, Role: "sre"}); err != nil {
		t.Fatal(err)
	}
	rate := func(n int) *int { return &n }
	tests := []struct {
		name    string
		req     api.FeedbackRequest
		wantErr bool
	}{
		{"ok", api.FeedbackRequest{Text: "nice", Rating: rate(3), PlayerId: &in.ID}, false},
		{"blank text", api.FeedbackRequest{Text: "   "}, true},
		{"rating too low", api.FeedbackRequest{Text: "x", Rating: rate(0)}, true},
		{"rating too high", api.FeedbackRequest{Text: "x", Rating: rate(6)}, true},
		{"player not in run", api.FeedbackRequest{Text: "x", PlayerId: &out.ID}, true},
		{"flock-wide no rating", api.FeedbackRequest{Text: "good team"}, false},
	}
	for _, tc := range tests {
		_, err := svc.GiveFeedback(ctx, run.ID, "instructor", tc.req)
		if (err != nil) != tc.wantErr {
			t.Errorf("%s: err=%v wantErr=%v", tc.name, err, tc.wantErr)
		}
	}
}

func TestQuizDuplicateAnswersCountOnce(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	p := seedPlayer(t, st, ctx, "Ada", f.ID)
	type ans = struct {
		OptionId   string `json:"optionId"`
		QuestionId string `json:"questionId"`
	}
	res, err := svc.SubmitQuiz(ctx, run.ID, p.ID, api.QuizAnswersRequest{
		Phase: api.QuizPhasePost, Answers: []ans{{"a", "q1"}, {"a", "q1"}, {"a", "q1"}},
	})
	if err != nil || res.Correct != 1 || res.Score != 50 {
		t.Fatalf("duplicates inflated the score: %v %+v", err, res)
	}
}

func TestAwardVerifiedPlayBadges(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	a := seedPlayer(t, st, ctx, "A", f.ID)
	b := seedPlayer(t, st, ctx, "B", f.ID)
	for _, p := range []storegen.Player{a, b} {
		if err := st.Q.AddRunPlayer(ctx, storegen.AddRunPlayerParams{RunID: run.ID, PlayerID: p.ID, Role: "sre"}); err != nil {
			t.Fatal(err)
		}
	}
	mk := func(concept string, state string, assignee *string, secret int64) storegen.Objective {
		o, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
			ID: ids.New(), RunID: run.ID, Title: concept, Verb: "fix", Verification: "monitoring",
			State: state, Weight: 1, Scope: "flock", AssigneePlayerID: assignee, AssignedRoleIds: "[]",
			Concepts: `["` + concept + `"]`, Secret: secret, CheckSpec: "{}",
		})
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	shared := mk("observability", "verified", nil, 0)
	mk("networking", "active", nil, 0)                 // not verified: no badge
	mk("security", "verified", &b.ID, 0)               // B's personal objective, no catalog badge
	personal := mk("networking", "verified", &b.ID, 0) // B's personal objective: only B earns
	mk("observability", "verified", nil, 1)            // secret: never counts

	n, err := svc.AwardVerifiedPlayBadges(ctx, run.ID)
	if err != nil || n != 3 {
		t.Fatalf("awards attempted: %d %v", n, err)
	}
	ab, _ := st.Q.ListBadgeAwards(ctx, a.ID)
	bb, _ := st.Q.ListBadgeAwards(ctx, b.ID)
	if len(ab) != 1 || ab[0].BadgeID != "badge-obs" || ab[0].Evidence != `["objective:`+shared.ID+`"]` {
		t.Fatalf("A badges: %+v", ab)
	}
	if len(bb) != 2 {
		t.Fatalf("B should hold obs + its personal networking badge: %+v", bb)
	}
	_ = personal
	if _, err := svc.AwardVerifiedPlayBadges(ctx, run.ID); err != nil { // idempotent
		t.Fatal(err)
	}
	if ab, _ = st.Q.ListBadgeAwards(ctx, a.ID); len(ab) != 1 {
		t.Fatalf("not idempotent: %+v", ab)
	}
	if _, err := svc.AwardVerifiedPlayBadges(ctx, "nope"); err == nil {
		t.Fatal("expected not-found run")
	}
}
