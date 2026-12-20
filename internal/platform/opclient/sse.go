package opclient

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Message is one parsed SSE frame. Data is the raw JSON event envelope.
type Message struct {
	ID    string
	Event string
	Data  []byte
}

// ConnState is the stream connection state reported to a state hook.
type ConnState string

// Stream connection states.
const (
	StateConnected    ConnState = "connected"
	StateReconnecting ConnState = "reconnecting"
)

type subConfig struct {
	minBackoff, maxBackoff time.Duration
	topics                 []string
	hook                   func(ConnState)
}

// SubOption customises SubscribeEvents.
type SubOption func(*subConfig)

// WithBackoff sets the reconnect backoff bounds.
func WithBackoff(min, max time.Duration) SubOption {
	return func(c *subConfig) { c.minBackoff, c.maxBackoff = min, max }
}

// WithTopics filters the stream server-side (comma-joined ?topics=).
func WithTopics(topics ...string) SubOption { return func(c *subConfig) { c.topics = topics } }

// WithStateHook is called on every connect and disconnect.
func WithStateHook(h func(ConnState)) SubOption { return func(c *subConfig) { c.hook = h } }

// SubscribeEvents streams /events, calling handler for each message. It
// resumes with Last-Event-ID (tracking the newest id seen) and reconnects with
// exponential backoff until ctx ends. It returns nil when ctx is cancelled and
// a *Error for terminal API failures (e.g. 401 expired token, 404/410 ended
// session) so the caller can refresh or stop.
func (c *Client) SubscribeEvents(ctx context.Context, lastEventID string, handler func(Message), opts ...SubOption) error {
	cfg := subConfig{minBackoff: 500 * time.Millisecond, maxBackoff: 15 * time.Second}
	for _, o := range opts {
		o(&cfg)
	}
	last, backoff := lastEventID, cfg.minBackoff
	for {
		err := c.streamOnce(ctx, &last, handler, func() {
			backoff = cfg.minBackoff
			if cfg.hook != nil {
				cfg.hook(StateConnected)
			}
		}, cfg.topics)
		if ctx.Err() != nil {
			return nil
		}
		var apiErr *Error
		if errors.As(err, &apiErr) && apiErr.Status >= 400 && apiErr.Status < 500 && apiErr.Status != http.StatusTooManyRequests {
			return apiErr
		}
		if cfg.hook != nil {
			cfg.hook(StateReconnecting)
		}
		wait := backoff/2 + rand.N(backoff/2+1) // jitter in [b/2, b]
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(wait):
		}
		if backoff *= 2; backoff > cfg.maxBackoff {
			backoff = cfg.maxBackoff
		}
	}
}

// streamOnce opens one connection and pumps frames until it drops.
func (c *Client) streamOnce(ctx context.Context, last *string, handler func(Message), onOpen func(), topics []string) error {
	u := c.baseURL + APIPrefix + "/events"
	if len(topics) > 0 {
		u += "?topics=" + url.QueryEscape(strings.Join(topics, ","))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Cache-Control", "no-cache")
	if *last != "" {
		req.Header.Set("Last-Event-ID", *last)
	}
	if err := c.authorize(ctx, req); err != nil {
		return err
	}
	resp, err := c.stream.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return errorFromBody(resp.StatusCode, body)
	}
	onOpen()
	return readFrames(resp.Body, func(m Message) {
		if m.ID != "" {
			*last = m.ID
		}
		handler(m)
	})
}

// readFrames parses the SSE wire format (id/event/data/comment lines, blank
// line terminates a frame) and returns when the stream ends.
func readFrames(r io.Reader, emit func(Message)) error {
	br := bufio.NewReaderSize(r, 64*1024)
	var m Message
	var data []string
	flush := func() {
		if len(data) > 0 || m.Event != "" {
			m.Data = []byte(strings.Join(data, "\n"))
			emit(m)
		}
		m, data = Message{ID: m.ID}, nil // id persists across frames per the SSE spec
	}
	for {
		line, err := br.ReadString('\n')
		if line != "" {
			line = strings.TrimRight(line, "\r\n")
			switch {
			case line == "":
				flush()
			case strings.HasPrefix(line, ":"):
			default:
				field, val, _ := strings.Cut(line, ":")
				val = strings.TrimPrefix(val, " ")
				switch field {
				case "id":
					m.ID = val
				case "event":
					m.Event = val
				case "data":
					data = append(data, val)
				}
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("stream closed: %w", io.EOF)
			}
			return err
		}
	}
}
