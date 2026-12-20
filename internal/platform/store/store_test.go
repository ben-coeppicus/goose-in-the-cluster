package store

import (
	"context"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

func TestOpenMigrateAndRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer s.Close()

	// Session singleton round-trip.
	sess, err := s.Q.CreateSession(ctx, storegen.CreateSessionParams{
		ID:              "01J00000000000000000000000",
		Phase:           "lobby",
		ClusterPath:     "byo",
		Hardening:       "standard",
		CreatedAt:       "2026-01-01T00:00:00Z",
		Name:            "test table",
		Language:        "en",
		AllowSpectators: 1,
		RulesMode:       "coop",
		MetricsConsent:  "unset",
		OperatorVersion: "test",
		JoinCode:        "HONK123",
		HostKeyHash:     "hash",
	})
	if err != nil {
		t.Fatalf("create session: %v", err)
	}
	got, err := s.Q.GetSession(ctx)
	if err != nil {
		t.Fatalf("get session: %v", err)
	}
	if got.ID != sess.ID || got.JoinCode != "HONK123" {
		t.Fatalf("session mismatch: %+v", got)
	}

	// Transaction helper commits.
	err = s.Tx(ctx, func(q *storegen.Queries) error {
		_, err := q.CreateFlock(ctx, storegen.CreateFlockParams{
			ID: "01J00000000000000000000001", Name: "flock", HomeNamespaces: "[]",
			CreatedAt: "2026-01-01T00:00:00Z",
		})
		return err
	})
	if err != nil {
		t.Fatalf("tx: %v", err)
	}
	flocks, err := s.Q.ListFlocks(ctx)
	if err != nil || len(flocks) != 1 {
		t.Fatalf("list flocks: %v len=%d", err, len(flocks))
	}

	// Transaction helper rolls back on error.
	err = s.Tx(ctx, func(q *storegen.Queries) error {
		_, _ = q.CreateFlock(ctx, storegen.CreateFlockParams{
			ID: "01J00000000000000000000002", Name: "rollback", HomeNamespaces: "[]",
			CreatedAt: "2026-01-01T00:00:00Z",
		})
		return context.Canceled
	})
	if err == nil {
		t.Fatal("expected tx error")
	}
	flocks, _ = s.Q.ListFlocks(ctx)
	if len(flocks) != 1 {
		t.Fatalf("rollback failed, len=%d", len(flocks))
	}
}
