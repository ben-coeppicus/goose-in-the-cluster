package opclient

import (
	"context"
	"errors"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

var errNoBody = errors.New("operator returned an empty or non-JSON body")

// Join exchanges a join code for a player token (POST /auth/join).
func (c *Client) Join(ctx context.Context, req api.JoinRequest) (api.TokenResponse, error) {
	r, err := c.api.JoinSessionWithResponse(ctx, req)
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

// Refresh rotates the presented bearer token (POST /auth/refresh).
func (c *Client) Refresh(ctx context.Context) (api.TokenResponse, error) {
	r, err := c.api.RefreshTokenWithResponse(ctx)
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

// Session fetches the current session (GET /session).
func (c *Client) Session(ctx context.Context) (api.Session, error) {
	r, err := c.api.GetSessionWithResponse(ctx, &api.GetSessionParams{})
	if err != nil {
		return api.Session{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.Session{}, err
	}
	if r.JSON200 == nil {
		return api.Session{}, errNoBody
	}
	return *r.JSON200, nil
}

// Progression fetches my career/badges/personal bests (GET /players/me/career).
func (c *Client) Progression(ctx context.Context) (api.ProgressionExport, error) {
	r, err := c.api.ExportMyProgressionWithResponse(ctx)
	if err != nil {
		return api.ProgressionExport{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.ProgressionExport{}, err
	}
	if r.JSON200 == nil {
		return api.ProgressionExport{}, errNoBody
	}
	return *r.JSON200, nil
}

// MyExport fetches everything the operator holds about me (GET /players/me/export).
func (c *Client) MyExport(ctx context.Context) (api.PlayerExport, error) {
	r, err := c.api.ExportMyDataWithResponse(ctx)
	if err != nil {
		return api.PlayerExport{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.PlayerExport{}, err
	}
	if r.JSON200 == nil {
		return api.PlayerExport{}, errNoBody
	}
	return *r.JSON200, nil
}

// TransferHost hands the host role to another player (POST /session/host).
func (c *Client) TransferHost(ctx context.Context, playerID api.ULID) (api.TokenResponse, error) {
	r, err := c.api.TransferHostWithResponse(ctx, api.HostTransferRequest{PlayerId: playerID})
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

// RotateJoinCode rotates the session join code (POST /session/join-code/rotate).
func (c *Client) RotateJoinCode(ctx context.Context) (api.JoinCodeResult, error) {
	r, err := c.api.RotateJoinCodeWithResponse(ctx)
	if err != nil {
		return api.JoinCodeResult{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.JoinCodeResult{}, err
	}
	if r.JSON200 == nil {
		return api.JoinCodeResult{}, errNoBody
	}
	return *r.JSON200, nil
}

// IssueCredentials submits a PEM CSR for role-scoped cluster credentials
// (POST /cluster/credentials).
func (c *Client) IssueCredentials(ctx context.Context, csrPEM string) (api.ClusterCredentials, error) {
	r, err := c.api.IssueClusterCredentialsWithResponse(ctx, api.ClusterCredentialsRequest{Csr: csrPEM})
	if err != nil {
		return api.ClusterCredentials{}, err
	}
	if err := check(r.StatusCode(), r.Body); err != nil {
		return api.ClusterCredentials{}, err
	}
	if r.JSON200 == nil {
		return api.ClusterCredentials{}, errNoBody
	}
	return *r.JSON200, nil
}
