package cli

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// stubLaunch replaces the interactivity probe and the TUI launcher for one test
// and returns a counter of launches.
func stubLaunch(t *testing.T, interactive bool) *int {
	t.Helper()
	oldI, oldL := isInteractive, launchTUI
	t.Cleanup(func() { isInteractive, launchTUI = oldI, oldL })
	n := 0
	isInteractive = func(io.Reader, io.Writer) bool { return interactive }
	launchTUI = func(*cobra.Command) error { n++; return nil }
	return &n
}

func runRoot(t *testing.T, args ...string) (string, error) {
	t.Helper()
	root := NewRootCommand()
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetIn(strings.NewReader(""))
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func TestBareGooseNonTTYPrintsHelp(t *testing.T) {
	n := stubLaunch(t, false)
	out, err := runRoot(t)
	if err != nil {
		t.Fatalf("bare goose on a pipe: %v", err)
	}
	if !strings.Contains(out, "Usage:") {
		t.Fatalf("want help output, got %q", out)
	}
	if *n != 0 {
		t.Fatalf("TUI launched %d times on a non-TTY", *n)
	}
}

func TestBareGooseTTYLaunchesTUI(t *testing.T) {
	n := stubLaunch(t, true)
	if _, err := runRoot(t); err != nil {
		t.Fatalf("bare goose on a TTY: %v", err)
	}
	if *n != 1 {
		t.Fatalf("TUI launched %d times, want 1", *n)
	}
}

func TestArgsNeverLaunchTUI(t *testing.T) {
	n := stubLaunch(t, true)
	if _, err := runRoot(t, "version"); err != nil {
		t.Fatalf("goose version: %v", err)
	}
	if *n != 0 {
		t.Fatalf("TUI launched for a subcommand")
	}
}

func TestUnknownSubcommandStillErrors(t *testing.T) {
	n := stubLaunch(t, true)
	if _, err := runRoot(t, "nope"); err == nil {
		t.Fatal("unknown subcommand must still be an error")
	}
	if *n != 0 {
		t.Fatalf("TUI launched for an unknown subcommand")
	}
}
