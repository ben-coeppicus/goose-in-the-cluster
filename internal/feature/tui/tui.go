// Package tui is the guided launcher shown by a bare `goose` on a terminal: a
// centered Charm dialog that discovers what is available and configured and
// walks the player to a running module. It reaches the world only through
// Backend, which internal/feature/cli implements.
package tui

import (
	"context"
	"io"

	tea "charm.land/bubbletea/v2"
)

// Run starts the guided launcher and returns when the player quits.
func Run(ctx context.Context, b Backend, in io.Reader, out io.Writer) error {
	p := tea.NewProgram(newModel(ctx, b), tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out))
	_, err := p.Run()
	return err
}
