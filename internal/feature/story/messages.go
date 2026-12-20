package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// PostMessage posts table talk. Muted players are rejected; `role` channels
// are visible only to players holding the same role (and the host).
func (s *Service) PostMessage(ctx context.Context, runID, playerID, displayName string, req api.MessageRequest) (api.Message, error) {
	if _, err := s.st.Q.GetRun(ctx, runID); err != nil {
		return api.Message{}, apperr.NotFound("run-not-found", "no such run")
	}
	pl, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Message{}, apperr.NotFound("player-not-found", "no such player")
	}
	if isMuted(pl) {
		return api.Message{}, apperr.Forbidden("you are muted in table talk")
	}
	if req.Text == "" || len(req.Text) > 4000 {
		return api.Message{}, apperr.BadRequest(apperr.CodeInvalidRequest, "message text must be 1-4000 characters")
	}
	channel := api.MessageChannelTable
	if req.Channel != nil {
		channel = api.MessageChannel(*req.Channel)
	}
	if !channel.Valid() {
		return api.Message{}, apperr.BadRequest(apperr.CodeInvalidRequest, "unknown message channel")
	}
	if displayName == "" {
		displayName = pl.DisplayName
	}
	row, err := s.st.Q.CreateMessage(ctx, storegen.CreateMessageParams{
		ID: ids.New(), RunID: runID, PlayerID: playerID, DisplayName: displayName,
		Channel: string(channel), Text: req.Text, At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.Message{}, apperr.Wrap(err)
	}
	msg := message(row)
	in := events.Input{
		Type: "table.message", RunID: runID, Actor: playerID,
		Payload: api.TableMessagePayload{Message: msg, Type: api.TableMessagePayloadTypeTableMessage},
	}
	if channel == api.MessageChannelRole {
		in.Visibility = "role"
		in.RoleID = pl.Role
	}
	_, _ = s.bus.Publish(ctx, in)
	return msg, nil
}

// ListMessages returns table talk visible to the principal. Role-channel
// messages reach only matching roles and the host; tombstoned messages keep
// the fact but show empty text.
func (s *Service) ListMessages(ctx context.Context, runID, channel string, p httpx.Principal) ([]api.Message, error) {
	var rows []storegen.Message
	var err error
	if channel != "" {
		rows, err = s.st.Q.ListMessagesByChannel(ctx, storegen.ListMessagesByChannelParams{RunID: runID, Channel: channel})
	} else {
		rows, err = s.st.Q.ListMessages(ctx, runID)
	}
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Message, 0, len(rows))
	for _, r := range rows {
		if r.Channel == string(api.MessageChannelRole) && !s.canSeeRoleMessage(ctx, p, r) {
			continue
		}
		out = append(out, message(r))
	}
	return out, nil
}

// canSeeRoleMessage resolves the sender's role to gate role-channel visibility.
func (s *Service) canSeeRoleMessage(ctx context.Context, p httpx.Principal, r storegen.Message) bool {
	if p.IsHost() {
		return true
	}
	if p.RoleID == "" {
		return false
	}
	pl, err := s.st.Q.GetPlayer(ctx, r.PlayerID)
	return err == nil && pl.Role == p.RoleID
}

// isMuted reports whether a player is currently muted, honoring expiry.
func isMuted(pl storegen.Player) bool {
	if pl.Muted == 0 {
		return false
	}
	if pl.MuteUntil != nil && !timex.Parse(*pl.MuteUntil).After(time.Now().UTC()) {
		return false
	}
	return true
}
