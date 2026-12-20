package scoring

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// runContext is the run-wide data shared while collecting every player's
// evidence, fetched once per recompute.
type runContext struct {
	run       storegen.Run
	hints     []storegen.Hint
	feedback  []storegen.Feedback
	messages  []storegen.Message
	flags     []storegen.Flag
	honks     []storegen.Honk
	mentors   []storegen.Mentorship
	objects   []storegen.Objective
	badgeByID map[string]string // badge id -> concept
}

func (s *Service) loadContext(ctx context.Context, run storegen.Run) runContext {
	rc := runContext{run: run, badgeByID: map[string]string{}}
	rc.hints, _ = s.st.Q.ListHints(ctx, run.ID)
	rc.feedback, _ = s.st.Q.ListFeedback(ctx, run.ID)
	rc.messages, _ = s.st.Q.ListMessages(ctx, run.ID)
	rc.flags, _ = s.st.Q.ListFlags(ctx)
	rc.honks, _ = s.st.Q.ListHonks(ctx)
	rc.mentors, _ = s.st.Q.ListMentorships(ctx)
	rc.objects, _ = s.st.Q.ListObjectivesByRun(ctx, run.ID)
	if badges, err := s.content.Badges(ctx); err == nil {
		for _, b := range badges {
			rc.badgeByID[b.Id] = b.Concept
		}
	}
	return rc
}

// playerEvidence collects one player's evidence for the run (FR-30, FR-51).
func (s *Service) playerEvidence(ctx context.Context, rc runContext, rp storegen.RunPlayer) PlayerEvidence {
	pe := PlayerEvidence{}
	player, err := s.st.Q.GetPlayer(ctx, rp.PlayerID)
	if err != nil {
		return pe
	}
	flockID := ptr.Deref(player.FlockID)
	collectConduct(&pe, rc, rp.PlayerID, flockID)
	collectTeamwork(&pe, rc, rp.PlayerID, flockID)
	s.collectLearning(ctx, &pe, rc, rp.PlayerID)
	return pe
}

func collectConduct(pe *PlayerEvidence, rc runContext, playerID, flockID string) {
	for _, h := range rc.hints {
		if h.PlayerID == playerID {
			pe.HintLevels = append(pe.HintLevels, int(h.Level))
		}
	}
	for _, f := range rc.feedback {
		mine := f.PlayerID != nil && *f.PlayerID == playerID
		flock := f.PlayerID == nil && f.FlockID != nil && flockID != "" && *f.FlockID == flockID
		if (mine || flock) && f.Rating != nil {
			pe.Ratings = append(pe.Ratings, int(*f.Rating))
		}
	}
	for _, fl := range rc.flags {
		if timex.Parse(fl.At).Before(timex.Parse(rc.run.StartedAt)) {
			continue
		}
		if fl.PlayerID != nil && *fl.PlayerID == playerID {
			pe.Flags++
		}
	}
}

func collectTeamwork(pe *PlayerEvidence, rc runContext, playerID, flockID string) {
	runStart := timex.Parse(rc.run.StartedAt)
	for _, m := range rc.messages {
		if m.PlayerID == playerID && m.Deleted == 0 {
			pe.Messages++
		}
	}
	for _, m := range rc.mentors {
		if timex.Parse(m.At).Before(runStart) {
			continue
		}
		cross := m.CrossFlock != 0
		switch playerID {
		case m.MentorID:
			pe.Mentoring.Mentor++
			pe.Mentoring.Handoffs += int(m.Handoffs)
			if cross {
				pe.Mentoring.CrossMentor++
				pe.Mentoring.CrossHand += int(m.Handoffs)
			}
		case m.LearnerID:
			pe.Mentoring.Learner++
			if cross {
				pe.Mentoring.CrossLearner++
			}
		}
	}
	othersOpen := false
	for _, h := range rc.honks {
		if timex.Parse(h.At).Before(runStart) {
			continue
		}
		if flockID != "" && h.AnsweredByFlockID != nil && *h.AnsweredByFlockID == flockID {
			pe.HonksAnswers++
		}
		if flockID != "" && h.FlockID != flockID && h.Status != string(api.HonkStatusAnswered) {
			othersOpen = true
		}
	}
	pe.IgnoredHonks = othersOpen && pe.HonksAnswers == 0
}
