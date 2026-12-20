// Package gathering owns the co-op gathering mechanics (modes.md rules 4–6):
// the honk (a call for aid), cross-flock interference flags, and host teamwork
// penalties. Any flock may honk; answering with another flock is scored
// teamwork. The scoring engine accrues the teamwork deltas from the honk and
// penalty events emitted here, so this package only records and broadcasts.
package gathering

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
)

// Service records honks, interference flags and host penalties.
type Service struct {
	st  *store.Store
	bus *events.Bus
}

// New builds the gathering service.
func New(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }
