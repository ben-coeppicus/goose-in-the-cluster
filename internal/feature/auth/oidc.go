package auth

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/players"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Service) oidcProvider(ctx context.Context) (*oidc.Provider, error) {
	s.providerOnce.Do(func() {
		if s.oidcCfg.Issuer == "" {
			s.providerErr = apperr.New(http.StatusNotFound, apperr.CodeNotConfigured, "OIDC is not configured")
			return
		}
		p, err := oidc.NewProvider(ctx, s.oidcCfg.Issuer)
		if err != nil {
			s.providerErr = apperr.Wrap(fmt.Errorf("oidc discovery: %w", err))
			return
		}
		s.provider = p
	})
	return s.provider, s.providerErr
}

func (s *Service) oauthConfig(ctx context.Context, redirectURL string) (*oauth2.Config, *oidc.Provider, error) {
	p, err := s.oidcProvider(ctx)
	if err != nil {
		return nil, nil, err
	}
	if redirectURL == "" {
		redirectURL = s.oidcCfg.RedirectURL
	}
	return &oauth2.Config{
		ClientID:     s.oidcCfg.ClientID,
		ClientSecret: s.oidcSecret,
		Endpoint:     p.Endpoint(),
		RedirectURL:  redirectURL,
		Scopes:       []string{oidc.ScopeOpenID, "profile", "email"},
	}, p, nil
}

// LoginURL starts the OIDC flow, returning the authorization URL and persisting
// the CSRF state/nonce.
func (s *Service) LoginURL(ctx context.Context, redirectURL string) (string, error) {
	cfg, _, err := s.oauthConfig(ctx, redirectURL)
	if err != nil {
		return "", err
	}
	state, err := newState()
	if err != nil {
		return "", apperr.Wrap(err)
	}
	nonce, err := newState()
	if err != nil {
		return "", apperr.Wrap(err)
	}
	if err := s.st.Q.CreateOIDCState(ctx, storegen.CreateOIDCStateParams{
		State: state, Nonce: nonce, CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return "", apperr.Wrap(err)
	}
	return cfg.AuthCodeURL(state, oidc.Nonce(nonce)), nil
}

// Callback completes the OIDC flow and seats the player by subject.
func (s *Service) Callback(ctx context.Context, code, state, redirectURL string) (api.TokenResponse, error) {
	st, err := s.st.Q.GetOIDCState(ctx, state)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("invalid or expired OIDC state")
	}
	_ = s.st.Q.DeleteOIDCState(ctx, state)
	cfg, provider, err := s.oauthConfig(ctx, redirectURL)
	if err != nil {
		return api.TokenResponse{}, err
	}
	oauthToken, err := cfg.Exchange(ctx, code)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC code exchange failed")
	}
	rawID, ok := oauthToken.Extra("id_token").(string)
	if !ok {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC response missing id_token")
	}
	verifier := provider.Verifier(&oidc.Config{ClientID: s.oidcCfg.ClientID})
	idToken, err := verifier.Verify(ctx, rawID)
	if err != nil {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC id_token verification failed")
	}
	if idToken.Nonce != st.Nonce {
		return api.TokenResponse{}, apperr.Unauthorized("OIDC nonce mismatch")
	}
	var claims struct {
		Sub  string `json:"sub"`
		Name string `json:"name"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return api.TokenResponse{}, apperr.Wrap(err)
	}

	pl, err := s.st.Q.GetPlayerByOIDCSub(ctx, &claims.Sub)
	if err != nil {
		if pl, err = s.createPlayer(ctx, claims.Name, claims.Sub); err != nil {
			return api.TokenResponse{}, err
		}
		s.emitJoined(ctx, pl)
	} else {
		now := time.Now().UTC().Format(time.RFC3339)
		_ = s.st.Q.SetPlayerConnection(ctx, storegen.SetPlayerConnectionParams{
			Connection: "online", LastSeenAt: now, ID: pl.ID,
		})
	}
	token, exp, err := s.issue(ctx, api.PrincipalPlayer, &pl.ID, "", nil)
	if err != nil {
		return api.TokenResponse{}, err
	}
	return api.TokenResponse{
		Token: token, Principal: api.PrincipalPlayer,
		Player: ptrPlayer(players.ToPlayer(pl, s.badges(ctx, pl.ID))), ExpiresAt: exp,
	}, nil
}
