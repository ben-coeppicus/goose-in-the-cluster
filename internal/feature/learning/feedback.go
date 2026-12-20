package learning

import (
	"context"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// GiveFeedback records instructor/host feedback for a run (FR-51).
func (s *Service) GiveFeedback(ctx context.Context, runID, authorID string, req api.FeedbackRequest) (api.Feedback, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.Feedback{}, apperr.NotFound("run-not-found", "no such run")
	}
	if err := s.validateFeedback(ctx, runID, req); err != nil {
		return api.Feedback{}, err
	}
	var rating *int64
	if req.Rating != nil {
		r := int64(*req.Rating)
		rating = &r
	}
	row, err := s.st.Q.CreateFeedback(ctx, storegen.CreateFeedbackParams{
		ID: ids.New(), RunID: runID, AuthorID: authorID, PlayerID: req.PlayerId,
		FlockID: req.FlockId, Text: req.Text, Rating: rating,
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Feedback{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "feedback.given", RunID: runID, Actor: authorID,
		Payload: map[string]any{"feedbackId": row.ID, "playerId": ptr.Deref(req.PlayerId)},
	})
	return projectFeedback(row), nil
}

// ListFeedback returns the feedback recorded for a run.
func (s *Service) ListFeedback(ctx context.Context, runID string) ([]api.Feedback, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return nil, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListFeedback(ctx, runID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Feedback, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectFeedback(r))
	}
	return out, nil
}

// validateFeedback enforces FR-51 feedback invariants: text is required, a
// rating is 1–5, and a named player must have taken part in the run.
func (s *Service) validateFeedback(ctx context.Context, runID string, req api.FeedbackRequest) error {
	if strings.TrimSpace(req.Text) == "" {
		return apperr.BadRequest(apperr.CodeValidation, "feedback text is required")
	}
	if req.Rating != nil && (*req.Rating < 1 || *req.Rating > 5) {
		return apperr.BadRequest(apperr.CodeValidation, "rating must be between 1 and 5")
	}
	if req.PlayerId != nil {
		players, err := s.st.Q.ListRunPlayers(ctx, runID)
		if err != nil {
			return apperr.Wrap(err)
		}
		for _, rp := range players {
			if rp.PlayerID == *req.PlayerId {
				return nil
			}
		}
		return apperr.BadRequest(apperr.CodeValidation, "that player did not take part in this run")
	}
	return nil
}
