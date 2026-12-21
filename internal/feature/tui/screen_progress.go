package tui

import (
	"context"
	"io"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var progressSeq atomic.Int64

// logBuf collects what a long operation prints; the progress screen shows its
// tail. It is the io.Writer handed to Backend actions.
type logBuf struct {
	mu   sync.Mutex
	text strings.Builder
}

func (l *logBuf) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.text.Write(p)
}

// tail returns the last n non-empty lines.
func (l *logBuf) tail(n int) []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	var lines []string
	for _, ln := range strings.Split(l.text.String(), "\n") {
		if strings.TrimSpace(ln) != "" {
			lines = append(lines, ln)
		}
	}
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

type (
	workDone struct {
		id  int64
		res any
		err error
	}
	pollMsg struct{ id int64 }
)

// progressScreen runs a long operation off the UI loop, shows its output and a
// spinner, and lets ctrl+c cancel it. When it ends, then decides what is next.
type progressScreen struct {
	id         int64
	title      string
	run        func(ctx context.Context, out io.Writer) (any, error)
	then       func(res any, err error) (screen, tea.Cmd)
	spn        spinner.Model
	log        *logBuf
	ctx        context.Context
	cancel     context.CancelFunc
	armed      bool // first ctrl+c pressed: the next one cancels
	cancelling bool
	width      int
	done       bool
	height     int
}

// newProgress prepares (but does not start) an operation; Init starts it.
func newProgress(e env, title string, run func(ctx context.Context, out io.Writer) (any, error), then func(res any, err error) (screen, tea.Cmd)) *progressScreen {
	ctx, cancel := context.WithCancel(e.ctx)
	return &progressScreen{
		id: progressSeq.Add(1), title: title, run: run, then: then,
		spn: spinner.New(spinner.WithSpinner(spinner.Dot)), log: &logBuf{}, ctx: ctx, cancel: cancel, width: maxInner,
	}
}

func (p *progressScreen) Title() string { return p.title }
func (p *progressScreen) Busy() bool    { return !p.done }

func (p *progressScreen) Init() tea.Cmd {
	return tea.Batch(p.spn.Tick, p.poll(), func() tea.Msg {
		res, err := p.run(p.ctx, p.log)
		return workDone{p.id, res, err}
	})
}

func (p *progressScreen) poll() tea.Cmd {
	return tea.Tick(250*time.Millisecond, func(time.Time) tea.Msg { return pollMsg{p.id} })
}

func (p *progressScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case workDone:
		if m.id != p.id {
			return p, nil
		}
		p.done = true
		p.cancel()
		return p.then(m.res, m.err)
	case pollMsg:
		if m.id == p.id && !p.done {
			return p, p.poll()
		}
	case spinner.TickMsg:
		var cmd tea.Cmd
		p.spn, cmd = p.spn.Update(m)
		return p, cmd
	case tea.WindowSizeMsg:
		p.height, p.width = m.Height, innerWidth(m.Width)
	case tea.KeyPressMsg:
		if m.String() == "ctrl+c" {
			switch {
			case p.cancelling:
				return p, tea.Quit // the operation ignores cancellation: let the player out
			case p.armed:
				p.cancelling = true
				p.cancel()
			default:
				p.armed = true
			}
		}
	}
	return p, nil
}

func (p *progressScreen) View() string {
	n := max(3, min(10, p.height-14))
	var b strings.Builder
	b.WriteString(p.spn.View() + " " + p.title + "\n")
	if lines := p.log.tail(n); len(lines) > 0 {
		w := lipgloss.NewStyle().Foreground(colMuted)
		b.WriteString("\n")
		for _, ln := range lines {
			b.WriteString(trunc(w.Render("  "+ln), max(20, p.width)) + "\n")
		}
	}
	switch {
	case p.cancelling:
		b.WriteString("\n" + stWarn.Render("Cancelling… press ctrl+c again to quit anyway.") + "\n" +
			stMuted.Render("Cancelling stops goose waiting; servers already requested may still exist."))
	case p.armed:
		b.WriteString("\n" + stWarn.Render("Press ctrl+c again to cancel."))
	default:
		b.WriteString("\n" + stMuted.Render("Cancel with ctrl+c"))
	}
	return b.String()
}
