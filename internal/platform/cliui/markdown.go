package cliui

import (
	"io"

	"github.com/charmbracelet/glamour"
)

// Markdown renders briefings, debriefs and docs in the terminal with Glamour.
// It falls back to the raw text if rendering fails.
func Markdown(w io.Writer, md string) error {
	r, err := glamour.NewTermRenderer(glamour.WithAutoStyle(), glamour.WithWordWrap(100))
	if err != nil {
		_, werr := io.WriteString(w, md)
		return werr
	}
	out, err := r.Render(md)
	if err != nil {
		out = md
	}
	_, err = io.WriteString(w, out)
	return err
}
