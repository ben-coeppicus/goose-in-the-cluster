// Package opclient is the authenticated wrapper over the generated pkg/api
// client used by the player-side daemon and CLI to talk to a goose-operator:
// bearer injection, sane timeouts, API error-envelope mapping, and the SSE
// event stream with Last-Event-ID resume.
package opclient

import (
	"context"
	"net/http"
	"strings"
	"time"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// APIPrefix is the operator's API base path.
const APIPrefix = "/api/v1"

// DefaultTimeout bounds ordinary (non-streaming) requests.
const DefaultTimeout = 30 * time.Second

// TokenSource yields the bearer token for each request. Returning an empty
// token sends the request unauthenticated (e.g. /auth/join).
type TokenSource interface {
	Token(ctx context.Context) (string, error)
}

// TokenFunc adapts a function to TokenSource.
type TokenFunc func(ctx context.Context) (string, error)

// Token implements TokenSource.
func (f TokenFunc) Token(ctx context.Context) (string, error) { return f(ctx) }

// StaticToken is a TokenSource with a fixed value.
type StaticToken string

// Token implements TokenSource.
func (s StaticToken) Token(context.Context) (string, error) { return string(s), nil }

// Client talks to one operator.
type Client struct {
	baseURL string
	tokens  TokenSource
	http    *http.Client // bounded requests
	stream  *http.Client // SSE: no overall timeout
	api     *api.ClientWithResponses
}

// Option customises a Client.
type Option func(*Client)

// WithHTTPClient replaces the bounded-request HTTP client (tests).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) { c.http = h } }

// WithStreamClient replaces the SSE HTTP client (tests).
func WithStreamClient(h *http.Client) Option { return func(c *Client) { c.stream = h } }

// NewClient builds a client for the operator at baseURL (scheme://host:port,
// without /api/v1). tokens may be nil for unauthenticated calls.
func NewClient(baseURL string, tokens TokenSource, opts ...Option) (*Client, error) {
	c := &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		tokens:  tokens,
		http:    &http.Client{Timeout: DefaultTimeout},
		stream:  &http.Client{Transport: &http.Transport{ResponseHeaderTimeout: DefaultTimeout, Proxy: http.ProxyFromEnvironment}},
	}
	for _, o := range opts {
		o(c)
	}
	ac, err := api.NewClientWithResponses(c.baseURL+APIPrefix,
		api.WithHTTPClient(c.http), api.WithRequestEditorFn(c.authorize))
	if err != nil {
		return nil, err
	}
	c.api = ac
	return c, nil
}

// BaseURL returns the operator base URL (no /api/v1).
func (c *Client) BaseURL() string { return c.baseURL }

// API exposes the underlying generated client for calls without a helper.
func (c *Client) API() *api.ClientWithResponses { return c.api }

// authorize injects the bearer token.
func (c *Client) authorize(ctx context.Context, req *http.Request) error {
	if c.tokens == nil {
		return nil
	}
	tok, err := c.tokens.Token(ctx)
	if err != nil {
		return err
	}
	if tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return nil
}
