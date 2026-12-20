// Package events is the operator's event backbone. Every game event is
// appended to the durable log (the events table) and fanned out to live SSE
// subscribers. The same log powers Last-Event-ID resume, the replay trail
// (FR-32) and attribution. Visibility (public/role/player) is enforced per
// principal so nothing secret leaks to the read-only stage (FR-69).
package events

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// Event is the internal representation of the API Event envelope. Payload is
// raw JSON carrying the discriminated union; Actor is internal-only (it feeds
// the replay trail, not the SSE envelope).
type Event struct {
	ID         string          `json:"id"`
	Type       string          `json:"type"`
	Time       time.Time       `json:"time"`
	RunID      string          `json:"runId,omitempty"`
	Visibility string          `json:"visibility"`
	RoleID     string          `json:"roleId,omitempty"`
	PlayerID   string          `json:"playerId,omitempty"`
	Actor      string          `json:"-"`
	Payload    json.RawMessage `json:"payload"`
}

// Input describes an event to publish. Payload is a typed payload struct; the
// bus injects the `type` discriminator so callers need not set it.
type Input struct {
	Type       string
	RunID      string
	Visibility string // public | role | player (defaults to public)
	RoleID     string
	PlayerID   string
	Actor      string // player ULID | "goose" | "system" (defaults to system)
	Payload    any
}

// Bus persists events and fans them out to subscribers.
type Bus struct {
	st   *store.Store
	mu   sync.Mutex
	subs map[*subscriber]struct{}
}

type subscriber struct {
	ch        chan Event
	principal httpx.Principal
	topics    []string
}

// NewBus builds a Bus backed by the store.
func NewBus(st *store.Store) *Bus {
	return &Bus{st: st, subs: make(map[*subscriber]struct{})}
}

// Publish appends an event to the log and delivers it to matching subscribers.
// It returns the persisted event (with its generated ULID and timestamp).
func (b *Bus) Publish(ctx context.Context, in Input) (Event, error) {
	if in.Visibility == "" {
		in.Visibility = "public"
	}
	if in.Actor == "" {
		in.Actor = "system"
	}
	payload, err := payloadJSON(in.Payload, in.Type)
	if err != nil {
		return Event{}, err
	}
	now := time.Now().UTC()
	ev := Event{
		ID:         ids.NewAt(now),
		Type:       in.Type,
		Time:       now,
		RunID:      in.RunID,
		Visibility: in.Visibility,
		RoleID:     in.RoleID,
		PlayerID:   in.PlayerID,
		Actor:      in.Actor,
		Payload:    payload,
	}
	if _, err := b.st.Q.AppendEvent(ctx, storegen.AppendEventParams{
		ID:         ev.ID,
		Type:       ev.Type,
		Time:       now.Format(time.RFC3339Nano),
		RunID:      nullable(ev.RunID),
		Visibility: ev.Visibility,
		RoleID:     nullable(ev.RoleID),
		PlayerID:   nullable(ev.PlayerID),
		Actor:      ev.Actor,
		Payload:    string(payload),
	}); err != nil {
		return Event{}, err
	}
	b.fanout(ev)
	return ev, nil
}

func (b *Bus) fanout(ev Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for s := range b.subs {
		if !ev.visibleTo(s.principal) || !matchesTopics(ev.Type, s.topics) {
			continue
		}
		select {
		case s.ch <- ev:
		default:
			// Slow consumer: drop. The client resumes via Last-Event-ID.
		}
	}
}

// subscribe registers a live subscriber and returns its channel and a cancel
// function. The channel is buffered; a full buffer drops events (resume-safe).
func (b *Bus) subscribe(p httpx.Principal, topics []string) (<-chan Event, func()) {
	s := &subscriber{ch: make(chan Event, 256), principal: p, topics: topics}
	b.mu.Lock()
	b.subs[s] = struct{}{}
	b.mu.Unlock()
	return s.ch, func() {
		b.mu.Lock()
		delete(b.subs, s)
		b.mu.Unlock()
	}
}

// visibleTo enforces principal-based visibility. Host sees everything; view
// and instructor see public only; players see public + their role + their own.
func (e Event) visibleTo(p httpx.Principal) bool {
	if p.IsHost() {
		return true
	}
	switch e.Visibility {
	case "public":
		return true
	case "role":
		return p.Kind == "player" && e.RoleID != "" && p.RoleID == e.RoleID
	case "player":
		return p.PlayerID != "" && e.PlayerID == p.PlayerID
	default:
		return false
	}
}

// matchesTopics reports whether an event type matches any topic filter. An
// empty filter matches everything; otherwise a topic matches by prefix.
func matchesTopics(eventType string, topics []string) bool {
	if len(topics) == 0 {
		return true
	}
	for _, t := range topics {
		if t != "" && (eventType == t || len(eventType) >= len(t) && eventType[:len(t)] == t) {
			return true
		}
	}
	return false
}

// Replay reads persisted events after afterID (exclusive), filtered for the
// principal and topics, up to limit. Used for Last-Event-ID resume.
func (b *Bus) Replay(ctx context.Context, afterID string, p httpx.Principal, topics []string, limit int) ([]Event, error) {
	rows, err := b.st.Q.ListEventsAfter(ctx, storegen.ListEventsAfterParams{
		ID:    afterID,
		Limit: int64(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]Event, 0, len(rows))
	for _, r := range rows {
		ev := rowToEvent(r)
		if ev.visibleTo(p) && matchesTopics(ev.Type, topics) {
			out = append(out, ev)
		}
	}
	return out, nil
}

func rowToEvent(r storegen.Event) Event {
	t, _ := time.Parse(time.RFC3339Nano, r.Time)
	return Event{
		ID:         r.ID,
		Type:       r.Type,
		Time:       t,
		RunID:      ptr.Deref(r.RunID),
		Visibility: r.Visibility,
		RoleID:     ptr.Deref(r.RoleID),
		PlayerID:   ptr.Deref(r.PlayerID),
		Actor:      r.Actor,
		Payload:    json.RawMessage(r.Payload),
	}
}

// payloadJSON marshals a typed payload and injects the type discriminator.
func payloadJSON(payload any, eventType string) (json.RawMessage, error) {
	if payload == nil {
		return json.RawMessage(`{"type":"` + eventType + `"}`), nil
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		return nil, err
	}
	m["type"] = eventType
	return json.Marshal(m)
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
