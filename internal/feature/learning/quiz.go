package learning

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Quiz returns the module's comprehension check for a phase (FR-51), without
// the correct answers — those are only used for scoring.
func (s *Service) Quiz(ctx context.Context, runID string, phase api.QuizPhase) (api.Quiz, error) {
	q, err := s.moduleQuiz(ctx, runID, phase)
	if err != nil {
		return api.Quiz{}, err
	}
	items := make([]api.QuizItem, 0, len(q.Questions))
	for _, qu := range q.Questions {
		item := api.QuizItem{
			Id: qu.ID, Question: qu.Question,
			Options: []struct {
				Id    string `json:"id"`
				Label string `json:"label"`
			}{},
		}
		for _, o := range qu.Options {
			item.Options = append(item.Options, struct {
				Id    string `json:"id"`
				Label string `json:"label"`
			}{Id: o.ID, Label: o.Label})
		}
		items = append(items, item)
	}
	return api.Quiz{RunId: runID, Phase: phase, Questions: items}, nil
}

// SubmitQuiz scores answers against the module quiz, records them as learning
// evidence and advances badge progress for the concepts demonstrated (FR-51).
func (s *Service) SubmitQuiz(ctx context.Context, runID, playerID string, req api.QuizAnswersRequest) (api.QuizResult, error) {
	if _, err := s.st.Q.GetPlayer(ctx, playerID); err != nil {
		return api.QuizResult{}, apperr.NotFound("player-not-found", "no such player")
	}
	q, err := s.moduleQuiz(ctx, runID, req.Phase)
	if err != nil {
		return api.QuizResult{}, err
	}
	correctOption := map[string]string{}
	concept := map[string]string{}
	for _, qu := range q.Questions {
		correctOption[qu.ID] = qu.CorrectOptionID
		concept[qu.ID] = qu.Concept
	}
	correct := 0
	concepts := []string{}
	seen := map[string]bool{}
	answered := map[string]bool{}
	for _, a := range req.Answers {
		if answered[a.QuestionId] { // a question counts once — no inflating by repeats
			continue
		}
		answered[a.QuestionId] = true
		if want, ok := correctOption[a.QuestionId]; ok && a.OptionId == want {
			correct++
			if c := concept[a.QuestionId]; c != "" && !seen[c] {
				seen[c] = true
				concepts = append(concepts, c)
			}
		}
	}
	total := len(q.Questions)
	score := float32(0)
	if total > 0 {
		score = float32(correct) / float32(total) * 100
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := s.st.Q.UpsertQuizAnswers(ctx, storegen.UpsertQuizAnswersParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, Phase: string(req.Phase),
		Answers: jsonx.ToString(req.Answers), Score: float64(score),
		Correct: int64(correct), Total: int64(total), At: now,
	}); err != nil {
		return api.QuizResult{}, apperr.Wrap(err)
	}
	s.awardConceptBadges(ctx, runID, playerID, concepts)
	_, _ = s.AwardVerifiedPlayBadges(ctx, runID) // retake-safe: ensures verified-play badges exist
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "quiz.completed", RunID: runID, Actor: playerID,
		Payload: map[string]any{"phase": req.Phase, "score": score, "correct": correct, "total": total},
	})
	res := api.QuizResult{Phase: req.Phase, Score: score, Correct: correct, Total: total}
	if len(concepts) > 0 {
		res.BadgeProgress = &concepts
	}
	return res, nil
}

// moduleQuiz resolves the run's module quiz for a phase.
func (s *Service) moduleQuiz(ctx context.Context, runID string, phase api.QuizPhase) (module.Quiz, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return module.Quiz{}, apperr.NotFound("run-not-found", "no such run")
	}
	m, err := s.content.InternalModule(ctx, run.ModuleSlug)
	if err != nil {
		return module.Quiz{}, err
	}
	for _, q := range m.Quizzes {
		if q.Phase == string(phase) {
			return q, nil
		}
	}
	return module.Quiz{}, apperr.NotFound("quiz-not-found", "no quiz for this phase")
}
