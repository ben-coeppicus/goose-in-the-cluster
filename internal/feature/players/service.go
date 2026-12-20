package players

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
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
		JoinedAt: parseTime(row.JoinedAt), LastSeenAt: parseTime(row.LastSeenAt),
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

// Briefing returns the private role briefing + whispers (FR-69).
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
						return briefingFromModule(b), nil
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

// ExportProgression shapes career/badges/bests for the local profile (FR-84).
func (s *Service) ExportProgression(ctx context.Context, playerID string) (api.ProgressionExport, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.ProgressionExport{}, apperr.NotFound("player-not-found", "no such player")
	}
	return api.ProgressionExport{
		PlayerId: playerID, ExportedAt: time.Now().UTC(), Career: Career(row),
		Badges: s.badges(ctx, playerID), PersonalBests: s.bests(ctx, playerID),
	}, nil
}

// ExportData is the full personal export (FR-90).
func (s *Service) ExportData(ctx context.Context, playerID string) (api.PlayerExport, error) {
	priv, err := s.Me(ctx, playerID)
	if err != nil {
		return api.PlayerExport{}, err
	}
	prog, _ := s.ExportProgression(ctx, playerID)
	return api.PlayerExport{
		Player: priv, Progression: prog, ExportedAt: time.Now().UTC(),
	}, nil
}

// RequestRoleSwap requests a role change.
func (s *Service) RequestRoleSwap(ctx context.Context, playerID string, req api.RoleSwapRequest) (api.RoleRequest, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.RoleRequest{}, apperr.NotFound("player-not-found", "no such player")
	}
	current := row.Role
	rr, err := s.st.Q.CreateRoleRequest(ctx, storegen.CreateRoleRequestParams{
		ID: ids.New(), PlayerID: playerID, CurrentRole: &current,
		RequestedRole: string(req.RequestedRole), Reason: deref(req.Reason),
		At: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return api.RoleRequest{}, apperr.Wrap(err)
	}
	return s.projectRoleRequest(ctx, rr), nil
}

// ListRoleRequests returns pending swaps (host).
func (s *Service) ListRoleRequests(ctx context.Context) ([]api.RoleRequest, error) {
	rows, err := s.st.Q.ListRoleRequests(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.RoleRequest, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.projectRoleRequest(ctx, r))
	}
	return out, nil
}

// SetRole assigns a role (host), resolving pending swaps and emitting player.role.
func (s *Service) SetRole(ctx context.Context, playerID string, role api.RoleId) (api.Player, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.Player{}, apperr.NotFound("player-not-found", "no such player")
	}
	if err := s.st.Q.SetPlayerRole(ctx, storegen.SetPlayerRoleParams{Role: string(role), ID: playerID}); err != nil {
		return api.Player{}, apperr.Wrap(err)
	}
	s.GrantAbilitiesForRole(ctx, playerID, string(role))
	// Resolve any pending request for this player.
	if reqs, rerr := s.st.Q.ListPendingRoleRequests(ctx); rerr == nil {
		for _, rq := range reqs {
			if rq.PlayerID == playerID {
				state := "denied"
				if rq.RequestedRole == string(role) {
					state = "approved"
				}
				_ = s.st.Q.ResolveRoleRequest(ctx, storegen.ResolveRoleRequestParams{State: state, ID: rq.ID})
			}
		}
	}
	row.Role = string(role)
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.role", Actor: playerID,
		Payload: api.PlayerRolePayload{Player: Summary(row), Role: role},
	})
	return ToPlayer(row, s.badges(ctx, playerID)), nil
}

// Kick releases a player's seat (host).
func (s *Service) Kick(ctx context.Context, playerID string) error {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return apperr.NotFound("player-not-found", "no such player")
	}
	_ = s.st.Q.RevokePlayerTokens(ctx, &playerID)
	if err := s.st.Q.DeletePlayer(ctx, playerID); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "player.left", Actor: playerID,
		Payload: api.PlayerLeftPayload{Player: Summary(row)},
	})
	return nil
}

// ListAbilities returns the role-granted abilities + uses left (FR-68).
func (s *Service) ListAbilities(ctx context.Context, playerID string) ([]api.AbilityGrant, error) {
	rows, err := s.st.Q.ListAbilityGrants(ctx, playerID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.AbilityGrant, 0, len(rows))
	for _, r := range rows {
		g := api.AbilityGrant{
			AbilityId: r.AbilityID, Kind: api.AbilityGrantKind(r.Kind), Name: r.Name,
			Description: strPtr(r.Description),
		}
		if r.UsesLeft != nil {
			u := int(*r.UsesLeft)
			g.UsesLeft = &u
		}
		out = append(out, g)
	}
	return out, nil
}

// GrantAbilitiesForRole grants the role's abilities to a player.
func (s *Service) GrantAbilitiesForRole(ctx context.Context, playerID, roleID string) {
	role, err := s.content.InternalRole(ctx, roleID)
	if err != nil {
		return
	}
	for _, a := range role.Abilities {
		var uses *int64
		if a.Uses > 0 {
			u := int64(a.Uses)
			uses = &u
		}
		_ = s.st.Q.GrantAbility(ctx, storegen.GrantAbilityParams{
			PlayerID: playerID, AbilityID: a.ID, Kind: a.Kind, Name: a.Name,
			Description: a.Description, UsesLeft: uses,
		})
	}
}

func (s *Service) badges(ctx context.Context, playerID string) []api.BadgeAward {
	rows, err := s.st.Q.ListBadgeAwards(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.BadgeAward, 0, len(rows))
	for _, r := range rows {
		b := api.BadgeAward{BadgeId: r.BadgeID, AwardedAt: parseTime(r.AwardedAt), RunId: r.RunID}
		if ev := jsonx.Strings(r.Evidence); len(ev) > 0 {
			b.Evidence = &ev
		}
		out = append(out, b)
	}
	return out
}

func (s *Service) bests(ctx context.Context, playerID string) []api.PersonalBest {
	rows, err := s.st.Q.ListPersonalBests(ctx, playerID)
	if err != nil {
		return nil
	}
	out := make([]api.PersonalBest, 0, len(rows))
	for _, r := range rows {
		out = append(out, api.PersonalBest{
			ModuleSlug: r.ModuleSlug, Score: float32(r.Score), AchievedAt: parseTime(r.AchievedAt), RunId: r.RunID,
		})
	}
	return out
}

func (s *Service) secrets(ctx context.Context, playerID string) []api.SecretObjective {
	// Secret objectives are objectives with secret=1 assigned to this player.
	out := []api.SecretObjective{}
	runs, err := s.st.Q.ListRuns(ctx)
	if err != nil {
		return out
	}
	for _, run := range runs {
		objs, oerr := s.st.Q.ListSecretObjectivesByPlayer(ctx, storegen.ListSecretObjectivesByPlayerParams{
			RunID: run.ID, AssigneePlayerID: &playerID,
		})
		if oerr != nil {
			continue
		}
		for _, o := range objs {
			out = append(out, api.SecretObjective{
				Id: o.ID, Title: o.Title, Description: o.Description,
				Progress: float32(o.Progress), Revealed: o.State == string(api.ObjectiveStateVerified),
			})
		}
	}
	return out
}

func (s *Service) roleAbilities(ctx context.Context, roleID string) []api.RoleAbility {
	role, err := s.content.InternalRole(ctx, roleID)
	if err != nil {
		return []api.RoleAbility{}
	}
	out := make([]api.RoleAbility, 0, len(role.Abilities))
	for _, a := range role.Abilities {
		ra := api.RoleAbility{Kind: api.RoleAbilityKind(a.Kind), Name: a.Name, Description: strPtr(a.Description)}
		if a.Uses > 0 {
			u := a.Uses
			ra.Uses = &u
		}
		out = append(out, ra)
	}
	return out
}

func (s *Service) projectRoleRequest(ctx context.Context, r storegen.RoleRequest) api.RoleRequest {
	rr := api.RoleRequest{
		Id: r.ID, PlayerId: r.PlayerID, RequestedRole: api.RoleId(r.RequestedRole),
		State: api.RoleRequestState(r.State), At: parseTime(r.At), Reason: strPtr(r.Reason),
		CurrentRole: rolePtr(r.CurrentRole),
	}
	if pl, err := s.st.Q.GetPlayer(ctx, r.PlayerID); err == nil {
		rr.DisplayName = pl.DisplayName
	}
	return rr
}

func briefingFromModule(b module.Briefing) api.Briefing {
	out := api.Briefing{Title: b.Title, Body: b.Body, RoleNotes: strPtr(b.RoleNotes)}
	if len(b.Whispers) > 0 {
		whispers := make([]api.NarratorLine, 0, len(b.Whispers))
		for _, w := range b.Whispers {
			whispers = append(whispers, api.NarratorLine{
				Id: ids.New(), Speaker: api.NarratorLineSpeakerHonkbert, Text: w,
				Tone: api.NarratorToneWarm, At: time.Now().UTC(),
			})
		}
		out.Whispers = &whispers
	}
	return out
}

func rolePtr(s *string) *api.RoleId {
	if s == nil {
		return nil
	}
	r := api.RoleId(*s)
	return &r
}

func joinLines(in []string) string {
	out := ""
	for _, l := range in {
		out += "- " + l + "\n"
	}
	return out
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
