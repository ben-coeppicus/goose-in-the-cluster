package tui

import tea "charm.land/bubbletea/v2"

// newRunFlow is the module picker for a hosted session; a later task builds it.
func newRunFlow(_ env, _ Snapshot, sessionID string, toSummary func() screen) screen {
	return &notYet{"Pick a module", func() (screen, tea.Cmd) { return toSummary(), nil }}
}
