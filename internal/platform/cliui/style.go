// Package cliui is the shared terminal presentation layer for the goose CLI
// (FR-93): Lip Gloss styled one-shot output, tables, confirmation prompts and
// Glamour-rendered markdown. One-shot output only; the interactive guided
// launcher lives in internal/feature/tui.
package cliui

import (
	"fmt"
	"io"

	"charm.land/lipgloss/v2"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F5A623"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#3FB950"))
	warnStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#D29922"))
	errorStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#F85149"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#8B949E"))
)

// Title prints a section heading.
func Title(w io.Writer, s string) { _, _ = fmt.Fprintln(w, titleStyle.Render(s)) }

// Success prints a success line.
func Success(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintln(w, successStyle.Render("✓ "+fmt.Sprintf(format, a...)))
}

// Warn prints a warning line.
func Warn(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintln(w, warnStyle.Render("! "+fmt.Sprintf(format, a...)))
}

// Error prints an error line.
func Error(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintln(w, errorStyle.Render("✗ "+fmt.Sprintf(format, a...)))
}

// Muted prints de-emphasised text.
func Muted(w io.Writer, format string, a ...any) {
	_, _ = fmt.Fprintln(w, mutedStyle.Render(fmt.Sprintf(format, a...)))
}

// KV prints an aligned "key: value" line.
func KV(w io.Writer, key, value string) {
	_, _ = fmt.Fprintf(w, "%s %s\n", mutedStyle.Render(fmt.Sprintf("%-18s", key+":")), value)
}
