package story

import (
	"errors"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestPostMessageAndMute(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	msg, err := s.PostMessage(ctx, runID, player, "Ada", api.MessageRequest{Text: "hello flock"})
	if err != nil {
		t.Fatalf("post message: %v", err)
	}
	if msg.Channel != api.MessageChannelTable || msg.Text != "hello flock" || msg.DisplayName != "Ada" {
		t.Fatalf("bad message: %+v", msg)
	}
	if got := eventCount(t, st, "table.message"); got != 1 {
		t.Fatalf("expected 1 table.message event, got %d", got)
	}

	// Muted players cannot post.
	if err := st.Q.SetPlayerMuted(ctx, storegen.SetPlayerMutedParams{Muted: 1, ID: player}); err != nil {
		t.Fatalf("mute: %v", err)
	}
	_, err = s.PostMessage(ctx, runID, player, "Ada", api.MessageRequest{Text: "still here?"})
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Status != 403 {
		t.Fatalf("expected 403 for muted player, got %v", err)
	}

	// Over-long text is rejected (unmute first).
	if err := st.Q.SetPlayerMuted(ctx, storegen.SetPlayerMutedParams{Muted: 0, ID: player}); err != nil {
		t.Fatalf("unmute: %v", err)
	}
	_, err = s.PostMessage(ctx, runID, player, "Ada", api.MessageRequest{Text: strings.Repeat("a", 4001)})
	wantCode(t, err, apperr.CodeInvalidRequest)
}

func TestRoleMessageVisibility(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	alice := seedPlayer(t, st, flock, "Alice", "sre")
	bob := seedPlayer(t, st, flock, "Bob", "dev")
	joinRun(t, st, runID, alice, "sre")
	joinRun(t, st, runID, bob, "dev")

	role := api.MessageRequestChannelRole
	if _, err := s.PostMessage(ctx, runID, alice, "Alice", api.MessageRequest{Text: "sre only", Channel: &role}); err != nil {
		t.Fatalf("post role message: %v", err)
	}
	if _, err := s.PostMessage(ctx, runID, alice, "Alice", api.MessageRequest{Text: "everyone"}); err != nil {
		t.Fatalf("post table message: %v", err)
	}

	// Same-role player sees both; other-role player sees only the table message.
	same, err := s.ListMessages(ctx, runID, "", httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: alice, RoleID: "sre"})
	if err != nil || len(same) != 2 {
		t.Fatalf("same-role list: %v len=%d", err, len(same))
	}
	other, err := s.ListMessages(ctx, runID, "", httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: bob, RoleID: "dev"})
	if err != nil || len(other) != 1 || other[0].Text != "everyone" {
		t.Fatalf("other-role list: %v %+v", err, other)
	}
	host, err := s.ListMessages(ctx, runID, "", httpx.Principal{Kind: api.PrincipalHost})
	if err != nil || len(host) != 2 {
		t.Fatalf("host list: %v len=%d", err, len(host))
	}
}
