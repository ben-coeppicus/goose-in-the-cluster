package gathering

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// CallHonk broadcasts a call for aid from a flock (gathering rule 4). Any flock
// may honk; the honk starts open and is answered by another flock.
func (s *Service) CallHonk(ctx context.Context, flockID string, req api.HonkRequest) (api.Honk, error) {
	if _, err := s.st.Q.GetFlock(ctx, flockID); err != nil {
		return api.Honk{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	message := ""
	if req.Message != nil {
		message = *req.Message
	}
	now := time.Now().UTC()
	expires := now.Add(HonkTTL).Format(time.RFC3339)
	row, err := s.st.Q.CreateHonk(ctx, storegen.CreateHonkParams{
		ID: ids.New(), FlockID: flockID, Message: message, ObjectiveID: req.ObjectiveId,
		Status: string(api.HonkStatusOpen), At: now.Format(time.RFC3339), ExpiresAt: &expires,
	})
	if err != nil {
		return api.Honk{}, apperr.Wrap(err)
	}
	h := projectHonk(row)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "honk.called", Actor: "system",
		Payload: api.HonkCalledPayload{Honk: h, Type: api.HonkCalledPayloadTypeHonkCalled},
	})
	return h, nil
}

// ListHonks returns open and recent honks across the session, optionally
// filtered by status.
func (s *Service) ListHonks(ctx context.Context, status *api.HonkStatus) ([]api.Honk, error) {
	if status != nil && !status.Valid() {
		return nil, apperr.BadRequest(apperr.CodeInvalidRequest, "unknown honk status")
	}
	if _, err := s.ExpireHonks(ctx); err != nil {
		return nil, err
	}
	rows, err := s.st.Q.ListHonks(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Honk, 0, len(rows))
	for _, r := range rows {
		if status != nil && r.Status != string(*status) {
			continue
		}
		out = append(out, projectHonk(r))
	}
	return out, nil
}

// AnswerHonk answers a honk with another flock (gathering rule 5). A flock
// cannot answer its own honk, and a honk is answered at most once. The
// honk.answered event carries the teamwork signal the scoring engine accrues.
func (s *Service) AnswerHonk(ctx context.Context, honkID string, req api.HonkAnswerRequest) (api.Honk, error) {
	row, err := s.st.Q.GetHonk(ctx, honkID)
	if err != nil {
		return api.Honk{}, apperr.NotFound("honk-not-found", "no such honk")
	}
	if honkLapsed(row, time.Now()) {
		_ = s.st.Q.ExpireHonk(ctx, honkID)
		row.Status = string(api.HonkStatusExpired)
	}
	switch row.Status {
	case string(api.HonkStatusAnswered):
		return api.Honk{}, apperr.Conflict(apperr.CodeAlreadyAnswered, "honk already answered")
	case string(api.HonkStatusExpired):
		return api.Honk{}, apperr.Conflict(apperr.CodeConflict, "honk has expired")
	}
	if req.FlockId == row.FlockID {
		return api.Honk{}, apperr.Conflict(apperr.CodeSameFlock, "a flock cannot answer its own honk")
	}
	if _, err := s.st.Q.GetFlock(ctx, req.FlockId); err != nil {
		return api.Honk{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	if err := s.st.Q.AnswerHonk(ctx, storegen.AnswerHonkParams{
		AnsweredByFlockID: &req.FlockId, ID: honkID,
	}); err != nil {
		return api.Honk{}, apperr.Wrap(err)
	}
	updated, err := s.st.Q.GetHonk(ctx, honkID)
	if err != nil {
		return api.Honk{}, apperr.Wrap(err)
	}
	h := projectHonk(updated)
	// Answering is a scored teamwork objective: every seated member of the
	// answering flock earns HonkAnswerPoints in their active run.
	s.awardFlock(ctx, req.FlockId, HonkAnswerPoints)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "honk.answered", Actor: "system",
		Payload: api.HonkAnsweredPayload{Honk: h, Type: api.HonkAnsweredPayloadTypeHonkAnswered},
	})
	return h, nil
}

func projectHonk(r storegen.Honk) api.Honk {
	h := api.Honk{
		Id:                r.ID,
		FlockId:           r.FlockID,
		Status:            api.HonkStatus(r.Status),
		At:                timex.Parse(r.At),
		AnsweredByFlockId: r.AnsweredByFlockID,
		ObjectiveId:       r.ObjectiveID,
	}
	if r.Message != "" {
		h.Message = &r.Message
	}
	if r.ExpiresAt != nil {
		t := timex.Parse(*r.ExpiresAt)
		h.ExpiresAt = &t
	}
	return h
}
