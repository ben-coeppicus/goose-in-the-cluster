package objectives

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	testutil.SeedSession(t, st, "JOINCODE", "hostkey")
	return New(st), st, context.Background()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func seedRun(t *testing.T, st *store.Store) (string, string) {
	t.Helper()
	ctx := context.Background()
	flockID := ids.New()
	if _, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: flockID, Name: "test flock", HomeNamespaces: "[]", CreatedAt: now(),
	}); err != nil {
		t.Fatalf("create flock: %v", err)
	}
	run, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: "test-module", ModuleTitle: "Test Module",
		Frame: "coop", Phase: "adventure", StartedAt: now(),
		Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("create run: %v", err)
	}
	return run.ID, flockID
}

func seedPlayer(t *testing.T, st *store.Store, flockID, name string) string {
	t.Helper()
	pl, err := st.Q.CreatePlayer(context.Background(), storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: "intern", FlockID: &flockID,
		Language: "en", JoinedAt: now(), LastSeenAt: now(),
	})
	if err != nil {
		t.Fatalf("create player: %v", err)
	}
	return pl.ID
}

func seedObjective(t *testing.T, st *store.Store, runID, id string, secret bool, assignee *string) {
	t.Helper()
	s := int64(0)
	if secret {
		s = 1
	}
	if _, err := st.Q.CreateObjective(context.Background(), storegen.CreateObjectiveParams{
		ID: id, RunID: runID, Title: "Objective " + id, Description: "do the thing",
		Verb: "fix", Verification: "monitoring", State: "pending", Progress: 0, Weight: 1,
		Scope: "flock", AssigneePlayerID: assignee, AssignedRoleIds: "[]", Concepts: "[]",
		Secret: s, CheckSpec: "{}",
	}); err != nil {
		t.Fatalf("create objective %s: %v", id, err)
	}
}

func wantNotFound(t *testing.T, err error) {
	t.Helper()
	var ae *apperr.Error
	if !errors.As(err, &ae) || ae.Status != 404 {
		t.Fatalf("expected 404, got %v", err)
	}
}

func TestSecretFiltering(t *testing.T) {
	s, st, ctx := newSvc(t)
	runID, flock := seedRun(t, st)
	owner := seedPlayer(t, st, flock, "Owner")
	other := seedPlayer(t, st, flock, "Other")

	seedObjective(t, st, runID, "obj-public", false, nil)
	seedObjective(t, st, runID, "obj-secret", true, &owner)

	ownerP := httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: owner}
	otherP := httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: other}
	hostP := httpx.Principal{Kind: api.PrincipalHost}

	// Owner sees both objectives.
	ownerList, err := s.List(ctx, runID, ownerP)
	if err != nil || len(ownerList) != 2 {
		t.Fatalf("owner list: %v len=%d", err, len(ownerList))
	}
	// Other player sees only the public objective.
	otherList, err := s.List(ctx, runID, otherP)
	if err != nil || len(otherList) != 1 || otherList[0].Id != "obj-public" {
		t.Fatalf("other list: %v %+v", err, otherList)
	}
	// Host sees both.
	hostList, err := s.List(ctx, runID, hostP)
	if err != nil || len(hostList) != 2 {
		t.Fatalf("host list: %v len=%d", err, len(hostList))
	}

	// Get: owner and host retrieve the secret; other player gets 404.
	if _, err := s.Get(ctx, runID, "obj-secret", ownerP); err != nil {
		t.Fatalf("owner get secret: %v", err)
	}
	if _, err := s.Get(ctx, runID, "obj-secret", hostP); err != nil {
		t.Fatalf("host get secret: %v", err)
	}
	_, err = s.Get(ctx, runID, "obj-secret", otherP)
	wantNotFound(t, err)

	// Public objective is visible to everyone.
	if _, err := s.Get(ctx, runID, "obj-public", otherP); err != nil {
		t.Fatalf("other get public: %v", err)
	}
}

func TestGetIncludesEvidence(t *testing.T) {
	s, st, ctx := newSvc(t)
	runID, flock := seedRun(t, st)
	player := seedPlayer(t, st, flock, "Ada")
	seedObjective(t, st, runID, "obj-1", false, nil)

	verifiedAt := now()
	evidence := jsonx.ToString([]string{"pod/hello is Running"})
	if err := st.Q.UpdateObjectiveState(ctx, storegen.UpdateObjectiveStateParams{
		State: "verified", Progress: 100, VerifiedAt: &verifiedAt, Evidence: evidence, ID: "obj-1",
	}); err != nil {
		t.Fatalf("update objective state: %v", err)
	}

	obj, err := s.Get(ctx, runID, "obj-1", httpx.Principal{Kind: api.PrincipalPlayer, PlayerID: player})
	if err != nil {
		t.Fatalf("get objective: %v", err)
	}
	if obj.State != api.ObjectiveStateVerified || obj.Progress != 100 {
		t.Fatalf("expected verified/100: %+v", obj)
	}
	if obj.Evidence == nil || (*obj.Evidence)[0] != "pod/hello is Running" {
		t.Fatalf("expected monitoring evidence: %+v", obj.Evidence)
	}
	if obj.VerifiedAt == nil {
		t.Fatalf("expected verifiedAt: %+v", obj)
	}
}

func TestGetWrongRunAndMissing(t *testing.T) {
	s, st, ctx := newSvc(t)
	runID, flock := seedRun(t, st)
	otherRun, _ := seedRun(t, st)
	_ = flock
	seedObjective(t, st, runID, "obj-1", false, nil)

	// Objective from another run is not found under this run.
	_, err := s.Get(ctx, otherRun, "obj-1", httpx.Principal{Kind: api.PrincipalHost})
	wantNotFound(t, err)
	// Unknown objective.
	_, err = s.Get(ctx, runID, "nope", httpx.Principal{Kind: api.PrincipalHost})
	wantNotFound(t, err)
	// Unknown run lists as not found.
	_, err = s.List(ctx, "no-such-run", httpx.Principal{Kind: api.PrincipalHost})
	wantNotFound(t, err)
}
