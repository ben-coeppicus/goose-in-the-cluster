package learning

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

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
