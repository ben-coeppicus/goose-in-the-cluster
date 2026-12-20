// Package gathering owns the co-op gathering mechanics (modes.md rules 4–6):
// the honk (a call for aid), cross-flock interference flags, and host teamwork
// penalties. Any flock may honk; answering with another flock is scored
// teamwork. The scoring engine accrues the teamwork deltas from the honk and
// penalty events emitted here, so this package only records and broadcasts.
package gathering

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service records honks, interference flags and host penalties.
type Service struct {
	st  *store.Store
	bus *events.Bus
}

// New builds the gathering service.
func New(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }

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
	row, err := s.st.Q.CreateHonk(ctx, storegen.CreateHonkParams{
		ID: ids.New(), FlockID: flockID, Message: message, ObjectiveID: req.ObjectiveId,
		Status: string(api.HonkStatusOpen), At: time.Now().UTC().Format(time.RFC3339),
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
	var rows []storegen.Honk
	var err error
	if status != nil && *status == api.HonkStatusOpen {
		rows, err = s.st.Q.ListOpenHonks(ctx)
	} else {
		rows, err = s.st.Q.ListHonks(ctx)
	}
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
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "honk.answered", Actor: "system",
		Payload: api.HonkAnsweredPayload{Honk: h, Type: api.HonkAnsweredPayloadTypeHonkAnswered},
	})
	return h, nil
}

// ListFlags returns the session's interference flags for host adjudication
// (gathering rule 6): the host separates accident from grief.
func (s *Service) ListFlags(ctx context.Context) ([]api.Flag, error) {
	rows, err := s.st.Q.ListFlags(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Flag, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectFlag(r))
	}
	return out, nil
}

// RaiseFlag records a monitoring-flagged meddling/interference act and emits
// flag.raised. It is the hook the trail/monitoring layer calls; flock, player
// and trail sequence are optional attribution.
func (s *Service) RaiseFlag(ctx context.Context, kind api.FlagKind, flockID, playerID string, trailSeq int64, detail string) (api.Flag, error) {
	if !kind.Valid() {
		return api.Flag{}, apperr.BadRequest(apperr.CodeInvalidRequest, "unknown flag kind")
	}
	params := storegen.CreateFlagParams{
		ID: ids.New(), Kind: string(kind), Detail: detail,
		At: time.Now().UTC().Format(time.RFC3339),
	}
	if flockID != "" {
		params.FlockID = &flockID
	}
	if playerID != "" {
		params.PlayerID = &playerID
	}
	if trailSeq > 0 {
		params.TrailSeq = &trailSeq
	}
	row, err := s.st.Q.CreateFlag(ctx, params)
	if err != nil {
		return api.Flag{}, apperr.Wrap(err)
	}
	f := projectFlag(row)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "flag.raised", Actor: "system",
		Payload: api.FlagRaisedPayload{Flag: f, Type: api.FlagRaisedPayloadTypeFlagRaised},
	})
	return f, nil
}

// PenalizeFlock applies a host teamwork-point penalty for repeated deliberate
// interference (gathering rule 6). Omit PlayerId to penalize the whole flock.
// The penalty is recorded as an interference flag (flag.raised) the scoring
// engine accrues.
func (s *Service) PenalizeFlock(ctx context.Context, flockID string, req api.PenaltyRequest) (api.Penalty, error) {
	if _, err := s.st.Q.GetFlock(ctx, flockID); err != nil {
		return api.Penalty{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	if req.Reason == "" {
		return api.Penalty{}, apperr.BadRequest(apperr.CodeInvalidRequest, "reason is required")
	}
	if req.Points <= 0 {
		return api.Penalty{}, apperr.BadRequest(apperr.CodeInvalidRequest, "points must be positive")
	}
	if req.PlayerId != nil {
		if _, err := s.st.Q.GetPlayer(ctx, *req.PlayerId); err != nil {
			return api.Penalty{}, apperr.NotFound("player-not-found", "no such player")
		}
	}
	row, err := s.st.Q.CreatePenalty(ctx, storegen.CreatePenaltyParams{
		ID: ids.New(), FlockID: flockID, PlayerID: req.PlayerId, Reason: req.Reason,
		Points: float64(req.Points), At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Penalty{}, apperr.Wrap(err)
	}
	p := projectPenalty(row)
	// A host penalty is recorded as an interference flag (gathering rule 6);
	// flag.raised is the catalog event the stage and scoring engine react to.
	playerID := ""
	if req.PlayerId != nil {
		playerID = *req.PlayerId
	}
	_, _ = s.RaiseFlag(ctx, api.FlagKindInterference, flockID, playerID, 0, "host penalty: "+req.Reason)
	return p, nil
}

// ListPenalties returns penalties session-wide, or for one flock when flockID
// is set.
func (s *Service) ListPenalties(ctx context.Context, flockID string) ([]api.Penalty, error) {
	var rows []storegen.Penalty
	var err error
	if flockID == "" {
		rows, err = s.st.Q.ListPenalties(ctx)
	} else {
		rows, err = s.st.Q.ListPenaltiesByFlock(ctx, flockID)
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Penalty, 0, len(rows))
	for _, r := range rows {
		out = append(out, projectPenalty(r))
	}
	return out, nil
}

func projectHonk(r storegen.Honk) api.Honk {
	h := api.Honk{
		Id:                r.ID,
		FlockId:           r.FlockID,
		Status:            api.HonkStatus(r.Status),
		At:                parseTime(r.At),
		AnsweredByFlockId: r.AnsweredByFlockID,
		ObjectiveId:       r.ObjectiveID,
	}
	if r.Message != "" {
		h.Message = &r.Message
	}
	if r.ExpiresAt != nil {
		t := parseTime(*r.ExpiresAt)
		h.ExpiresAt = &t
	}
	return h
}

func projectFlag(r storegen.Flag) api.Flag {
	f := api.Flag{
		Id:       r.ID,
		Kind:     api.FlagKind(r.Kind),
		At:       parseTime(r.At),
		FlockId:  r.FlockID,
		PlayerId: r.PlayerID,
	}
	if r.Detail != "" {
		f.Detail = &r.Detail
	}
	if r.TrailSeq != nil {
		seq := int(*r.TrailSeq)
		f.TrailSeq = &seq
	}
	return f
}

func projectPenalty(r storegen.Penalty) api.Penalty {
	return api.Penalty{
		Id:       r.ID,
		FlockId:  r.FlockID,
		PlayerId: r.PlayerID,
		Reason:   r.Reason,
		Points:   float32(r.Points),
		At:       parseTime(r.At),
	}
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
