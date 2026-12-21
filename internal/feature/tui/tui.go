// Package tui is the guided launcher shown by a bare `goose` on a terminal: a
// centered Charm dialog that discovers what is available and configured and
// walks the player to a running module. It reaches the world only through
// Backend, which internal/feature/cli implements.
package tui

import (
	"context"
	"io"
)

// Backend is replaced by the full interface in the discovery task.
type Backend interface{}

// Run starts the guided launcher. The shell arrives in a later task.
func Run(_ context.Context, _ Backend, _ io.Reader, _ io.Writer) error { return nil }
