package runs

import (
	"context"
	"encoding/json"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Replay reconstructs the audit trail from the event log (FR-32).
func (s *Service) Replay(ctx context.Context, runID, cursor string, limit int) (api.ReplayTrail, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.ReplayTrail{}, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListEventsByRunAfter(ctx, storegen.ListEventsByRunAfterParams{
		RunID: &runID, ID: cursor, Limit: int64(limit),
	})
	if err != nil {
		return api.ReplayTrail{}, apperr.Wrap(err)
	}
	items := make([]api.ReplayEntry, 0, len(rows))
	for i, r := range rows {
		entry := api.ReplayEntry{
			Seq: i, EventId: r.ID, Type: api.EventType(r.Type), Time: timex.Parse(r.Time),
		}
		actor := r.Actor
		entry.Actor = &actor
		var data map[string]any
		if json.Unmarshal([]byte(r.Payload), &data) == nil {
			entry.Data = &data
		}
		items = append(items, entry)
	}
	var next *string
	if len(rows) == limit && len(rows) > 0 {
		next = &rows[len(rows)-1].ID
	}
	return api.ReplayTrail{RunId: runID, Items: items, NextCursor: next}, nil
}

// Trail returns the monitoring-attributed action trail. Race frames hide actors
// live; players unmask them during play (FR-28).
func (s *Service) Trail(ctx context.Context, runID string, offset, limit int, p httpx.Principal) (api.Trail, error) {
	row, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return api.Trail{}, apperr.NotFound("run-not-found", "no such run")
	}
	rows, err := s.st.Q.ListTrailEntries(ctx, storegen.ListTrailEntriesParams{
		RunID: runID, Limit: int64(limit), Offset: int64(offset),
	})
	if err != nil {
		return api.Trail{}, apperr.Wrap(err)
	}
	hideActors := row.Frame == string(api.FrameRace) && !p.IsHost()
	items := make([]api.TrailEntry, 0, len(rows))
	for _, r := range rows {
		e := api.TrailEntry{
			Seq: int(r.Seq), Time: timex.Parse(r.Time), Action: r.Action,
			Attribution: api.TrailAttribution(r.Attribution), ResourceRef: ptr.OrNil(r.ResourceRef),
			ActorFlockId: r.ActorFlockID,
		}
		if r.ActorPlayerID != nil && (!hideActors || r.Attribution != "hidden") {
			e.ActorPlayerId = r.ActorPlayerID
		}
		cf := r.CrossFlock != 0
		e.CrossFlock = &cf
		items = append(items, e)
	}
	return api.Trail{RunId: runID, Items: items, NextCursor: httpx.SeqCursor(offset, len(rows), limit)}, nil
}

// Unmask deduces a hidden actor; a correct unmask scores (FR-28).
func (s *Service) Unmask(ctx context.Context, runID string, seq int, req api.UnmaskRequest) (api.UnmaskResult, error) {
	r, err := s.st.Q.GetTrailEntry(ctx, storegen.GetTrailEntryParams{RunID: runID, Seq: int64(seq)})
	if err != nil {
		return api.UnmaskResult{}, apperr.NotFound("trail-not-found", "no such trail entry")
	}
	correct := r.ActorPlayerID != nil && *r.ActorPlayerID == req.SuspectPlayerId
	if correct {
		_ = s.st.Q.UnmaskTrailEntry(ctx, storegen.UnmaskTrailEntryParams{RunID: runID, Seq: int64(seq)})
		r.Attribution = "unmasked"
	}
	entry := api.TrailEntry{
		Seq: int(r.Seq), Time: timex.Parse(r.Time), Action: r.Action,
		Attribution: api.TrailAttribution(r.Attribution), ResourceRef: ptr.OrNil(r.ResourceRef),
		ActorFlockId: r.ActorFlockID, ActorPlayerId: r.ActorPlayerID,
	}
	res := api.UnmaskResult{Correct: correct, Entry: entry}
	if correct {
		pts := float32(5)
		res.PointsAwarded = &pts
		_ = s.scoring.RecordDelta(ctx, runID, req.SuspectPlayerId, api.ScoringDimensionLearning, 2)
	}
	return res, nil
}
