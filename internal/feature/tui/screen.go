package tui

import (
	"context"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

// env is what every screen needs from the program.
type env struct {
	ctx context.Context
	b   Backend
}

// screen is one page of the dialog. Screens are pointers: Update may mutate
// and return the receiver, or return a different screen to navigate; the model
// then runs the new screen's Init.
type screen interface {
	Init() tea.Cmd
	Update(tea.Msg) (screen, tea.Cmd)
	View() string
	Title() string
}

// busyScreen is implemented by screens running a long operation; ctrl+c is
// then theirs (to cancel) instead of quitting the program.
type busyScreen interface{ Busy() bool }

// formScreen wraps a huh form: text above it, completion and Esc handled.
type formScreen struct {
	title  string
	intro  func(width, height int) string
	form   *huh.Form
	onDone func() (screen, tea.Cmd)
	onBack func() (screen, tea.Cmd) // nil: Esc does nothing
	width  int
	height int
}

func newFormScreen(title string, intro func(width, height int) string, form *huh.Form, onDone, onBack func() (screen, tea.Cmd)) *formScreen {
	return &formScreen{
		title: title, intro: intro, onDone: onDone, onBack: onBack, width: maxInner,
		form: form.WithTheme(formTheme).WithWidth(maxInner),
	}
}

func (s *formScreen) Title() string { return s.title }
func (s *formScreen) Init() tea.Cmd { return s.form.Init() }

func (s *formScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = innerWidth(m.Width), m.Height
		s.form = s.form.WithWidth(s.width)
	case tea.KeyPressMsg:
		if m.String() == "esc" && s.onBack != nil {
			return s.onBack()
		}
	}
	mdl, cmd := s.form.Update(msg)
	s.form = mdl.(*huh.Form)
	if s.form.State == huh.StateCompleted {
		return s.onDone()
	}
	return s, cmd
}

func (s *formScreen) View() string {
	v := s.form.View()
	if s.intro != nil {
		if t := s.intro(s.width, s.height); t != "" {
			return t + "\n\n" + v
		}
	}
	return v
}

// notYet is a stand-in for a flow that a later task adds.
type notYet struct {
	title string
	back  func() (screen, tea.Cmd)
}

func (n *notYet) Init() tea.Cmd { return nil }
func (n *notYet) Title() string { return n.title }
func (n *notYet) View() string  { return "This step is not built yet." }
func (n *notYet) Update(msg tea.Msg) (screen, tea.Cmd) {
	if k, ok := msg.(tea.KeyPressMsg); ok && k.String() == "esc" {
		return n.back()
	}
	return n, nil
}
