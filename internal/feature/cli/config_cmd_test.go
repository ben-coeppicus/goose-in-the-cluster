package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
)

// fakeCloud is a provider with token validation and guidance.
type fakeCloud struct{}

func (fakeCloud) Name() string                    { return "fakecloud" }
func (fakeCloud) Plugins() []engine.Plugin        { return nil }
func (fakeCloud) EstimateCost(engine.Spec) string { return "" }
func (fakeCloud) Program(engine.Spec, engine.Credentials) pulumi.RunFunc {
	return func(*pulumi.Context) error { return nil }
}
func (fakeCloud) Config(engine.Spec, engine.Credentials) map[string]auto.ConfigValue { return nil }
func (fakeCloud) TokenGuidance() string                                              { return "visit the fakecloud console" }
func (fakeCloud) ValidateToken(_ context.Context, token string) error {
	switch token {
	case "good":
		return nil
	case "flaky":
		return fmt.Errorf("network down")
	}
	return fmt.Errorf("%w: nope", engine.ErrTokenRejected)
}

func init() { engine.Register(fakeCloud{}) }

// cfgEnv isolates config/data dirs and returns them.
func cfgEnv(t *testing.T) (dataDir, cfgPath string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("XDG_DATA_HOME", dir)
	t.Setenv("HOME", dir)
	t.Setenv("GOOSE_KEYCHAIN", "file")
	t.Setenv("GOOSE_DAEMON_ADDR", "127.0.0.1:1") // nothing listens: forces direct mode
	return filepath.Join(dir, "goose"), filepath.Join(dir, "goose", "config.yaml")
}

// runCfg executes `goose <args>` with stdin and returns combined output.
func runCfg(t *testing.T, stdin string, args ...string) (string, error) {
	t.Helper()
	root := NewRootCommand()
	root.SetArgs(args)
	root.SetIn(strings.NewReader(stdin))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	err := root.Execute()
	return out.String(), err
}

func mustRun(t *testing.T, stdin string, args ...string) string {
	t.Helper()
	out, err := runCfg(t, stdin, args...)
	if err != nil {
		t.Fatalf("goose %v: %v\n%s", args, err, out)
	}
	return out
}

func TestConfigListSourcesAndFormats(t *testing.T) {
	cfgEnv(t)
	mustRun(t, "", "config", "set", "log.format", "text")
	t.Setenv("GOOSE_DAEMON_ADDR", "127.0.0.1:2")
	out := mustRun(t, "", "config", "list")
	for _, want := range []string{"KEY", "SOURCE", "DESCRIPTION", "log.format", "file", "env", "default", "Minimum log severity"} {
		if !strings.Contains(out, want) {
			t.Errorf("table lacks %q:\n%s", want, out)
		}
	}
	var views []settingView
	if err := json.Unmarshal([]byte(mustRun(t, "", "config", "list", "-o", "json")), &views); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, v := range views {
		if v.Key == "log.format" && v.Value == "text" && v.Source == "file" && len(v.Values) == 3 {
			found = true
		}
	}
	if !found {
		t.Errorf("json view missing log.format: %+v", views)
	}
	if y := mustRun(t, "", "config", "list", "-o", "yaml"); !strings.Contains(y, "key: log.level") {
		t.Errorf("yaml:\n%s", y)
	}
	if _, err := runCfg(t, "", "config", "list", "-o", "xml"); err == nil {
		t.Error("bad format accepted")
	}
}

func TestConfigGetShowSourceAndDescribe(t *testing.T) {
	_, path := cfgEnv(t)
	mustRun(t, "", "config", "set", "log.level", "debug")
	out := mustRun(t, "", "config", "get", "log.level", "--show-source")
	if !strings.Contains(out, "debug") || !strings.Contains(out, "file: "+path) {
		t.Errorf("get --show-source: %q", out)
	}
	if out := mustRun(t, "", "config", "get", "log.level"); strings.TrimSpace(out) != "debug" {
		t.Errorf("get: %q", out)
	}
	d := mustRun(t, "", "config", "describe", "session.hardening")
	for _, want := range []string{"relaxed, standard, hardened", "standard", "GOOSE_SESSION_HARDENING", "enum"} {
		if !strings.Contains(d, want) {
			t.Errorf("describe lacks %q:\n%s", want, d)
		}
	}
}

func TestConfigSetOldNewAndSuggestions(t *testing.T) {
	_, path := cfgEnv(t)
	out := mustRun(t, "", "config", "set", "log.level", "debug")
	if !strings.Contains(out, "info -> debug") {
		t.Errorf("set output: %q", out)
	}
	if out := mustRun(t, "", "config", "set", "log.level", "warn"); !strings.Contains(out, "debug -> warn") {
		t.Errorf("second set: %q", out)
	}
	if _, err := runCfg(t, "", "config", "set", "log.levl", "warn"); err == nil || !strings.Contains(err.Error(), `did you mean "log.level"`) {
		t.Errorf("unknown key err: %v", err)
	}
	if _, err := runCfg(t, "", "config", "set", "log.level", "loud"); err == nil || !strings.Contains(err.Error(), "one of debug") {
		t.Errorf("bad value err: %v", err)
	}
	t.Setenv("GOOSE_LOG_LEVEL", "error")
	if out := mustRun(t, "", "config", "set", "log.level", "info"); !strings.Contains(out, "GOOSE_LOG_LEVEL") {
		t.Errorf("override warning missing: %q", out)
	}
	if out := mustRun(t, "", "config", "unset", "log.level"); !strings.Contains(out, "-> info (default)") {
		t.Errorf("unset: %q", out)
	}
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v", fi.Mode().Perm())
	}
}

func TestConfigUnknownKeyWarningAndRepair(t *testing.T) {
	_, path := cfgEnv(t)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("log:\n  levl: debug\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if out := mustRun(t, "", "config", "list"); !strings.Contains(out, `did you mean "log.level"`) {
		t.Errorf("list lacks warning:\n%s", out)
	}
	if out := mustRun(t, "", "version"); !strings.Contains(out, `unknown key "log.levl"`) {
		t.Errorf("version lacks warning:\n%s", out)
	}
	// An invalid value must still allow `config set` to repair it.
	if err := os.WriteFile(path, []byte("log:\n  level: loud\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := runCfg(t, "", "version"); err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("version err: %v", err)
	}
	mustRun(t, "", "config", "set", "log.level", "info")
	mustRun(t, "", "version")
}

func TestConfigCompletion(t *testing.T) {
	cfgEnv(t)
	out := mustRun(t, "", "__complete", "config", "get", "log.")
	if !strings.Contains(out, "log.level") || !strings.Contains(out, "Minimum log severity") {
		t.Errorf("key completion:\n%s", out)
	}
	out = mustRun(t, "", "__complete", "config", "set", "session.hardening", "")
	if !strings.Contains(out, "hardened") || strings.Contains(out, "debug") {
		t.Errorf("enum completion:\n%s", out)
	}
	if out = mustRun(t, "", "__complete", "config", "set", "session.allowSpectators", ""); !strings.Contains(out, "true") {
		t.Errorf("bool completion:\n%s", out)
	}
	if out = mustRun(t, "", "completion", "bash"); !strings.Contains(out, "bash completion") {
		t.Errorf("completion command missing:\n%.200s", out)
	}
}

func TestConfigEdit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell editor stub")
	}
	_, path := cfgEnv(t)
	script := func(body string) string {
		p := filepath.Join(t.TempDir(), "ed.sh")
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", script(`printf 'log:\n  level: warn\n' > "$1"`))
	mustRun(t, "", "config", "edit")
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "warn") {
		t.Errorf("edit not saved: %s", data)
	}
	t.Setenv("VISUAL", script(`printf 'log:\n  level: loud\n' > "$1"`))
	if _, err := runCfg(t, "", "config", "edit"); err == nil || !strings.Contains(err.Error(), "log.level") {
		t.Errorf("invalid edit err: %v", err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "warn") {
		t.Errorf("old config lost: %s", data)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	if _, err := runCfg(t, "", "config", "edit"); err == nil || !strings.Contains(err.Error(), "EDITOR") {
		t.Errorf("no-editor err: %v", err)
	}
}

func TestSetTokenValidation(t *testing.T) {
	dataDir, _ := cfgEnv(t)
	kc := keychain.NewFile(dataDir)
	key := provisionfeat.TokenKey("fakecloud")

	out, err := runCfg(t, "bad\n", "config", "set-token", "fakecloud")
	if err == nil || !strings.Contains(out, "visit the fakecloud console") {
		t.Fatalf("rejected token: err=%v out=%s", err, out)
	}
	if _, err := kc.Get(key); err == nil {
		t.Error("rejected token was stored")
	}
	if _, err := runCfg(t, "flaky\n", "config", "set-token", "fakecloud"); err == nil || !strings.Contains(err.Error(), "--no-validate") {
		t.Errorf("flaky err: %v", err)
	}
	mustRun(t, "good\n", "config", "set-token", "fakecloud")
	if tok, _ := kc.Get(key); tok != "good" {
		t.Errorf("stored = %q", tok)
	}
	mustRun(t, "bad\n", "config", "set-token", "fakecloud", "--no-validate")
	if tok, _ := kc.Get(key); tok != "bad" {
		t.Errorf("unchecked stored = %q", tok)
	}
	if out, err := runCfg(t, "", "config", "set-token", "fakecloud"); err == nil || !strings.Contains(out, "fakecloud console") {
		t.Errorf("empty stdin should show guidance: %v %s", err, out)
	}
}

func TestTokensListAndDelete(t *testing.T) {
	dataDir, _ := cfgEnv(t)
	kc := keychain.NewFile(dataDir)
	_ = kc.Set(provisionfeat.TokenKey("fakecloud"), "super-secret")
	out := mustRun(t, "", "config", "tokens", "list")
	if strings.Contains(out, "super-secret") || !strings.Contains(out, "fakecloud") || !strings.Contains(out, "yes") {
		t.Errorf("list:\n%s", out)
	}
	out = mustRun(t, "n\n", "config", "tokens", "delete", "fakecloud")
	if _, err := kc.Get(provisionfeat.TokenKey("fakecloud")); err != nil || !strings.Contains(out, "Aborted") {
		t.Errorf("declined delete removed token: %v %s", err, out)
	}
	mustRun(t, "y\n", "config", "tokens", "delete", "fakecloud")
	if _, err := kc.Get(provisionfeat.TokenKey("fakecloud")); err == nil {
		t.Error("token survived confirmed delete")
	}
	_ = kc.Set(provisionfeat.TokenKey("fakecloud"), "x")
	mustRun(t, "", "config", "tokens", "delete", "fakecloud", "--yes")
	if out := mustRun(t, "", "config", "tokens", "delete", "fakecloud", "--yes"); !strings.Contains(out, "No fakecloud token") {
		t.Errorf("absent: %s", out)
	}
	if _, err := runCfg(t, "", "config", "tokens", "delete", "nope", "--yes"); err == nil {
		t.Error("unknown provider accepted")
	}
}
