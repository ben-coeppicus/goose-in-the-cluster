package opclient

import (
	"context"
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func jsonAccept(_ context.Context, req *http.Request) error {
	req.Header.Set("Accept", "application/json")
	return nil
}

// AuthConfig fetches the operator's public auth configuration (GET /auth/config).
func (c *Client) AuthConfig(ctx context.Context) (api.AuthConfig, error) {
	r, err := c.api.GetAuthConfigWithResponse(ctx)
	if err != nil {
		return api.AuthConfig{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.AuthConfig{}, err
	}
	if r.JSON200 == nil {
		return api.AuthConfig{}, errNoBody
	}
	return *r.JSON200, nil
}

// OIDCLoginURL starts the OIDC flow (GET /auth/oidc/login) and returns the
// provider authorization URL. redirectURI is an http loopback URL the provider
// should return to; empty uses the operator's own callback.
func (c *Client) OIDCLoginURL(ctx context.Context, redirectURI string) (string, error) {
	r, err := c.api.OidcLoginWithResponse(ctx, &api.OidcLoginParams{RedirectUri: ptr.OrNil(redirectURI)}, jsonAccept)
	if err != nil {
		return "", err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return "", err
	}
	if r.JSON200 == nil || r.JSON200.AuthorizationUrl == "" {
		return "", errNoBody
	}
	return r.JSON200.AuthorizationUrl, nil
}

// OIDCCallback completes the flow (GET /auth/oidc/callback), exchanging the
// provider's code+state for a player token. redirectURI must match the one
// given to OIDCLoginURL.
func (c *Client) OIDCCallback(ctx context.Context, code, state, redirectURI string) (api.TokenResponse, error) {
	r, err := c.api.OidcCallbackWithResponse(ctx, &api.OidcCallbackParams{Code: code, State: state, RedirectUri: ptr.OrNil(redirectURI)},
		jsonAccept)
	if err != nil {
		return api.TokenResponse{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.TokenResponse{}, err
	}
	if r.JSON200 == nil {
		return api.TokenResponse{}, errNoBody
	}
	return *r.JSON200, nil
}
