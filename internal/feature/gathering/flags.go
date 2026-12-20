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

// ListFlags returns the session's interference flags for host adjudication
// (gathering rule 6): the host separates accident from grief.
func (s *Service) ListFlags(ctx context.Context) ([]api.Flag, error) {
	rows, err := s.st.Q.ListFlags(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Flag, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.flagView(ctx, r))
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
	// The penalty is real teamwork loss: one player, or every seated flock member.
	if req.PlayerId != nil {
		s.awardPlayer(ctx, *req.PlayerId, -float64(req.Points))
	} else {
		s.awardFlock(ctx, flockID, -float64(req.Points))
	}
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

func projectFlag(r storegen.Flag) api.Flag {
	f := api.Flag{
		Id:       r.ID,
		Kind:     api.FlagKind(r.Kind),
		At:       timex.Parse(r.At),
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
		At:       timex.Parse(r.At),
	}
}
