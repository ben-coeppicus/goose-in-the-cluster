package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

// isolate points XDG_CONFIG_HOME at a fresh temp dir so tests never touch
// the real user configuration.
func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	return dir
}

func writeFile(t *testing.T, dir, content string) string {
	t.Helper()
	path := filepath.Join(dir, AppDir, FileName)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func flagSet(t *testing.T, values map[string]string) *pflag.FlagSet {
	t.Helper()
	fs := pflag.NewFlagSet("test", pflag.ContinueOnError)
	fs.String("config", "", "")
	fs.String("log-level", "", "")
	fs.String("log-format", "", "")
	for name, value := range values {
		if err := fs.Set(name, value); err != nil {
			t.Fatal(err)
		}
	}
	return fs
}

func TestLoadDefaults(t *testing.T) {
	isolate(t)
	cfg, err := Load(nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "info" || cfg.Log.Format != "json" {
		t.Errorf("defaults = %+v, want log.level=info log.format=json", cfg.Log)
	}
}

func TestLoadFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, dir, "log:\n  level: debug\n  format: text\n")
	cfg, err := Load(nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "debug" || cfg.Log.Format != "text" {
		t.Errorf("file config = %+v, want debug/text", cfg.Log)
	}
}

func TestEnvOverridesFile(t *testing.T) {
	dir := isolate(t)
	writeFile(t, dir, "log:\n  level: debug\n")
	t.Setenv("GOOSE_LOG_LEVEL", "warn")
	cfg, err := Load(nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "warn" {
		t.Errorf("level = %q, want warn (env beats file)", cfg.Log.Level)
	}
}

func TestFlagOverridesEnv(t *testing.T) {
	isolate(t)
	t.Setenv("GOOSE_LOG_LEVEL", "warn")
	cfg, err := Load(flagSet(t, map[string]string{"log-level": "error"}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "error" {
		t.Errorf("level = %q, want error (flag beats env)", cfg.Log.Level)
	}
}

func TestUnchangedFlagDoesNotOverride(t *testing.T) {
	dir := isolate(t)
	writeFile(t, dir, "log:\n  level: debug\n")
	cfg, err := Load(flagSet(t, nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "debug" {
		t.Errorf("level = %q, want debug (unset flag must not override)", cfg.Log.Level)
	}
}

func TestConfigFlagPath(t *testing.T) {
	isolate(t)
	path := filepath.Join(t.TempDir(), "custom.yaml")
	if err := os.WriteFile(path, []byte("log:\n  level: error\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(flagSet(t, map[string]string{"config": path}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "error" {
		t.Errorf("level = %q, want error from --config file", cfg.Log.Level)
	}
}

func TestLoadInvalidValues(t *testing.T) {
	for _, tc := range []struct{ name, content string }{
		{"level", "log:\n  level: loud\n"},
		{"format", "log:\n  format: yaml\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := isolate(t)
			writeFile(t, dir, tc.content)
			if _, err := Load(nil); err == nil {
				t.Fatal("Load succeeded, want validation error")
			}
		})
	}
}

func TestSetGetRoundTrip(t *testing.T) {
	dir := isolate(t)
	if err := Set(nil, KeyLogLevel, "debug"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, AppDir, FileName)); err != nil {
		t.Fatalf("config file not created: %v", err)
	}
	value, err := Get(nil, KeyLogLevel)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if value != "debug" {
		t.Errorf("Get = %v, want debug", value)
	}
	// A second set must preserve the first key's sibling defaults.
	if err := Set(nil, KeyLogFormat, "text"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	cfg, err := Load(nil)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Log.Level != "debug" || cfg.Log.Format != "text" {
		t.Errorf("config = %+v, want debug/text", cfg.Log)
	}
}

func TestSetDoesNotPersistEnv(t *testing.T) {
	dir := isolate(t)
	t.Setenv("GOOSE_LOG_LEVEL", "warn")
	if err := Set(nil, KeyLogFormat, "text"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, AppDir, FileName))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); strings.Contains(got, "warn") {
		t.Errorf("env override leaked into config file:\n%s", got)
	}
}

func TestSetRejectsUnknownKeyAndBadValue(t *testing.T) {
	isolate(t)
	if err := Set(nil, "log.bogus", "x"); err == nil {
		t.Error("Set accepted unknown key")
	}
	if err := Set(nil, KeyLogLevel, "loud"); err == nil {
		t.Error("Set accepted invalid level")
	}
}

func TestGetRejectsUnknownKey(t *testing.T) {
	isolate(t)
	if _, err := Get(nil, "nope"); err == nil {
		t.Error("Get accepted unknown key")
	}
}

func TestEffective(t *testing.T) {
	isolate(t)
	t.Setenv("GOOSE_LOG_FORMAT", "logfmt")
	settings, err := Effective(nil)
	if err != nil {
		t.Fatalf("Effective: %v", err)
	}
	logSettings, ok := settings["log"].(map[string]any)
	if !ok {
		t.Fatalf("settings = %#v, want nested log map", settings)
	}
	if logSettings["level"] != "info" || logSettings["format"] != "logfmt" {
		t.Errorf("effective = %#v, want info/logfmt", logSettings)
	}
}
