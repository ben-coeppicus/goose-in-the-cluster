package auth

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newService(t *testing.T) (*Service, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	return New(st, bus, config.OIDCConfig{}, ""), context.Background()
}

func TestHostAuth(t *testing.T) {
	s, ctx := newService(t)
	if _, err := s.Host(ctx, api.HostAuthRequest{HostKey: "wrong"}); err == nil {
		t.Fatal("expected invalid host key rejection")
	}
	resp, err := s.Host(ctx, api.HostAuthRequest{HostKey: "hostkey"})
	if err != nil {
		t.Fatalf("host: %v", err)
	}
	if resp.Principal != api.PrincipalHost || resp.Token == "" {
		t.Fatalf("bad host response: %+v", resp)
	}
	p, err := s.Authenticate(ctx, resp.Token)
	if err != nil || !p.IsHost() {
		t.Fatalf("authenticate host: %v %+v", err, p)
	}
}

func TestJoinAndReattach(t *testing.T) {
	s, ctx := newService(t)
	if _, err := s.Join(ctx, api.JoinRequest{Code: "bad"}); err == nil {
		t.Fatal("expected invalid join code rejection")
	}
	name := "Honkbert"
	resp, err := s.Join(ctx, api.JoinRequest{Code: "JOINCODE", DisplayName: &name})
	if err != nil {
		t.Fatalf("join: %v", err)
	}
	if resp.Player == nil || resp.Player.DisplayName != name {
		t.Fatalf("bad player: %+v", resp.Player)
	}
	pid := resp.Player.Id

	// Re-attach the held seat with the remembered playerId.
	resp2, err := s.Join(ctx, api.JoinRequest{Code: "JOINCODE", PlayerId: &pid})
	if err != nil {
		t.Fatalf("reattach: %v", err)
	}
	if resp2.Player.Id != pid {
		t.Fatalf("reattach created new seat: %s != %s", resp2.Player.Id, pid)
	}

	p, err := s.Authenticate(ctx, resp2.Token)
	if err != nil || p.PlayerID != pid {
		t.Fatalf("authenticate player: %v %+v", err, p)
	}
}

func TestRefreshAndRevoke(t *testing.T) {
	s, ctx := newService(t)
	resp, _ := s.Host(ctx, api.HostAuthRequest{HostKey: "hostkey"})
	p, _ := s.Authenticate(ctx, resp.Token)

	rotated, err := s.Refresh(ctx, p.TokenHash)
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	if rotated.Token == resp.Token {
		t.Fatal("refresh must rotate the token")
	}
	// Old token no longer authenticates.
	if _, err := s.Authenticate(ctx, resp.Token); err == nil {
		t.Fatal("old token should be revoked after refresh")
	}
	// New token works, then revoke it.
	p2, err := s.Authenticate(ctx, rotated.Token)
	if err != nil {
		t.Fatalf("new token: %v", err)
	}
	if err := s.Revoke(ctx, p2.TokenHash); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := s.Authenticate(ctx, rotated.Token); err == nil {
		t.Fatal("revoked token should not authenticate")
	}
}

func TestViewToken(t *testing.T) {
	s, ctx := newService(t)
	kind := api.ViewTokenRequestPrincipalInstructor
	resp, err := s.CreateViewToken(ctx, api.ViewTokenRequest{Principal: &kind})
	if err != nil {
		t.Fatalf("view token: %v", err)
	}
	p, err := s.Authenticate(ctx, resp.Token)
	if err != nil || p.Kind != api.PrincipalInstructor {
		t.Fatalf("instructor principal: %v %+v", err, p)
	}
	if !p.CanView() {
		t.Fatal("instructor should be read-only")
	}
}

func TestConfigLocalMode(t *testing.T) {
	s, ctx := newService(t)
	cfg, err := s.Config(ctx)
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if cfg.IdentityMode != api.IdentityModeLocal || cfg.Oidc != nil {
		t.Fatalf("expected local mode, got %+v", cfg)
	}
}

func TestAuthenticateRejectsGarbage(t *testing.T) {
	s, ctx := newService(t)
	if _, err := s.Authenticate(ctx, "not-a-token"); err == nil {
		t.Fatal("expected rejection of unknown token")
	}
}
