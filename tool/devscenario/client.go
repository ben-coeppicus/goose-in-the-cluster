package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is a tiny typed-by-hand client for the handful of operator endpoints
// the scenarios need. It speaks plain JSON over /api/v1, like the integration
// tests, so the tool has no dependency on the daemon or the CLI.
type Client struct {
	Base    string // operator base URL, e.g. http://127.0.0.1:8080
	HostKey string
	HTTP    *http.Client

	host string // cached host token
}

// do issues a request under /api/v1 and decodes the JSON response into out
// (when non-nil and the status is 2xx). It returns the HTTP status.
func (c *Client) do(ctx context.Context, method, path, token string, in, out any) (int, error) {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return 0, err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.Base, "/")+"/api/v1"+path, body)
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 60 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode/100 == 2 && out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return resp.StatusCode, fmt.Errorf("%s %s: decode: %w", method, path, err)
		}
	}
	if resp.StatusCode/100 != 2 {
		return resp.StatusCode, fmt.Errorf("%s %s -> %d: %s", method, path, resp.StatusCode, strings.TrimSpace(string(data)))
	}
	return resp.StatusCode, nil
}

// hostToken authenticates with the host key (cached).
func (c *Client) hostToken(ctx context.Context) (string, error) {
	if c.host != "" {
		return c.host, nil
	}
	var tr struct {
		Token string `json:"token"`
	}
	if _, err := c.do(ctx, "POST", "/auth/host", "", map[string]string{"hostKey": c.HostKey}, &tr); err != nil {
		return "", fmt.Errorf("host login (is the operator up and --host-key right?): %w", err)
	}
	if tr.Token == "" {
		return "", errors.New("host login returned no token")
	}
	c.host = tr.Token
	return c.host, nil
}

// host runs a request with the host token.
func (c *Client) hostDo(ctx context.Context, method, path string, in, out any) (int, error) {
	tok, err := c.hostToken(ctx)
	if err != nil {
		return 0, err
	}
	return c.do(ctx, method, path, tok, in, out)
}
