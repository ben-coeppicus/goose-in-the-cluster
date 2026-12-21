package hetzner

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
)

// apiBase is the Hetzner Cloud API root; tests point it at an httptest server.
var apiBase = "https://api.hetzner.cloud/v1"

var (
	_ engine.TokenValidator = Provider{}
	_ engine.TokenGuide     = Provider{}
)

// ValidateToken makes one cheap authenticated read (list servers, one item).
// 401 means the token is invalid; 403 means it lacks permissions.
func (Provider) ValidateToken(ctx context.Context, token string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiBase+"/servers?per_page=1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("reach Hetzner Cloud API: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return fmt.Errorf("%w: Hetzner reports the token is invalid (401)", engine.ErrTokenRejected)
	case resp.StatusCode == http.StatusForbidden:
		return fmt.Errorf("%w: the token lacks permission (403); it needs Read & Write", engine.ErrTokenRejected)
	case resp.StatusCode >= 300:
		return fmt.Errorf("the Hetzner Cloud API answered %s", resp.Status)
	}
	return nil
}

// TokenGuidance explains how to create a suitable Hetzner token.
func (Provider) TokenGuidance() string {
	return "Create a token in the Hetzner Cloud Console: choose (or create) a project, " +
		"then Security > API tokens > Generate API token with permission \"Read & Write\". " +
		"Use a project dedicated to goose so disposal stays contained. " +
		"Then run: echo $TOKEN | goose config set-token hetzner"
}
