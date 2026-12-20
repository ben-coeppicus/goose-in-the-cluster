// Package metrics defines the pluggable collector interface for anonymous
// usage metrics (FR-52). Metrics are anonymous only — no personal identifiers —
// and the destination is runtime-pluggable. The operator queues points and a
// collector drains them.
package metrics

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// Point is one anonymous metric. Fields carry only slugs, enums, durations and
// counts — never personal identifiers.
type Point struct {
	Name       string         `json:"name"`
	At         time.Time      `json:"at"`
	SessionRef string         `json:"sessionRef,omitempty"`
	Fields     map[string]any `json:"fields,omitempty"`
}

// Collector drains queued points to a destination.
type Collector interface {
	Name() string
	Send(ctx context.Context, points []Point) error
}

// Noop is the default collector: it discards points (consent=no or no destination).
type Noop struct{}

func (Noop) Name() string                        { return "noop" }
func (Noop) Send(context.Context, []Point) error { return nil }

// HTTP posts batches to a reference ingest endpoint.
type HTTP struct {
	Endpoint string
	Key      string
	Client   *http.Client
}

func (h HTTP) Name() string { return "http" }

func (h HTTP) Send(ctx context.Context, points []Point) error {
	if h.Endpoint == "" {
		return fmt.Errorf("metrics: no endpoint configured")
	}
	body, err := json.Marshal(map[string]any{"events": points})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, h.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if h.Key != "" {
		req.Header.Set("X-Goose-Collector-Key", h.Key)
	}
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("metrics: ingest returned %d", resp.StatusCode)
	}
	return nil
}
