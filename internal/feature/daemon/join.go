package daemon

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/opclient"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// JoinRequest asks the daemon to join a session.
type JoinRequest struct {
	// OperatorURL is the operator base URL; empty uses the Tunneler.
	OperatorURL string
	JoinCode    string
	DisplayName string
	// PlayerID re-attaches a held seat; defaults to the player id this
	// machine previously used on the same operator.
	PlayerID string
	// ProvisionJobID is the provisioned cluster to dispose when the session ends.
	ProvisionJobID string
}

// JoinResult describes the joined session.
type JoinResult struct {
	Session   SessionInfo
	Principal api.Principal
	ExpiresAt *time.Time
	// CredentialsError is set when cluster credentials could not be fetched;
	// the join itself still succeeded.
	CredentialsError string
}

// Join exchanges the join code for a token (stored in the OS keychain),
// records the session locally, optionally fetches role-scoped cluster
// credentials, and goes live on the session.
func (s *Sessions) Join(ctx context.Context, req JoinRequest) (JoinResult, error) {
	if s.d.Store == nil || s.d.Keychain == nil {
		return JoinResult{}, notConfigured("local store/keychain")
	}
	if req.JoinCode == "" {
		return JoinResult{}, apperr.BadRequest(apperr.CodeInvalidRequest, "join code is required")
	}
	url, stopTunnel, err := s.resolveURL(ctx, req.OperatorURL)
	if err != nil {
		return JoinResult{}, err
	}
	res, err := s.joinAt(ctx, url, req)
	if err != nil {
		if stopTunnel != nil {
			stopTunnel()
		}
		return JoinResult{}, err
	}
	a := s.attachJoined(res, url, stopTunnel)
	return JoinResult{
		Session: a.info, Principal: res.principal, ExpiresAt: res.expires,
		CredentialsError: res.credErr,
	}, nil
}

func (s *Sessions) resolveURL(ctx context.Context, given string) (string, func(), error) {
	if given != "" {
		return given, nil, nil
	}
	if s.d.Tunneler == nil {
		return "", nil, apperr.BadRequest(apperr.CodeInvalidRequest, "operator URL is required")
	}
	return s.d.Tunneler.Tunnel(ctx)
}

type joinOutcome struct {
	info      SessionInfo
	client    *opclient.Client
	principal api.Principal
	expires   *time.Time
	credErr   string
}

func (s *Sessions) joinAt(ctx context.Context, url string, req JoinRequest) (joinOutcome, error) {
	anon, err := opclient.NewClient(url, nil)
	if err != nil {
		return joinOutcome{}, apperr.BadRequest(apperr.CodeInvalidRequest, "invalid operator URL: "+err.Error())
	}
	name := req.DisplayName
	if name == "" {
		name = s.profileDisplayName(ctx)
	}
	jr := api.JoinRequest{Code: req.JoinCode}
	if name != "" {
		jr.DisplayName = &name
	}
	if pid := s.rememberedPlayer(ctx, url, req.PlayerID); pid != "" {
		jr.PlayerId = &pid
	}
	tr, err := anon.Join(ctx, jr)
	if err != nil {
		return joinOutcome{}, wrapOpErr(err)
	}
	return s.completeJoin(ctx, url, tr, name, req.ProvisionJobID)
}

// completeJoin stores the issued token in the keychain, records the session
// locally and fetches role-scoped cluster credentials. Shared by the join-code
// and OIDC login flows.
func (s *Sessions) completeJoin(ctx context.Context, url string, tr api.TokenResponse, name, provisionJobID string) (joinOutcome, error) {
	authed, err := opclient.NewClient(url, opclient.StaticToken(tr.Token))
	if err != nil {
		return joinOutcome{}, err
	}
	sess, err := authed.Session(ctx)
	if err != nil {
		return joinOutcome{}, wrapOpErr(err)
	}
	info := SessionInfo{
		SessionID: sess.Id, OperatorURL: url, DisplayName: name,
		ProvisionJobID: provisionJobID, OperatorVersion: sess.OperatorVersion,
		IsHost: tr.Principal == api.PrincipalHost,
	}
	if tr.Player != nil {
		info.PlayerID = tr.Player.Id
		info.IsHost = info.IsHost || tr.Player.IsHost
	}
	if err := s.d.Keychain.Set(tokenKey(info.SessionID), tr.Token); err != nil {
		return joinOutcome{}, fmt.Errorf("store session token: %w", err)
	}
	if err := s.recordSession(ctx, info); err != nil {
		return joinOutcome{}, err
	}
	out := joinOutcome{info: info, client: authed, principal: tr.Principal, expires: tr.ExpiresAt}
	if s.d.Credentials != nil {
		path, cerr := s.d.Credentials.FetchCredentials(ctx, authed, info)
		if cerr != nil {
			out.credErr = cerr.Error()
		} else if path != "" {
			info.KubeconfigPath = path
			out.info = info
			_ = s.d.Store.Q.SetLocalSessionKubeconfig(ctx, localgen.SetLocalSessionKubeconfigParams{
				KubeconfigPath: path, LastSeenAt: now(), SessionID: info.SessionID})
		}
	}
	return out, nil
}

func (s *Sessions) attachJoined(res joinOutcome, url string, stopTunnel func()) *attached {
	client, _ := s.sessionClient(url, res.info.SessionID)
	var exp time.Time
	if res.expires != nil {
		exp = *res.expires
	}
	return s.attach(res.info, client, exp, stopTunnel)
}

// recordSession upserts the local_sessions row and its runtime columns.
func (s *Sessions) recordSession(ctx context.Context, info SessionInfo) error {
	ts := now()
	joined := ts
	if prev, err := s.d.Store.Q.GetLocalSession(ctx, info.SessionID); err == nil {
		joined = prev.JoinedAt
	}
	if _, err := s.d.Store.Q.UpsertLocalSession(ctx, localgen.UpsertLocalSessionParams{
		SessionID: info.SessionID, Name: info.DisplayName, OperatorUrl: info.OperatorURL,
		PlayerID: info.PlayerID, JoinedAt: joined, LastSeenAt: ts,
	}); err != nil {
		return err
	}
	return s.d.Store.Q.SetLocalSessionRuntime(ctx, localgen.SetLocalSessionRuntimeParams{
		KubeconfigPath: info.KubeconfigPath, ProvisionJobID: info.ProvisionJobID,
		DisplayName: info.DisplayName, IsHost: b2i(info.IsHost), LastSeenAt: ts, SessionID: info.SessionID,
	})
}

// rememberedPlayer picks the explicit player id, else the one last used on
// this operator (seat re-attachment, FR-77).
func (s *Sessions) rememberedPlayer(ctx context.Context, url, explicit string) string {
	if explicit != "" {
		return explicit
	}
	rows, err := s.d.Store.Q.ListLocalSessions(ctx)
	if err != nil {
		return ""
	}
	for _, r := range rows {
		if r.OperatorUrl == url && r.PlayerID != "" {
			return r.PlayerID
		}
	}
	return ""
}

func (s *Sessions) profileDisplayName(ctx context.Context) string {
	p, err := s.loadProfile(ctx)
	if err != nil || p.DisplayName == nil {
		return ""
	}
	return *p.DisplayName
}

// wrapOpErr turns operator API errors into apperr so /local callers see the
// operator's code/status unchanged.
func wrapOpErr(err error) error {
	var oe *opclient.Error
	if errors.As(err, &oe) {
		return apperr.New(oe.Status, oe.Code, oe.Message)
	}
	return err
}

func b2i(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
