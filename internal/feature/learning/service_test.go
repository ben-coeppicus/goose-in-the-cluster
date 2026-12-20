package learning

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	bus := testutil.NewBus(st)
	cs := content.New(st)
	ctx := context.Background()
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	b := &pkgcontent.Bundle{
		Modules: []module.Module{{
			Slug: "m", Title: "M", LengthBand: "short",
			Frames: []string{"coop"}, Difficulty: "gentle", Hardening: "relaxed",
			ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
			Beats:      []module.Beat{{ID: "b", Title: "B", Kind: "scripted", Trigger: module.Trigger{On: "phase", Phase: "brief"}}},
			Objectives: []module.Objective{{ID: "o", Title: "O", Verb: "fix", Verification: "monitoring", Weight: 1}},
			Quizzes: []module.Quiz{{
				Phase: "post",
				Questions: []module.Question{
					{ID: "q1", Question: "What watches the cluster?", CorrectOptionID: "a", Concept: "observability",
						Options: []module.Option{{ID: "a", Label: "Monitoring"}, {ID: "b", Label: "Luck"}}},
					{ID: "q2", Question: "What connects pods?", CorrectOptionID: "b", Concept: "networking",
						Options: []module.Option{{ID: "a", Label: "String"}, {ID: "b", Label: "Networking"}}},
				},
			}},
		}},
		Badges: []pkgcontent.Badge{
			{ID: "badge-obs", Title: "Observer", Concept: "observability", Domain: "workloads"},
			{ID: "badge-net", Title: "Networker", Concept: "networking", Domain: "networking"},
		},
	}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, b); err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	return New(st, bus, cs), st, ctx
}

func seedFlock(t *testing.T, st *store.Store, ctx context.Context, name string) storegen.Flock {
	t.Helper()
	f, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: ids.New(), Name: name, HomeNamespaces: "[]", CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("flock: %v", err)
	}
	return f
}

func seedPlayer(t *testing.T, st *store.Store, ctx context.Context, name, flockID string) storegen.Player {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	var fp *string
	if flockID != "" {
		fp = &flockID
	}
	p, err := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: "sre", FlockID: fp, Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatalf("player: %v", err)
	}
	return p
}

func seedRun(t *testing.T, st *store.Store, ctx context.Context, flockID string) storegen.Run {
	t.Helper()
	r, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: "m", ModuleTitle: "M",
		Frame: "coop", Phase: "adventure", StartedAt: time.Now().UTC().Format(time.RFC3339),
		Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return r
}

func TestAbilityKindsAndExhaustion(t *testing.T) {
	svc, st, ctx := newSvc(t)
	p := seedPlayer(t, st, ctx, "Ada", "")

	// One ability per kind, unlimited uses.
	for _, k := range []string{"report", "favor", "intervention", "shortcut"} {
		if err := st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
			PlayerID: p.ID, AbilityID: "ab-" + k, Kind: k, Name: "Ability " + k, Description: "desc",
		}); err != nil {
			t.Fatalf("grant: %v", err)
		}
	}
	grants, err := svc.ListAbilities(ctx, p.ID)
	if err != nil || len(grants) != 4 {
		t.Fatalf("list abilities: %v %d", err, len(grants))
	}
	for _, k := range []string{"report", "favor", "intervention", "shortcut"} {
		res, err := svc.ActivateAbility(ctx, p.ID, "ab-"+k)
		if err != nil {
			t.Fatalf("activate %s: %v", k, err)
		}
		if string(res.Kind) != k {
			t.Fatalf("kind: %s", res.Kind)
		}
		switch k {
		case "report":
			if res.Report == nil {
				t.Fatal("report payload missing")
			}
		case "favor":
			if res.Line == nil {
				t.Fatal("favor line missing")
			}
		case "intervention":
			if res.Effect == nil {
				t.Fatal("intervention effect missing")
			}
		case "shortcut":
			if res.Helper == nil {
				t.Fatal("shortcut helper missing")
			}
		}
	}

	// A limited ability exhausts after its last use.
	one := int64(1)
	if err := st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
		PlayerID: p.ID, AbilityID: "ab-limited", Kind: "report", Name: "Limited", UsesLeft: &one,
	}); err != nil {
		t.Fatalf("grant limited: %v", err)
	}
	if _, err := svc.ActivateAbility(ctx, p.ID, "ab-limited"); err != nil {
		t.Fatalf("first use: %v", err)
	}
	_, err = svc.ActivateAbility(ctx, p.ID, "ab-limited")
	if e, ok := err.(*apperr.Error); !ok || e.Code != apperr.CodeAbilityExhausted {
		t.Fatalf("expected ability-exhausted, got %v", err)
	}

	// Unknown grant is not found.
	if _, err := svc.ActivateAbility(ctx, p.ID, "nope"); err == nil {
		t.Fatal("expected not-found")
	}

	// Usage is public evidence.
	evs, err := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "ability.activated", Limit: 20})
	if err != nil || len(evs) == 0 {
		t.Fatalf("ability.activated events: %v %d", err, len(evs))
	}
}

func TestMentorshipFormHandoff(t *testing.T) {
	svc, st, ctx := newSvc(t)
	fa := seedFlock(t, st, ctx, "A")
	fb := seedFlock(t, st, ctx, "B")
	mentor := seedPlayer(t, st, ctx, "Mentor", fa.ID)
	learner := seedPlayer(t, st, ctx, "Learner", fb.ID)

	m, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: learner.ID})
	if err != nil {
		t.Fatalf("form: %v", err)
	}
	if m.State != api.MentorshipStateActive || m.CrossFlock == nil || !*m.CrossFlock {
		t.Fatalf("mentorship: %+v", m)
	}

	// Distinctness and existence are enforced.
	if _, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: mentor.ID}); err == nil {
		t.Fatal("expected distinctness rejection")
	}
	if _, err := svc.FormMentorship(ctx, mentor.ID, api.MentorshipRequest{LearnerId: "nope"}); err == nil {
		t.Fatal("expected not-found learner")
	}

	// Visible to the mentor and to the host (all).
	mine, err := svc.ListMentorships(ctx, mentor.ID)
	if err != nil || len(mine) != 1 {
		t.Fatalf("list mine: %v %d", err, len(mine))
	}
	all, err := svc.ListMentorships(ctx, "")
	if err != nil || len(all) != 1 {
		t.Fatalf("list all: %v %d", err, len(all))
	}

	// A handoff is a verified mentoring act: counter + reputation.
	note := "Take the wheel"
	updated, err := svc.Handoff(ctx, m.Id, api.HandoffRequest{ObjectiveId: "o", Note: &note})
	if err != nil {
		t.Fatalf("handoff: %v", err)
	}
	if updated.Handoffs == nil || *updated.Handoffs != 1 {
		t.Fatalf("handoffs: %+v", updated.Handoffs)
	}
	mp, _ := st.Q.GetPlayer(ctx, mentor.ID)
	if mp.Reputation < 2 || mp.MentorSessions < 1 {
		t.Fatalf("mentor career not rewarded: %+v", mp)
	}
	lp, _ := st.Q.GetPlayer(ctx, learner.ID)
	if lp.LearnerSessions < 1 {
		t.Fatalf("learner career not rewarded: %+v", lp)
	}

	// Ending hides it from the active list and blocks further handoffs.
	if err := svc.EndMentorship(ctx, m.Id); err != nil {
		t.Fatalf("end: %v", err)
	}
	active, err := svc.ListMentorships(ctx, mentor.ID)
	if err != nil || len(active) != 0 {
		t.Fatalf("expected no active mentorships: %v %d", err, len(active))
	}
	if _, err := svc.Handoff(ctx, m.Id, api.HandoffRequest{ObjectiveId: "o"}); err == nil {
		t.Fatal("expected handoff rejection after end")
	}
}

func TestQuizSubmitScoring(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	p := seedPlayer(t, st, ctx, "Ada", f.ID)

	// The live quiz omits correct answers.
	q, err := svc.Quiz(ctx, run.ID, api.QuizPhasePost)
	if err != nil || len(q.Questions) != 2 {
		t.Fatalf("quiz: %v %+v", err, q)
	}
	for _, item := range q.Questions {
		if item.CorrectOptionId != nil {
			t.Fatal("live quiz leaked the correct option")
		}
	}
	if _, err := svc.Quiz(ctx, run.ID, api.QuizPhasePre); err == nil {
		t.Fatal("expected not-found for absent quiz phase")
	}

	// All correct: full score and badge progress on both concepts.
	res, err := svc.SubmitQuiz(ctx, run.ID, p.ID, api.QuizAnswersRequest{
		Phase: api.QuizPhasePost,
		Answers: []struct {
			OptionId   string `json:"optionId"`
			QuestionId string `json:"questionId"`
		}{
			{QuestionId: "q1", OptionId: "a"},
			{QuestionId: "q2", OptionId: "b"},
		},
	})
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if res.Correct != 2 || res.Total != 2 || res.Score != 100 {
		t.Fatalf("result: %+v", res)
	}
	if res.BadgeProgress == nil || len(*res.BadgeProgress) != 2 {
		t.Fatalf("badge progress: %+v", res.BadgeProgress)
	}
	badges, _ := st.Q.ListBadgeAwards(ctx, p.ID)
	if len(badges) != 2 {
		t.Fatalf("expected 2 badges, got %d", len(badges))
	}

	// One wrong: half score, persisted answers.
	res2, err := svc.SubmitQuiz(ctx, run.ID, p.ID, api.QuizAnswersRequest{
		Phase: api.QuizPhasePost,
		Answers: []struct {
			OptionId   string `json:"optionId"`
			QuestionId string `json:"questionId"`
		}{
			{QuestionId: "q1", OptionId: "a"},
			{QuestionId: "q2", OptionId: "a"},
		},
	})
	if err != nil || res2.Correct != 1 || res2.Score != 50 {
		t.Fatalf("partial result: %v %+v", err, res2)
	}
	if _, err := st.Q.GetQuizAnswers(ctx, storegen.GetQuizAnswersParams{RunID: run.ID, PlayerID: p.ID, Phase: "post"}); err != nil {
		t.Fatalf("quiz answers not persisted: %v", err)
	}
}

func TestFeedback(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	rating := 5
	fb, err := svc.GiveFeedback(ctx, run.ID, "instructor-1", api.FeedbackRequest{Text: "Great run!", Rating: &rating})
	if err != nil {
		t.Fatalf("give feedback: %v", err)
	}
	if fb.Text != "Great run!" || fb.Rating == nil || *fb.Rating != 5 {
		t.Fatalf("feedback: %+v", fb)
	}
	if _, err := svc.GiveFeedback(ctx, run.ID, "instructor-1", api.FeedbackRequest{Text: ""}); err == nil {
		t.Fatal("expected empty-text rejection")
	}
	if _, err := svc.GiveFeedback(ctx, "nope", "instructor-1", api.FeedbackRequest{Text: "x"}); err == nil {
		t.Fatal("expected not-found run")
	}
	list, err := svc.ListFeedback(ctx, run.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list feedback: %v %d", err, len(list))
	}
}

func TestSecretProgressAndSabotageReport(t *testing.T) {
	svc, st, ctx := newSvc(t)
	f := seedFlock(t, st, ctx, "F")
	run := seedRun(t, st, ctx, f.ID)
	saboteur := seedPlayer(t, st, ctx, "Sly", f.ID)
	other := seedPlayer(t, st, ctx, "Innocent", f.ID)

	obj, err := st.Q.CreateObjective(ctx, storegen.CreateObjectiveParams{
		ID: ids.New(), RunID: run.ID, Title: "Secret sabotage", Description: "Quietly break it",
		Verb: "investigate", Verification: "declaration", State: "pending", Progress: 0, Weight: 1,
		Scope: "flock", AssigneePlayerID: &saboteur.ID, AssignedRoleIds: "[]", Concepts: "[]",
		Secret: 1, CheckSpec: "{}",
	})
	if err != nil {
		t.Fatalf("objective: %v", err)
	}

	// The saboteur claims progress with evidence.
	so, err := svc.ClaimSecretProgress(ctx, saboteur.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"e1", "e2"}})
	if err != nil {
		t.Fatalf("claim: %v", err)
	}
	if so.Progress != 50 {
		t.Fatalf("progress: %v", so.Progress)
	}
	// A second claim caps at 100.
	so2, err := svc.ClaimSecretProgress(ctx, saboteur.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"e3", "e4"}})
	if err != nil || so2.Progress != 100 {
		t.Fatalf("second claim: %v %+v", err, so2)
	}
	// Nobody else may claim it.
	_, err = svc.ClaimSecretProgress(ctx, other.ID, obj.ID, api.SecretProgressRequest{Evidence: []string{"x"}})
	if e, ok := err.(*apperr.Error); !ok || e.Code != apperr.CodeNotSaboteur {
		t.Fatalf("expected not-saboteur, got %v", err)
	}

	// The report tallies the saboteur's damage.
	rep, err := svc.SabotageReport(ctx, run.ID)
	if err != nil {
		t.Fatalf("report: %v", err)
	}
	if rep.SaboteurId != saboteur.ID || rep.DamageCaused != 100 {
		t.Fatalf("report: %+v", rep)
	}
	if rep.SecretObjectivesCompleted == nil || *rep.SecretObjectivesCompleted != 1 {
		t.Fatalf("completed: %+v", rep.SecretObjectivesCompleted)
	}

	// A run with no secret objectives reports zeros.
	clean := seedRun(t, st, ctx, f.ID)
	zero, err := svc.SabotageReport(ctx, clean.ID)
	if err != nil || zero.SaboteurId != "" || zero.DamageCaused != 0 {
		t.Fatalf("clean report: %v %+v", err, zero)
	}
}
