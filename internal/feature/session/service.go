// Package session owns the session singleton — the operator IS the session
// (FR-75). It holds settings, the rules mode, host transfer, join-code rotation
// and end/dispose. Phase mirrors the active run while one is running.
package session

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/auth"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service manages the session singleton.
type Service struct {
	st   *store.Store
	bus  *events.Bus
	auth *auth.Service
}

// New builds the session service.
func New(st *store.Store, bus *events.Bus, authSvc *auth.Service) *Service {
	return &Service{st: st, bus: bus, auth: authSvc}
}

// Get returns the session, hiding the join code from read-only principals.
func (s *Service) Get(ctx context.Context, p httpx.Principal) (api.Session, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.Session{}, apperr.Wrap(err)
	}
	count, _ := s.st.Q.CountPlayers(ctx)
	sess := project(row, int(count))
	if p.Kind == api.PrincipalView || p.Kind == api.PrincipalInstructor || p.Kind == "" {
		sess.JoinCode = nil
	}
	return sess, nil
}

// Update applies host settings changes.
func (s *Service) Update(ctx context.Context, patch api.SessionPatch) (api.Session, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.Session{}, apperr.Wrap(err)
	}
	name, lang, rules := row.Name, row.Language, row.RulesMode
	allow := row.AllowSpectators != 0
	if patch.Name != nil {
		name = *patch.Name
	}
	if patch.Language != nil {
		lang = *patch.Language
	}
	if patch.RulesMode != nil {
		rules = string(*patch.RulesMode)
	}
	if patch.AllowSpectators != nil {
		allow = *patch.AllowSpectators
	}
	allowInt := int64(0)
	if allow {
		allowInt = 1
	}
	updated, err := s.st.Q.UpdateSessionSettings(ctx, storegen.UpdateSessionSettingsParams{
		Name: name, Language: lang, AllowSpectators: allowInt, RulesMode: rules, ID: row.ID,
	})
	if err != nil {
		return api.Session{}, apperr.Wrap(err)
	}
	count, _ := s.st.Q.CountPlayers(ctx)
	return project(updated, int(count)), nil
}

// End ends the session (host). Provisioned clusters are disposed; BYO clusters
// stay (FR-78). Progression is exported by clients before teardown (FR-84).
func (s *Service) End(ctx context.Context) (api.SessionEndResult, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.SessionEndResult{}, apperr.Wrap(err)
	}
	if row.Phase == string(api.SessionPhaseEnded) {
		return api.SessionEndResult{}, apperr.Conflict(apperr.CodeConflict, "session already ended")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	if err := s.st.Q.EndSession(ctx, storegen.EndSessionParams{EndedAt: &now, ID: row.ID}); err != nil {
		return api.SessionEndResult{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "session.ended", Actor: "system",
		Payload: api.SessionEndedPayload{Reason: "host ended the session"},
	})
	return api.SessionEndResult{
		State:          api.Ending,
		DisposeCluster: row.ClusterPath == string(api.Provisioned),
	}, nil
}

// TransferHost hands host to another player and returns their new host token.
func (s *Service) TransferHost(ctx context.Context, req api.HostTransferRequest) (api.TokenResponse, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	pl, err := s.st.Q.GetPlayer(ctx, req.PlayerId)
	if err != nil {
		return api.TokenResponse{}, apperr.NotFound("player-not-found", "no such player")
	}
	// Demote the previous host seat, promote the new one.
	if row.HostPlayerID != nil {
		_ = s.st.Q.SetPlayerHost(ctx, storegen.SetPlayerHostParams{IsHost: 0, ID: *row.HostPlayerID})
	}
	if err := s.st.Q.SetPlayerHost(ctx, storegen.SetPlayerHostParams{IsHost: 1, ID: pl.ID}); err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	if err := s.st.Q.SetSessionHost(ctx, storegen.SetSessionHostParams{HostPlayerID: &pl.ID, ID: row.ID}); err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}
	return s.auth.IssueHostTokenForPlayer(ctx, pl.ID)
}

// RotateJoinCode rotates a leaked join code; existing tokens keep working.
func (s *Service) RotateJoinCode(ctx context.Context, operatorURL string) (api.JoinCodeResult, error) {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return api.JoinCodeResult{}, apperr.Wrap(err)
	}
	code, err := auth.NewJoinCode()
	if err != nil {
		return api.JoinCodeResult{}, apperr.Wrap(err)
	}
	if err := s.st.Q.RotateJoinCode(ctx, storegen.RotateJoinCodeParams{JoinCode: code, ID: row.ID}); err != nil {
		return api.JoinCodeResult{}, apperr.Wrap(err)
	}
	return api.JoinCodeResult{JoinCode: code, JoinLink: operatorURL + "#code=" + code}, nil
}

// SetPhase updates the session phase and emits session.phase (used by the run
// engine to mirror the active run).
func (s *Service) SetPhase(ctx context.Context, phase api.SessionPhase) error {
	row, err := s.st.Q.GetSession(ctx)
	if err != nil {
		return apperr.Wrap(err)
	}
	if err := s.st.Q.SetSessionPhase(ctx, storegen.SetSessionPhaseParams{Phase: string(phase), ID: row.ID}); err != nil {
		return apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "session.phase", Actor: "system",
		Payload: api.SessionPhasePayload{Phase: phase},
	})
	return nil
}

func project(row storegen.Session, playerCount int) api.Session {
	sess := api.Session{
		Id:              row.ID,
		Phase:           api.SessionPhase(row.Phase),
		ClusterPath:     api.ClusterPath(row.ClusterPath),
		Hardening:       api.HardeningLevel(row.Hardening),
		CreatedAt:       parseTime(row.CreatedAt),
		MetricsConsent:  api.MetricsChoice(row.MetricsConsent),
		OperatorVersion: row.OperatorVersion,
		PlayerCount:     playerCount,
		ActiveRunId:     row.ActiveRunID,
		Settings: api.SessionSettings{
			Name:            &row.Name,
			Language:        &row.Language,
			RulesMode:       ptrRules(api.RulesMode(row.RulesMode)),
			AllowSpectators: boolPtr(row.AllowSpectators != 0),
		},
	}
	joinCode := row.JoinCode
	sess.JoinCode = &joinCode
	return sess
}

func ptrRules(r api.RulesMode) *api.RulesMode { return &r }
func boolPtr(b bool) *bool                    { return &b }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
