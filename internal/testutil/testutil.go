// Package testutil provides shared fixtures for feature tests: an in-memory
// SQLite store with migrations applied, a seeded session singleton, and an
// event bus. It is imported only by _test.go files.
package testutil

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// HashHostKey mirrors auth's token hashing (hex SHA-256) so fixtures can seed
// the session's host_key_hash without importing the auth package.
func HashHostKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}

// NewStore opens an in-memory store with migrations applied and registers
// cleanup.
func NewStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

// SeedSession creates the session singleton with a known join code and host
// key (hashed). It returns the raw host key for tests.
func SeedSession(t *testing.T, st *store.Store, joinCode, hostKey string) storegen.Session {
	t.Helper()
	sess, err := st.Q.CreateSession(context.Background(), storegen.CreateSessionParams{
		ID:              ids.New(),
		Phase:           "lobby",
		ClusterPath:     "byo",
		Hardening:       "standard",
		CreatedAt:       time.Now().UTC().Format(time.RFC3339),
		Name:            "test table",
		Language:        "en",
		AllowSpectators: 1,
		RulesMode:       "coop",
		MetricsConsent:  "unset",
		OperatorVersion: "test",
		JoinCode:        joinCode,
		HostKeyHash:     HashHostKey(hostKey),
	})
	if err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return sess
}

// NewBus builds an event bus over the store.
func NewBus(st *store.Store) *events.Bus { return events.NewBus(st) }

// NewLocalStore opens an in-memory player-side local store with migrations
// applied and registers cleanup.
func NewLocalStore(t *testing.T) *localstore.Store {
	t.Helper()
	st, err := localstore.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatalf("open local store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}
