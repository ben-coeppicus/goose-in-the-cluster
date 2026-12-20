package scoring

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// collectLearning gathers the FR-51 evidence: badges from this run's verified
// play, pre/post/debrief comprehension checks, and retention — concepts the
// player already earned a badge for in an earlier run and demonstrated again.
func (s *Service) collectLearning(ctx context.Context, pe *PlayerEvidence, rc runContext, playerID string) {
	pe.Pre = s.quizFact(ctx, rc.run.ID, playerID, api.QuizPhasePre)
	pe.Post = s.quizFact(ctx, rc.run.ID, playerID, api.QuizPhasePost)
	pe.Debrief = s.quizFact(ctx, rc.run.ID, playerID, api.QuizPhaseDebrief)

	demonstrated := map[string]bool{}
	for _, o := range rc.objects {
		if o.State != string(api.ObjectiveStateVerified) {
			continue
		}
		for _, c := range jsonx.Strings(o.Concepts) {
			demonstrated[c] = true
		}
	}
	awards, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return
	}
	for _, a := range awards {
		if a.RunID != nil && *a.RunID == rc.run.ID {
			pe.RunBadges++
			continue
		}
		concept := rc.badgeByID[a.BadgeID]
		if concept == "" {
			concept = a.BadgeID // verified-play awards use the concept as the id
		}
		if demonstrated[concept] {
			pe.Retained++
		}
	}
}

func (s *Service) quizFact(ctx context.Context, runID, playerID string, phase api.QuizPhase) QuizFact {
	row, err := s.st.Q.GetQuizAnswers(ctx, storegen.GetQuizAnswersParams{RunID: runID, PlayerID: playerID, Phase: string(phase)})
	if err != nil {
		return QuizFact{}
	}
	return QuizFact{Taken: true, Score: row.Score}
}
