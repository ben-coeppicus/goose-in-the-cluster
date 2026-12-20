package auth

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/players"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Join exchanges a join code for a player token, seating or re-attaching a
// player (FR-77/85).
func (s *Service) Join(ctx context.Context, req api.JoinRequest) (api.TokenResponse, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	if sess.Phase == string(api.SessionPhaseEnded) {
		return api.TokenResponse{}, apperr.New(http.StatusGone, apperr.CodeGone, "session has ended")
	}
	if req.Code != sess.JoinCode {
		return api.TokenResponse{}, apperr.Unauthorized("invalid join code")
	}

	var pl storegen.Player
	if req.PlayerId != nil {
		if existing, gerr := s.st.Q.GetPlayer(ctx, *req.PlayerId); gerr == nil {
			// Re-attach the held seat: restore connection, keep state and role.
			now := time.Now().UTC().Format(time.RFC3339)
			if uerr := s.st.Q.SetPlayerConnection(ctx, storegen.SetPlayerConnectionParams{
				Connection: "online", LastSeenAt: now, ID: existing.ID,
			}); uerr != nil {
				return api.TokenResponse{}, apperr.Wrap(uerr)
			}
			existing.Connection = "online"
			pl = existing
		}
	}
	if pl.ID == "" {
		pl, err = s.createPlayer(ctx, ptr.Deref(req.DisplayName), "")
		if err != nil {
			return api.TokenResponse{}, err
		}
	}

	token, exp, err := s.issue(ctx, api.PrincipalPlayer, &pl.ID, "", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	s.emitJoined(ctx, pl)
	badges := s.badges(ctx, pl.ID)
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalPlayer,
		Player: ptrPlayer(players.ToPlayer(pl, badges)), ExpiresAt: exp,
	}, nil
}

// Host exchanges the host key for a host token.
func (s *Service) Host(ctx context.Context, req api.HostAuthRequest) (api.TokenResponse, error) {
	sess, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	if hashToken(req.HostKey) != sess.HostKeyHash {
		return api.TokenResponse{}, apperr.Unauthorized("invalid host key")
	}
	token, exp, err := s.issue(ctx, api.PrincipalHost, nil, "host", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{Token: token, Principal: api.PrincipalHost, ExpiresAt: exp}, nil
}

// IssueHostTokenForPlayer issues a host token bound to a player seat (used by
// host transfer). The seat keeps its player identity and gains host controls.
func (s *Service) IssueHostTokenForPlayer(ctx context.Context, playerID string) (api.TokenResponse, error) {
	pl, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.TokenResponse{}, apperr.NotFound("player-not-found", "no such player")
	}
	token, exp, err := s.issue(ctx, api.PrincipalHost, &pl.ID, "host", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalHost,
		Player: ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID))), ExpiresAt: exp,
	}, nil
}

// CreateViewToken issues a read-only view or instructor token (host-only).
func (s *Service) CreateViewToken(ctx context.Context, req api.ViewTokenRequest) (api.TokenResponse, error) {
	kind := api.PrincipalView
	if req.Principal != nil {
		kind = api.Principal(*req.Principal)
	}
	if kind != api.PrincipalView && kind != api.PrincipalInstructor {
		return api.TokenResponse{}, apperr.BadRequest(apperr.CodeInvalidRequest, "principal must be view or instructor")
	}
	token, exp, err := s.issue(ctx, kind, nil, ptr.Deref(req.Label), req.ExpiresAt)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{Token: token, Principal: kind, ExpiresAt: exp}, nil
}

// Revoke revokes the presented token.
func (s *Service) Revoke(ctx context.Context, tokenHash string) error {
	return apperr.Wrap(s.st.Q.RevokeToken(ctx, tokenHash))
}

// Refresh rotates the presented token, preserving principal and seat.
func (s *Service) Refresh(ctx context.Context, tokenHash string) (api.TokenResponse, error) {
	row, err := s.st.Q.GetToken(ctx, tokenHash)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("invalid or revoked token")
	}
	if rerr := s.st.Q.RevokeToken(ctx, tokenHash); rerr != nil {
		return api.TokenResponse{}, apperr.Wrap(rerr)
	}
	token, exp, err := s.issue(ctx, api.Principal(row.Principal), row.PlayerID, row.Label, nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	resp := api.TokenResponse{Token: token, Principal: api.Principal(row.Principal), ExpiresAt: exp}
	if row.PlayerID != nil {
		if pl, perr := s.st.Q.GetPlayer(ctx, *row.PlayerID); perr == nil {
			resp.Player = ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID)))
		}
	}
	return resp, nil
}

// issue creates a token row and returns the raw token plus its expiry.
func (s *Service) issue(ctx context.Context, kind api.Principal, playerID *string, label string, expiresAt *time.Time) (string, *time.Time, error) {
	token, err := newToken()
	if err != nil {
		return "", nil, apperr.Wrap(err)
	}
	exp := time.Now().UTC().Add(tokenTTL)
	if expiresAt != nil {
		exp = expiresAt.UTC()
	}
	expStr := exp.Format(time.RFC3339)
	if _, err := s.st.Q.CreateToken(ctx, storegen.CreateTokenParams{
		TokenHash: hashToken(token), Principal: string(kind), PlayerID: playerID,
		Label: label, ExpiresAt: &expStr, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return "", nil, apperr.Wrap(err)
	}
	return token, &exp, nil
}

func (s *Service) createPlayer(ctx context.Context, displayName, oidcSub string) (storegen.Player, error) {
	if strings.TrimSpace(displayName) == "" {
		displayName = randomName()
	}
	now := time.Now().UTC().Format(time.RFC3339)
	pl, err := s.st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: displayName, Role: string(api.RoleIdIntern),
		Appearance: "", Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		return storegen.Player{}, apperr.Wrap(err)
	}
	if oidcSub != "" {
		if err := s.st.Q.SetPlayerOIDCSub(ctx, storegen.SetPlayerOIDCSubParams{OidcSub: &oidcSub, ID: pl.ID}); err != nil {
			return storegen.Player{}, apperr.Wrap(err)
		}
	}
	return pl, nil
}

func (s *Service) emitJoined(ctx context.Context, pl storegen.Player) {
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.joined", Actor: pl.ID,
		Payload: api.PlayerJoinedPayload{Player: players.Summary(pl)},
	})
}

func (s *Service) badges(ctx context.Context, playerID string) []api.BadgeAward {
	rows, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.BadgeAward, 0, len(rows))
	for _, r := range rows {
		out = append(out, api.BadgeAward{
			BadgeId: r.BadgeID, AwardedAt: timex.Parse(r.AwardedAt), RunId: r.RunID,
		})
	}
	return out
}
