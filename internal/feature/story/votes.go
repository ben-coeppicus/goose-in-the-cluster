package story

import (
	"context"
	"sort"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// voteCount mirrors the anonymous tally entry in api.VoteTally (a type alias
// keeps the two structurally identical so the slice assigns directly).
type voteCount = struct {
	PlayerId api.ULID `json:"playerId"`
	Votes    int      `json:"votes"`
}

// CastVote records an accusation vote (upsert per voter) and returns the
// updated tally. The tally stays hidden until the reveal (FR-27).
func (s *Service) CastVote(ctx context.Context, runID, voterID string, req api.VoteRequest) (api.VoteTally, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.VoteTally{}, apperr.NotFound("run-not-found", "no such run")
	}
	if req.AccusedPlayerId == "" {
		return api.VoteTally{}, apperr.BadRequest(apperr.CodeInvalidRequest, "accusedPlayerId is required")
	}
	if _, err := s.st.Q.GetPlayer(ctx, req.AccusedPlayerId); err != nil {
		return api.VoteTally{}, apperr.NotFound("player-not-found", "no such accused player")
	}
	if _, err := s.st.Q.CastVote(ctx, storegen.CastVoteParams{
		RunID: runID, VoterID: voterID, AccusedID: req.AccusedPlayerId,
		Reason: ptr.Deref(req.Reason), At: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return api.VoteTally{}, apperr.Wrap(err)
	}
	tally, err := s.VoteTally(ctx, runID)
	if err != nil {
		return api.VoteTally{}, err
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "vote.update", RunID: runID, Actor: voterID,
		Payload: api.VoteUpdatePayload{Tally: tally, Type: api.VoteUpdatePayloadTypeVoteUpdate},
	})
	return tally, nil
}

// VoteTally aggregates votes by accused. Eligible is the run's player count;
// the result is never revealed here (the host reveal is a separate operation).
func (s *Service) VoteTally(ctx context.Context, runID string) (api.VoteTally, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.VoteTally{}, apperr.NotFound("run-not-found", "no such run")
	}
	votes, err := s.st.Q.ListVotes(ctx, runID)
	if err != nil {
		return api.VoteTally{}, apperr.Wrap(err)
	}
	counts := map[string]int{}
	for _, v := range votes {
		counts[v.AccusedID]++
	}
	entries := make([]voteCount, 0, len(counts))
	for id, n := range counts {
		entries = append(entries, voteCount{PlayerId: id, Votes: n})
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].PlayerId < entries[j].PlayerId })
	return api.VoteTally{
		RunId: runID, Eligible: s.playerCount(ctx, runID), VotesCast: len(votes),
		Revealed: false, Tally: entries,
	}, nil
}

func (s *Service) playerCount(ctx context.Context, runID string) int {
	rp, err := s.st.Q.ListRunPlayers(ctx, runID)
	if err != nil {
		return 0
	}
	return len(rp)
}
