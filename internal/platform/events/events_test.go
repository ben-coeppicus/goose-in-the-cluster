package events

import (
	"context"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newTestBus(t *testing.T) *Bus {
	t.Helper()
	st, err := store.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return NewBus(st)
}

func TestPublishPersistsAndReplays(t *testing.T) {
	ctx := context.Background()
	b := newTestBus(t)
	host := httpx.Principal{Kind: api.PrincipalHost}

	ev, err := b.Publish(ctx, Input{Type: "story.beat", Payload: map[string]any{"beat": "x"}})
	if err != nil {
		t.Fatalf("publish: %v", err)
	}
	if ev.ID == "" || ev.Visibility != "public" {
		t.Fatalf("bad event: %+v", ev)
	}
	// Discriminator injected into payload.
	if !strings.Contains(string(ev.Payload), `"type":"story.beat"`) {
		t.Fatalf("payload missing discriminator: %s", ev.Payload)
	}

	got, err := b.Replay(ctx, "", host, nil, 100)
	if err != nil || len(got) != 1 {
		t.Fatalf("replay: %v len=%d", err, len(got))
	}
	// After the event id, nothing remains.
	got, _ = b.Replay(ctx, ev.ID, host, nil, 100)
	if len(got) != 0 {
		t.Fatalf("expected empty replay after id, got %d", len(got))
	}
}

func TestVisibilityFiltering(t *testing.T) {
	ctx := context.Background()
	b := newTestBus(t)

	_, _ = b.Publish(ctx, Input{Type: "table.message", Visibility: "public"})
	_, _ = b.Publish(ctx, Input{Type: "story.narrator", Visibility: "role", RoleID: "security"})
	_, _ = b.Publish(ctx, Input{Type: "hint.available", Visibility: "player", PlayerID: "p1"})

	view := httpx.Principal{Kind: api.PrincipalView}
	viewEvents, _ := b.Replay(ctx, "", view, nil, 100)
	if len(viewEvents) != 1 {
		t.Fatalf("view should see only public, got %d", len(viewEvents))
	}

	securityPlayer := httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: "p2", RoleID: "security"}
	spEvents, _ := b.Replay(ctx, "", securityPlayer, nil, 100)
	if len(spEvents) != 2 { // public + security role
		t.Fatalf("security player should see 2, got %d", len(spEvents))
	}

	p1 := httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: "p1", RoleID: "developer"}
	p1Events, _ := b.Replay(ctx, "", p1, nil, 100)
	if len(p1Events) != 2 { // public + own player event
		t.Fatalf("p1 should see 2, got %d", len(p1Events))
	}

	host := httpx.Principal{Kind: api.PrincipalHost}
	hostEvents, _ := b.Replay(ctx, "", host, nil, 100)
	if len(hostEvents) != 3 {
		t.Fatalf("host should see all 3, got %d", len(hostEvents))
	}
}

func TestTopicFiltering(t *testing.T) {
	ctx := context.Background()
	b := newTestBus(t)
	host := httpx.Principal{Kind: api.PrincipalHost}
	_, _ = b.Publish(ctx, Input{Type: "chaos.incident"})
	_, _ = b.Publish(ctx, Input{Type: "chaos.tier"})
	_, _ = b.Publish(ctx, Input{Type: "story.beat"})

	got, _ := b.Replay(ctx, "", host, []string{"chaos"}, 100)
	if len(got) != 2 {
		t.Fatalf("chaos prefix should match 2, got %d", len(got))
	}
	got, _ = b.Replay(ctx, "", host, []string{"story.beat"}, 100)
	if len(got) != 1 {
		t.Fatalf("exact topic should match 1, got %d", len(got))
	}
}
