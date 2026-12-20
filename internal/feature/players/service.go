package players

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// Service owns the roster, private progression and role management.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
}

// New builds the players service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service) *Service {
	return &Service{st: st, bus: bus, content: contentSvc}
}

// List returns the roster including held seats.
func (s *Service) List(ctx context.Context) ([]api.PlayerSummary, error) {
	rows, err := s.st.Q.ListPlayers(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.PlayerSummary, 0, len(rows))
	for _, r := range rows {
		out = append(out, Summary(r))
	}
	return out, nil
}

// Get returns a public player projection.
func (s *Service) Get(ctx context.Context, playerID string) (api.Player, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Player{}, apperr.NotFound("player-not-found", "no such player")
	}
	return ToPlayer(row, s.badges(ctx, playerID)), nil
}

// Me returns the owner-only private projection (FR-69).
func (s *Service) Me(ctx context.Context, playerID string) (api.PlayerPrivate, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.PlayerPrivate{}, apperr.NotFound("player-not-found", "no such player")
	}
	priv := api.PlayerPrivate{
		Id: row.ID, DisplayName: row.DisplayName, Connection: api.ConnectionState(row.Connection),
		SeatHeld: row.SeatHeld != 0, GooseRank: api.GooseRank(row.GooseRank),
		CareerPoints: int(row.CareerPoints), IsHost: row.IsHost != 0,
		JoinedAt: timex.Parse(row.JoinedAt), LastSeenAt: timex.Parse(row.LastSeenAt),
		Career: Career(row), PersonalBests: s.bests(ctx, playerID),
		RoleAbilities: s.roleAbilities(ctx, row.Role), SecretObjectives: s.secrets(ctx, playerID),
	}
	role := api.RoleId(row.Role)
	priv.Role = &role
	if row.FlockID != nil {
		priv.FlockId = row.FlockID
	}
	if row.Appearance != "" {
		priv.Appearance = &row.Appearance
	}
	muted := row.Muted != 0
	priv.Muted = &muted
	badges := s.badges(ctx, playerID)
	if len(badges) > 0 {
		priv.Badges = &badges
	}
	if b, berr := s.Briefing(ctx, playerID); berr == nil {
		priv.PrivateBriefing = &b
	}
	return priv, nil
}

// UpdateMe updates display name / language.
func (s *Service) UpdateMe(ctx context.Context, playerID string, patch api.PlayerPatch) (api.Player, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Player{}, apperr.NotFound("player-not-found", "no such player")
	}
	name, lang := row.DisplayName, row.Language
	if patch.DisplayName != nil {
		name = *patch.DisplayName
	}
	if patch.Language != nil {
		lang = *patch.Language
	}
	updated, err := s.st.Q.UpdatePlayerProfile(ctx, storegen.UpdatePlayerProfileParams{
		DisplayName: name, Language: lang, ID: playerID,
	})
	if err != nil {
		return api.Player{}, apperr.Wrap(err)
	}
	return ToPlayer(updated, s.badges(ctx, playerID)), nil
}

// DeleteMyData deletes the player's data and releases the seat (FR-90).
func (s *Service) DeleteMyData(ctx context.Context, playerID string) (api.DataDeletionResult, error) {
	if _, err := s.st.Q.GetPlayer(ctx, playerID); err != nil {
		return api.DataDeletionResult{}, apperr.NotFound("player-not-found", "no such player")
	}
	_ = s.st.Q.RevokePlayerTokens(ctx, &playerID)
	if err := s.st.Q.DeletePlayer(ctx, playerID); err != nil {
		return api.DataDeletionResult{}, apperr.Wrap(err)
	}
	return api.DataDeletionResult{Deleted: true, DeletedAt: time.Now().UTC()}, nil
}

// Briefing returns the private role briefing + whispers (FR-69). Whispers are
// the ones the guide has already released to this role in the active run, so
// the briefing grows as the story unfolds and never spoils what is to come.
func (s *Service) Briefing(ctx context.Context, playerID string) (api.Briefing, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Briefing{}, apperr.NotFound("player-not-found", "no such player")
	}
	// Prefer the active run's module briefing for this role.
	if row.FlockID != nil {
		if run, rerr := s.st.Q.GetActiveRunByFlock(ctx, *row.FlockID); rerr == nil {
			if m, merr := s.content.InternalModule(ctx, run.ModuleSlug); merr == nil {
				for _, b := range m.Briefings {
					if b.RoleID == row.Role {
						released := scenarioStory.ParseCursor(run.StoryCursor).Whispers[row.Role]
						return briefingFromModule(b, released), nil
					}
				}
			}
		}
	}
	// Fall back to the role definition's information.
	role, rerr := s.content.InternalRole(ctx, row.Role)
	if rerr != nil {
		return api.Briefing{Title: row.Role, Body: "Your role briefing arrives with the mission."}, nil
	}
	body := role.Description
	if len(role.Information) > 0 {
		body += "\n\n" + joinLines(role.Information)
	}
	return api.Briefing{Title: role.Title, Body: body}, nil
}

// briefingFromModule projects a module briefing with the whispers released so far.
func briefingFromModule(b module.Briefing, released []scenarioStory.Whisper) api.Briefing {
	out := api.Briefing{Title: b.Title, Body: b.Body, RoleNotes: ptr.OrNil(b.RoleNotes)}
	if len(released) > 0 {
		whispers := make([]api.NarratorLine, 0, len(released))
		for _, w := range released {
			whispers = append(whispers, api.NarratorLine{
				Id: w.ID, Speaker: api.NarratorLineSpeakerHonkbert, Text: w.Text,
				Tone: api.NarratorTone(w.Tone), At: w.At,
			})
		}
		out.Whispers = &whispers
	}
	return out
}
