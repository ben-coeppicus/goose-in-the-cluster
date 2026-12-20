package runs

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Unmuting lifts the mute and announces it with a player.unmuted event.
func TestUnmutePlayerPublishesEvent(t *testing.T) {
	s, st := populateSvc(t)
	ctx := context.Background()
	flock := testutil.SeedFlock(t, st, "f")
	pl := testutil.SeedPlayer(t, st, "ana", "sre", flock.ID)
	run := testutil.SeedRun(t, st, flock.ID, "coop", "adventure")
	if err := s.MutePlayer(ctx, run.ID, api.MuteRequest{PlayerId: pl.ID}); err != nil {
		t.Fatal(err)
	}
	if err := s.UnmutePlayer(ctx, run.ID, pl.ID); err != nil {
		t.Fatal(err)
	}
	got, _ := st.Q.GetPlayer(ctx, pl.ID)
	if got.Muted != 0 {
		t.Error("player still muted")
	}
	evs, err := st.Q.ListEventsByType(ctx, storegen.ListEventsByTypeParams{Type: "player.unmuted", Limit: 10})
	if err != nil || len(evs) != 1 || evs[0].RunID == nil || *evs[0].RunID != run.ID {
		t.Fatalf("want one player.unmuted event for the run: %v %+v", err, evs)
	}
}
