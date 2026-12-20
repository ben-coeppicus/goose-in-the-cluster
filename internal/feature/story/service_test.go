package story

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	scenarioStory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	bus := testutil.NewBus(st)
	return New(st, bus, scenarioStory.New(st, bus)), st, context.Background()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func seedFlock(t *testing.T, st *store.Store) string {
	t.Helper()
	id := ids.New()
	if _, err := st.Q.CreateFlock(context.Background(), storegen.CreateFlockParams{
		ID: id, Name: "test flock", HomeNamespaces: "[]", CreatedAt: now(),
	}); err != nil {
		t.Fatalf("create flock: %v", err)
	}
	return id
}

func seedRun(t *testing.T, st *store.Store, flockID, moduleSlug string) string {
	t.Helper()
	run, err := st.Q.CreateRun(context.Background(), storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: moduleSlug, ModuleTitle: "Test Module",
		Frame: "coop", Phase: "adventure", StartedAt: now(), Solo: 0,
		Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	return run.ID
}

func seedPlayer(t *testing.T, st *store.Store, flockID, name, role string) string {
	t.Helper()
	pl, err := st.Q.CreatePlayer(context.Background(), storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: role, FlockID: &flockID,
		Appearance: "", Language: "en", JoinedAt: now(), LastSeenAt: now(),
	})
	if err != nil {
		t.Fatalf("create player: %v", err)
	}
	return pl.ID
}

func joinRun(t *testing.T, st *store.Store, runID, playerID, role string) {
	t.Helper()
	if err := st.Q.AddRunPlayer(context.Background(), storegen.AddRunPlayerParams{
		RunID: runID, PlayerID: playerID, Role: role,
	}); err != nil {
		t.Fatalf("add run player: %v", err)
	}
}

func wantCode(t *testing.T, err error, code string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %q, got nil", code)
	}
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		t.Fatalf("expected *apperr.Error, got %T: %v", err, err)
	}
	if ae.Code != code {
		t.Fatalf("expected code %q, got %q (%v)", code, ae.Code, err)
	}
}

func eventCount(t *testing.T, st *store.Store, eventType string) int {
	t.Helper()
	rows, err := st.Q.ListEventsByType(context.Background(), storegen.ListEventsByTypeParams{
		Type: eventType, Limit: 100,
	})
	if err != nil {
		t.Fatalf("list events %s: %v", eventType, err)
	}
	return len(rows)
}

func TestCreateAndListDeclaration(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	ev := []string{"log-line-1"}
	decl, err := s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{
		Kind: api.DeclarationKindFinding, Text: "the ingress pod is crashlooping", Evidence: &ev,
	})
	if err != nil {
		t.Fatalf("create declaration: %v", err)
	}
	if decl.Kind != api.DeclarationKindFinding || decl.PlayerId != player || decl.RunId != runID {
		t.Fatalf("bad declaration identity: %+v", decl)
	}
	if decl.Text != "the ingress pod is crashlooping" {
		t.Fatalf("declaration lost text: %+v", decl)
	}
	if decl.Evidence == nil || (*decl.Evidence)[0] != "log-line-1" {
		t.Fatalf("declaration lost evidence: %+v", decl.Evidence)
	}
	if decl.Status != api.ActedUpon || decl.Response == nil {
		t.Fatalf("expected acted-upon with narrator response: %+v", decl)
	}
	if got := eventCount(t, st, "declaration.new"); got != 1 {
		t.Fatalf("expected 1 declaration.new event, got %d", got)
	}

	list, err := s.ListDeclarations(ctx, runID)
	if err != nil || len(list) != 1 {
		t.Fatalf("list declarations: %v len=%d", err, len(list))
	}
	if list[0].Id != decl.Id {
		t.Fatalf("list returned different declaration: %+v", list[0])
	}

	// Invalid kind and over-long text are rejected.
	_, err = s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{Kind: "bogus", Text: "x"})
	wantCode(t, err, apperr.CodeInvalidRequest)
	_, err = s.CreateDeclaration(ctx, runID, player, api.DeclarationRequest{
		Kind: api.DeclarationKindFinding, Text: strings.Repeat("a", 4001),
	})
	wantCode(t, err, apperr.CodeInvalidRequest)
}

func TestRequestHintRecordsUsage(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	// First hint defaults to level 1 and records usage (FR-51).
	h1, err := s.RequestHint(ctx, runID, player, api.HintRequest{})
	if err != nil {
		t.Fatalf("request hint: %v", err)
	}
	if h1.Level != 1 || h1.Text == "" {
		t.Fatalf("expected level-1 hint with text: %+v", h1)
	}
	// Next unused level advances to 2.
	h2, err := s.RequestHint(ctx, runID, player, api.HintRequest{})
	if err != nil || h2.Level != 2 {
		t.Fatalf("expected level-2 hint: %v %+v", err, h2)
	}
	rp, err := st.Q.ListRunPlayers(ctx, runID)
	if err != nil || len(rp) != 1 || rp[0].HintsUsed != 2 {
		t.Fatalf("expected hints_used=2: %v %+v", err, rp)
	}
	if got := eventCount(t, st, "hint.available"); got != 2 {
		t.Fatalf("expected 2 hint.available events, got %d", got)
	}
	// The hint event is player-visible only.
	rows, _ := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "hint.available", Limit: 10})
	if rows[0].Visibility != "player" || rows[0].PlayerID == nil || *rows[0].PlayerID != player {
		t.Fatalf("hint event not player-scoped: %+v", rows[0])
	}

	// Out-of-range level is rejected.
	bad := 4
	_, err = s.RequestHint(ctx, runID, player, api.HintRequest{Level: &bad})
	wantCode(t, err, apperr.CodeInvalidRequest)

	// Player sees their own hints; host sees all.
	other := seedPlayer(t, st, flock, "Bo", "intern")
	joinRun(t, st, runID, other, "intern")
	mine, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: player})
	if err != nil || len(mine) != 2 {
		t.Fatalf("player hints: %v len=%d", err, len(mine))
	}
	all, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil || len(all) != 2 {
		t.Fatalf("host hints: %v len=%d", err, len(all))
	}
	none, err := s.ListHints(ctx, runID, httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: other})
	if err != nil || len(none) != 0 {
		t.Fatalf("other player should see no hints: %v len=%d", err, len(none))
	}
}

func TestRequestHintFromModuleContent(t *testing.T) {
	s, st, ctx := newSvc(t)
	s.WithContent(content.New(st))
	flock := seedFlock(t, st)
	m := module.Module{
		Slug: "hint-module", Title: "Hint Module",
		Objectives: []module.Objective{{
			ID: "obj-1", Title: "Fix the pod", Verb: "fix", Verification: "monitoring",
			Hints: []string{"nudge one", "nudge two", "nudge three"},
		}},
	}
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: "test", RepoUrl: "https://example.test/repo", Kind: "community", State: "synced",
	}); err != nil {
		t.Fatalf("seed content source: %v", err)
	}
	if err := st.Q.UpsertModule(ctx, storegen.UpsertModuleParams{
		Slug: "hint-module", SourceID: "test", Title: "Hint Module", CompanySlug: "co",
		LengthBand: "short", Doc: jsonx.ToString(m), UpdatedAt: now(),
	}); err != nil {
		t.Fatalf("seed module: %v", err)
	}
	runID := seedRun(t, st, flock, "hint-module")
	player := seedPlayer(t, st, flock, "Ada", "intern")
	joinRun(t, st, runID, player, "intern")

	obj := "obj-1"
	level := 2
	h, err := s.RequestHint(ctx, runID, player, api.HintRequest{ObjectiveId: &obj, Level: &level})
	if err != nil {
		t.Fatalf("request hint: %v", err)
	}
	if h.Text != "nudge two" || h.ObjectiveId == nil || *h.ObjectiveId != obj {
		t.Fatalf("expected authored level-2 hint: %+v", h)
	}
}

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

func TestVoteTally(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")
	p1 := seedPlayer(t, st, flock, "One", "intern")
	p2 := seedPlayer(t, st, flock, "Two", "intern")
	p3 := seedPlayer(t, st, flock, "Three", "intern")
	joinRun(t, st, runID, p1, "intern")
	joinRun(t, st, runID, p2, "intern")
	joinRun(t, st, runID, p3, "intern")

	if _, err := s.CastVote(ctx, runID, p1, api.VoteRequest{AccusedPlayerId: p3}); err != nil {
		t.Fatalf("cast vote 1: %v", err)
	}
	tally, err := s.CastVote(ctx, runID, p2, api.VoteRequest{AccusedPlayerId: p3})
	if err != nil {
		t.Fatalf("cast vote 2: %v", err)
	}
	if tally.Eligible != 3 || tally.VotesCast != 2 || tally.Revealed {
		t.Fatalf("bad tally: %+v", tally)
	}
	if len(tally.Tally) != 1 || tally.Tally[0].PlayerId != p3 || tally.Tally[0].Votes != 2 {
		t.Fatalf("expected 2 votes on p3: %+v", tally.Tally)
	}
	if got := eventCount(t, st, "vote.update"); got != 2 {
		t.Fatalf("expected 2 vote.update events, got %d", got)
	}

	// Upsert: p1 changes their vote to p2; total stays 2.
	tally, err = s.CastVote(ctx, runID, p1, api.VoteRequest{AccusedPlayerId: p2})
	if err != nil {
		t.Fatalf("recast vote: %v", err)
	}
	if tally.VotesCast != 2 || len(tally.Tally) != 2 {
		t.Fatalf("expected upsert to keep 2 votes across 2 accused: %+v", tally)
	}
	got, err := s.VoteTally(ctx, runID)
	if err != nil || got.VotesCast != 2 {
		t.Fatalf("vote tally read: %v %+v", err, got)
	}
}

func TestStoryState(t *testing.T) {
	s, st, ctx := newSvc(t)
	flock := seedFlock(t, st)
	runID := seedRun(t, st, flock, "test-module")

	// Two beats: one revealed/current, one upcoming.
	if _, err := st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
		ID: "beat-a", RunID: runID, Ord: 0, Title: "Intro", Kind: "scripted", Body: "Welcome", Choices: "[]",
	}); err != nil {
		t.Fatalf("create beat a: %v", err)
	}
	if _, err := st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
		ID: "beat-b", RunID: runID, Ord: 1, Title: "Next", Kind: "scripted", Body: "Later", Choices: "[]",
	}); err != nil {
		t.Fatalf("create beat b: %v", err)
	}
	revealed := now()
	if err := st.Q.RevealBeat(ctx, storegen.RevealBeatParams{RevealedAt: &revealed, ID: "beat-a"}); err != nil {
		t.Fatalf("reveal beat: %v", err)
	}
	beatID := "beat-a"
	if err := st.Q.SetRunCurrentBeat(ctx, storegen.SetRunCurrentBeatParams{
		CurrentBeatID: &beatID, NarratorMood: "wry", ID: runID,
	}); err != nil {
		t.Fatalf("set current beat: %v", err)
	}
	// Two narrator lines at distinct times; narration must read newest last.
	base := time.Now().UTC()
	for i, text := range []string{"first", "second"} {
		at := base.Add(time.Duration(i) * time.Second).Format(time.RFC3339)
		if _, err := st.Q.CreateNarratorLine(ctx, storegen.CreateNarratorLineParams{
			ID: ids.New(), RunID: runID, Speaker: "honkbert", Text: text, Tone: "warm", At: at,
		}); err != nil {
			t.Fatalf("create narrator line: %v", err)
		}
	}

	// Player: current beat + mood + narration, no upcoming spine.
	playerState, err := s.StoryState(ctx, runID, httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: "someone"})
	if err != nil {
		t.Fatalf("story state: %v", err)
	}
	if playerState.CurrentBeat == nil || playerState.CurrentBeat.Id != "beat-a" {
		t.Fatalf("expected current beat-a: %+v", playerState.CurrentBeat)
	}
	if playerState.NarratorMood != api.NarratorMoodWry {
		t.Fatalf("expected wry mood: %s", playerState.NarratorMood)
	}
	if len(playerState.Narration) != 2 || playerState.Narration[0].Text != "first" || playerState.Narration[1].Text != "second" {
		t.Fatalf("narration not newest-last: %+v", playerState.Narration)
	}
	if playerState.UpcomingBeatIds != nil {
		t.Fatalf("player must not see upcoming beats: %+v", playerState.UpcomingBeatIds)
	}

	// Host: upcoming unrevealed beat ids.
	hostState, err := s.StoryState(ctx, runID, httpx.Principal{Kind: api.PrincipalHost})
	if err != nil {
		t.Fatalf("host story state: %v", err)
	}
	if hostState.UpcomingBeatIds == nil || len(*hostState.UpcomingBeatIds) != 1 || (*hostState.UpcomingBeatIds)[0] != "beat-b" {
		t.Fatalf("expected upcoming beat-b: %+v", hostState.UpcomingBeatIds)
	}
}
