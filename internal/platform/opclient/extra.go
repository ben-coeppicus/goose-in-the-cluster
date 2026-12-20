package opclient

import (
	"context"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Check maps a non-2xx status and body to *Error (nil for 2xx). It lets
// callers using Client.API() directly share the uniform error mapping.
func Check(status int, body []byte) error { return check(status, body) }

// HostLogin exchanges the host key for a host token (POST /auth/host).
func (c *Client) HostLogin(ctx context.Context, hostKey string) (api.TokenResponse, error) {
	r, err := c.api.AuthenticateHostWithResponse(ctx, api.HostAuthRequest{HostKey: hostKey})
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

// EndSession ends the session (POST /session/end, host only).
func (c *Client) EndSession(ctx context.Context) (api.SessionEndResult, error) {
	r, err := c.api.EndSessionWithResponse(ctx)
	if err != nil {
		return api.SessionEndResult{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.SessionEndResult{}, err
	}
	if r.JSON202 == nil {
		return api.SessionEndResult{}, errNoBody
	}
	return *r.JSON202, nil
}
