package story

import (
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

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
