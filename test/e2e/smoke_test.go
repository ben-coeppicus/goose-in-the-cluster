//go:build e2e

package e2e

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binary string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "goose-e2e")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	binary = filepath.Join(dir, "goose")
	build := exec.Command("go", "build", "-o", binary, "../../cmd/goose")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "build goose:", err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// run executes the built CLI with extra environment and returns stdout.
func run(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command(binary, args...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return string(out), fmt.Errorf("%w\nstderr: %s", err, exitErr.Stderr)
		}
		return string(out), err
	}
	return string(out), nil
}

func mustRun(t *testing.T, env []string, args ...string) string {
	t.Helper()
	out, err := run(t, env, args...)
	if err != nil {
		t.Fatalf("goose %s: %v", strings.Join(args, " "), err)
	}
	return out
}

func TestVersion(t *testing.T) {
	out := mustRun(t, nil, "version")
	if !strings.Contains(out, "goose") || !strings.Contains(out, "commit:") {
		t.Errorf("version output missing metadata:\n%s", out)
	}
}

func TestConfigRoundTrip(t *testing.T) {
	env := []string{"XDG_CONFIG_HOME=" + t.TempDir()}

	if got := strings.TrimSpace(mustRun(t, env, "config", "get", "log.level")); got != "info" {
		t.Errorf("default log.level = %q, want info", got)
	}

	mustRun(t, env, "config", "set", "log.level", "debug")
	if got := strings.TrimSpace(mustRun(t, env, "config", "get", "log.level")); got != "debug" {
		t.Errorf("log.level after set = %q, want debug", got)
	}

	// Env beats file.
	envWarn := append(env, "GOOSE_LOG_LEVEL=warn")
	if got := strings.TrimSpace(mustRun(t, envWarn, "config", "get", "log.level")); got != "warn" {
		t.Errorf("log.level with env = %q, want warn", got)
	}

	// Flag beats env.
	if got := strings.TrimSpace(mustRun(t, envWarn, "config", "get", "log.level", "--log-level", "error")); got != "error" {
		t.Errorf("log.level with flag = %q, want error", got)
	}

	// Invalid values are rejected.
	if _, err := run(t, env, "config", "set", "log.level", "loud"); err == nil {
		t.Error("config set accepted an invalid level")
	}
}

func TestConfigPath(t *testing.T) {
	xdg := t.TempDir()
	out := strings.TrimSpace(mustRun(t, []string{"XDG_CONFIG_HOME=" + xdg}, "config", "path"))
	want := filepath.Join(xdg, "goose", "config.yaml")
	if out != want {
		t.Errorf("config path = %q, want %q", out, want)
	}
}
