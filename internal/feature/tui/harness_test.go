package tui

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// harness drives the model the way Bubble Tea would: it feeds messages in and
// executes the commands that come back, feeding their messages in turn.
type harness struct {
	t    *testing.T
	m    tea.Model
	quit bool
	b    Backend
	// pending holds commands that had not finished when run gave up on them.
	pending []chan tea.Msg
	// fit, when set, fails the test whenever a screen draws outside w x h.
	fit   bool
	w, hh int
}

func newHarness(t *testing.T, b Backend) *harness {
	t.Helper()
	h := &harness{t: t, b: b}
	h.m = newModel(context.Background(), b)
	h.run(h.m.Init())
	h.send(tea.WindowSizeMsg{Width: 100, Height: 30})
	return h
}

func (h *harness) send(msg tea.Msg) {
	h.t.Helper()
	var cmd tea.Cmd
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		h.w, h.hh = ws.Width, ws.Height
	}
	h.m, cmd = h.m.Update(msg)
	h.run(cmd)
	if h.fit && h.w >= minWidth && h.hh >= minHeight {
		h.assertFits()
	}
}

// assertFits fails when the current view is taller or wider than the terminal.
func (h *harness) assertFits() {
	h.t.Helper()
	v := h.view()
	lines := strings.Split(v, "\n")
	if len(lines) > h.hh {
		h.t.Fatalf("view is %d lines in a %d-line terminal:\n%s", len(lines), h.hh, v)
	}
	for _, ln := range lines {
		if w := lipgloss.Width(ln); w > h.w {
			h.t.Fatalf("a line is %d columns wide in a %d-column terminal: %q\n%s", w, h.w, ln, v)
		}
	}
}

// run executes cmd (and any commands it fans out to) and feeds the resulting
// messages back. Commands that block (spinner ticks) are abandoned.
func (h *harness) run(cmd tea.Cmd) {
	h.t.Helper()
	if cmd == nil {
		return
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	var msg tea.Msg
	select {
	case msg = <-ch:
	case <-time.After(40 * time.Millisecond):
		h.pending = append(h.pending, ch)
		return
	}
	if msg == nil {
		return
	}
	if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().Elem() == reflect.TypeOf((tea.Cmd)(nil)) {
		for i := 0; i < v.Len(); i++ {
			h.run(v.Index(i).Interface().(tea.Cmd))
		}
		return
	}
	switch msg.(type) {
	case spinner.TickMsg:
		return
	case tea.QuitMsg:
		h.quit = true
		return
	}
	h.send(msg)
}

func (h *harness) key(code rune) { h.t.Helper(); h.send(tea.KeyPressMsg(tea.Key{Code: code})) }
func (h *harness) enter()        { h.t.Helper(); h.key(tea.KeyEnter) }
func (h *harness) esc()          { h.t.Helper(); h.key(tea.KeyEscape) }
func (h *harness) down()         { h.t.Helper(); h.key(tea.KeyDown) }

// typeText sends each rune as a key press.
func (h *harness) typeText(s string) {
	h.t.Helper()
	for _, r := range s {
		h.send(tea.KeyPressMsg(tea.Key{Code: r, Text: string(r)}))
	}
}

func (h *harness) view() string { return h.m.View().Content }

func (h *harness) mustContain(sub string) {
	h.t.Helper()
	if v := h.view(); !strings.Contains(v, sub) {
		h.t.Fatalf("view does not contain %q:\n%s", sub, v)
	}
}

func (h *harness) mustNotContain(sub string) {
	h.t.Helper()
	if v := h.view(); strings.Contains(v, sub) {
		h.t.Fatalf("view unexpectedly contains %q:\n%s", sub, v)
	}
}

// drain waits up to d for commands that run abandoned (for example one that
// blocks until cancelled) and feeds their messages in.
func (h *harness) drain(d time.Duration) {
	h.t.Helper()
	deadline := time.Now().Add(d)
	var quietAt time.Time // set once a real message arrived; stop shortly after
	for time.Now().Before(deadline) && (quietAt.IsZero() || time.Now().Before(quietAt)) {
		progressed := false
		for i := 0; i < len(h.pending); i++ {
			select {
			case msg := <-h.pending[i]:
				h.pending = append(h.pending[:i], h.pending[i+1:]...)
				i--
				progressed = true
				switch msg.(type) {
				case spinner.TickMsg, nil:
				default:
					h.send(msg)
					quietAt = time.Now().Add(80 * time.Millisecond)
				}
			default:
			}
		}
		if !progressed {
			time.Sleep(10 * time.Millisecond)
		}
	}
}

func (h *harness) ctrlC() {
	h.t.Helper()
	h.send(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
}
