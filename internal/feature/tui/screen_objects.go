package tui

import (
	"fmt"
	"strings"

	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

// objectsScreen lists every object a deploy would touch, with the play-area
// boundary and the reset contract (FR-10/11/13), in a scrollable view: the
// whole list matters before a brought cluster is touched.
type objectsScreen struct {
	t             BYOTarget
	pv            BYOPreview
	vp            viewport.Model
	width, height int
	onYes, onBack func() (screen, tea.Cmd)
}

func newObjectsScreen(t BYOTarget, pv BYOPreview, onBack, onYes func() (screen, tea.Cmd)) *objectsScreen {
	s := &objectsScreen{t: t, pv: pv, onYes: onYes, onBack: onBack, width: maxInner, height: minHeight,
		vp: viewport.New(viewport.WithWidth(maxInner), viewport.WithHeight(8))}
	s.fill()
	return s
}

func (s *objectsScreen) fill() {
	var b strings.Builder
	if s.pv.Boundary != "" {
		b.WriteString(stLabel.Render("Boundary") + trunc(s.pv.Boundary, s.width-10) + "\n")
	}
	if s.pv.Reset != "" {
		b.WriteString(stLabel.Render("Reset") + trunc(s.pv.Reset, s.width-10) + "\n")
	}
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	for _, r := range s.pv.Rows {
		name := r.Name
		if r.Namespace != "" {
			name = r.Namespace + "/" + r.Name
		}
		b.WriteString(trunc(fmt.Sprintf("%-8s %-22s %s", r.Action, r.Kind, name), s.width) + "\n")
	}
	s.vp.SetContent(strings.TrimRight(b.String(), "\n"))
}

func (s *objectsScreen) Title() string { return "What goose will touch" }
func (s *objectsScreen) Init() tea.Cmd { return nil }

func (s *objectsScreen) Update(msg tea.Msg) (screen, tea.Cmd) {
	switch m := msg.(type) {
	case tea.WindowSizeMsg:
		s.width, s.height = innerWidth(m.Width), m.Height
		s.vp.SetWidth(s.width)
		s.vp.SetHeight(max(4, m.Height-13))
		s.fill()
		return s, nil
	case tea.KeyPressMsg:
		switch m.String() {
		case "enter":
			return s.onYes()
		case "esc":
			return s.onBack()
		}
	}
	var cmd tea.Cmd
	s.vp, cmd = s.vp.Update(msg)
	return s, cmd
}

func (s *objectsScreen) View() string {
	ctx := ""
	if s.t.Context != "" {
		ctx = " (context " + s.t.Context + ")"
	}
	head := trunc(stLabel.Render("Cluster")+s.t.Kubeconfig+ctx, s.width) + "\n" +
		stMuted.Render(plural(len(s.pv.Rows), "object", "objects")+" would be touched:") + "\n"
	return head + s.vp.View() + "\n" + stMuted.Render("↑/↓ pgup/pgdn scroll · enter continue · esc back")
}
