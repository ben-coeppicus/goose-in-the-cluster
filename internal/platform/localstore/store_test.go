package localstore

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestProvisionJobLifecycle(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	id := ids.New()

	job, err := st.Q.CreateProvisionJob(ctx, localgen.CreateProvisionJobParams{
		ID: id, Provider: "hetzner", State: "pending", Progress: 0,
		Spec: `{"provider":"hetzner"}`, ConfirmationToken: "tok",
		CreatedAt: now,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if job.State != "pending" {
		t.Fatalf("state = %q", job.State)
	}

	started := now
	if err := st.Q.StartProvisionJob(ctx, localgen.StartProvisionJobParams{State: "running", StartedAt: &started, ID: id}); err != nil {
		t.Fatalf("start: %v", err)
	}
	if err := st.Q.UpdateProvisionJobProgress(ctx, localgen.UpdateProvisionJobProgressParams{
		State: "running", Progress: 40, Stage: "vms", ID: id,
	}); err != nil {
		t.Fatalf("progress: %v", err)
	}
	got, err := st.Q.GetProvisionJob(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Progress != 40 || got.Stage != "vms" || got.StartedAt == nil {
		t.Fatalf("progress not applied: %+v", got)
	}

	finished := now
	if err := st.Q.FinishProvisionJob(ctx, localgen.FinishProvisionJobParams{
		State: "succeeded", Progress: 100, Stage: "ready",
		KubeconfigPath: "/tmp/kubeconfig", ClusterRef: `{"stack":"goose-abc"}`,
		FinishedAt: &finished, ID: id,
	}); err != nil {
		t.Fatalf("finish: %v", err)
	}
	got, err = st.Q.GetProvisionJob(ctx, id)
	if err != nil {
		t.Fatalf("get 2: %v", err)
	}
	if got.State != "succeeded" || got.KubeconfigPath != "/tmp/kubeconfig" || got.FinishedAt == nil {
		t.Fatalf("finish not applied: %+v", got)
	}

	if _, err := st.Q.GetProvisionJob(ctx, id); err != nil {
		t.Fatalf("get: %v", err)
	}
	if err := st.Q.DeleteProvisionJob(ctx, id); err != nil {
		t.Fatalf("delete: %v", err)
	}
}

func TestLocalSessionUpsertAndEnd(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)
	sid := ids.New()

	if _, err := st.Q.UpsertLocalSession(ctx, localgen.UpsertLocalSessionParams{
		SessionID: sid, Name: "table", OperatorUrl: "http://localhost:8080",
		PlayerID: ids.New(), JoinedAt: now, LastSeenAt: now,
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	// Upsert again updates last_seen.
	if _, err := st.Q.UpsertLocalSession(ctx, localgen.UpsertLocalSessionParams{
		SessionID: sid, Name: "table", OperatorUrl: "http://localhost:8080",
		JoinedAt: now, LastSeenAt: now,
	}); err != nil {
		t.Fatalf("upsert 2: %v", err)
	}
	list, err := st.Q.ListLocalSessions(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %d, %v", len(list), err)
	}
	if err := st.Q.EndLocalSession(ctx, localgen.EndLocalSessionParams{LastSeenAt: now, SessionID: sid}); err != nil {
		t.Fatalf("end: %v", err)
	}
	got, _ := st.Q.GetLocalSession(ctx, sid)
	if got.Ended != 1 {
		t.Fatalf("expected ended, got %+v", got)
	}
}

func TestLocalProfileSingleton(t *testing.T) {
	st := newTestStore(t)
	ctx := context.Background()
	now := time.Now().UTC().Format(time.RFC3339)

	if _, err := st.Q.GetLocalProfile(ctx); err == nil {
		t.Fatalf("expected no profile initially")
	}
	if _, err := st.Q.UpsertLocalProfile(ctx, localgen.UpsertLocalProfileParams{
		DisplayName: "Tester", Language: "en", Career: `{"runs":1}`,
		Badges: "[]", PersonalBests: "[]", CampaignStates: "[]", RunSnapshots: "[]",
		CreatedAt: now, UpdatedAt: now,
	}); err != nil {
		t.Fatalf("upsert: %v", err)
	}
	got, err := st.Q.GetLocalProfile(ctx)
	if err != nil || got.DisplayName != "Tester" {
		t.Fatalf("get = %+v, %v", got, err)
	}
}
