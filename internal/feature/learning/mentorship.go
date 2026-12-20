package learning

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/dbx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// FormMentorship pairs a mentor with a learner (FR-73). Both must exist and be
// distinct; cross-flock mentoring counts double at gatherings.
func (s *Service) FormMentorship(ctx context.Context, mentorID string, req api.MentorshipRequest) (api.Mentorship, error) {
	if mentorID == "" || req.LearnerId == "" {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "mentor and learner are required")
	}
	if mentorID == req.LearnerId {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "mentor and learner must be distinct")
	}
	mentor, err := s.st.Q.GetPlayer(ctx, mentorID)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("player-not-found", "no such mentor")
	}
	learner, err := s.st.Q.GetPlayer(ctx, req.LearnerId)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("player-not-found", "no such learner")
	}
	cross := ptr.Deref(mentor.FlockID) != ptr.Deref(learner.FlockID)
	row, err := s.st.Q.CreateMentorship(ctx, storegen.CreateMentorshipParams{
		ID: ids.New(), MentorID: mentorID, LearnerID: req.LearnerId,
		ObjectiveID: req.ObjectiveId, CrossFlock: dbx.BoolInt[int64](cross),
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "mentorship.formed", Actor: mentorID,
		Payload: map[string]any{
			"mentorshipId": row.ID, "mentorId": mentorID, "learnerId": req.LearnerId, "crossFlock": cross,
		},
	})
	return projectMentorship(row), nil
}

// ListMentorships returns active mentorships visible to the player, or all of
// them for the host (playerID empty).
func (s *Service) ListMentorships(ctx context.Context, playerID string) ([]api.Mentorship, error) {
	var rows []storegen.Mentorship
	var err error
	if playerID == "" {
		rows, err = s.st.Q.ListMentorships(ctx)
	} else {
		rows, err = s.st.Q.ListMentorshipsByPlayer(ctx, storegen.ListMentorshipsByPlayerParams{MentorID: playerID, LearnerID: playerID})
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Mentorship, 0, len(rows))
	for _, r := range rows {
		if r.State != string(api.MentorshipStateActive) {
			continue
		}
		out = append(out, projectMentorship(r))
	}
	return out, nil
}

// Handoff records a verified mentoring act: a task handed to the learner. It
// awards teamwork/reputation to both geese (best-effort) and returns the update.
func (s *Service) Handoff(ctx context.Context, mentorshipID string, req api.HandoffRequest) (api.Mentorship, error) {
	row, err := s.st.Q.GetMentorship(ctx, mentorshipID)
	if err != nil {
		return api.Mentorship{}, apperr.NotFound("mentorship-not-found", "no such mentorship")
	}
	if row.State == string(api.MentorshipStateEnded) {
		return api.Mentorship{}, apperr.Conflict(apperr.CodeConflict, "this mentorship has ended")
	}
	if req.ObjectiveId == "" {
		return api.Mentorship{}, apperr.BadRequest(apperr.CodeValidation, "objectiveId is required")
	}
	if err := s.st.Q.IncrementHandoffs(ctx, mentorshipID); err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	if _, err := s.st.Q.CreateHandoff(ctx, storegen.CreateHandoffParams{
		ID: ids.New(), MentorshipID: mentorshipID, ObjectiveID: req.ObjectiveId,
		Note: ptr.Deref(req.Note), At: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	cross := row.CrossFlock != 0
	rep := int64(1)
	if cross {
		rep = 2
	}
	s.bumpCareer(ctx, row.MentorID, rep, 1, 0, 5)
	s.bumpCareer(ctx, row.LearnerID, 0, 0, 1, 2)
	if cross {
		s.recordMentoringAid(ctx, row)
	}
	updated, err := s.st.Q.GetMentorship(ctx, mentorshipID)
	if err != nil {
		return api.Mentorship{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "mentorship.handoff", Actor: row.MentorID,
		Payload: map[string]any{
			"mentorshipId": mentorshipID, "objectiveId": req.ObjectiveId, "crossFlock": cross,
		},
	})
	return projectMentorship(updated), nil
}

// EndMentorship closes a mentorship.
func (s *Service) EndMentorship(ctx context.Context, mentorshipID string) error {
	if _, err := s.st.Q.GetMentorship(ctx, mentorshipID); err != nil {
		return apperr.NotFound("mentorship-not-found", "no such mentorship")
	}
	return apperr.Wrap(s.st.Q.EndMentorship(ctx, mentorshipID))
}

// recordMentoringAid scores a cross-flock handoff toward the learner's flock
// at gatherings (best-effort; scoring never blocks the handoff).
func (s *Service) recordMentoringAid(ctx context.Context, m storegen.Mentorship) {
	if s.aid == nil {
		return
	}
	learner, err := s.st.Q.GetPlayer(ctx, m.LearnerID)
	if err != nil || learner.FlockID == nil {
		return
	}
	_, _ = s.aid.RecordAid(ctx, gathering.AidMentoring, m.MentorID, *learner.FlockID)
}
