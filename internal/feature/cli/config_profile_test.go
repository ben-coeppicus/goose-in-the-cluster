package cli

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/daemon"
	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
)

func TestProfileDirectModeLifecycle(t *testing.T) {
	dataDir, _ := cfgEnv(t)
	mustRun(t, "", "config", "language", "de")
	out := mustRun(t, "", "config", "profile", "show")
	if !strings.Contains(out, "de") {
		t.Errorf("show:\n%s", out)
	}
	var shown map[string]any
	if err := json.Unmarshal([]byte(mustRun(t, "", "config", "profile", "show", "-o", "json")), &shown); err != nil || shown["language"] != "de" {
		t.Errorf("show json: %v %v", shown, err)
	}

	// Export must never carry keychain tokens.
	_ = keychain.NewFile(dataDir).Set(provisionfeat.TokenKey("hetzner"), "tok-secret-123")
	file := filepath.Join(t.TempDir(), "export.json")
	mustRun(t, "", "config", "profile", "export", "--file", file)
	data, err := os.ReadFile(file)
	if err != nil || strings.Contains(string(data), "tok-secret-123") || !strings.Contains(string(data), `"profile"`) {
		t.Fatalf("export file: %v\n%s", err, data)
	}
	if fi, _ := os.Stat(file); fi.Mode().Perm() != 0o600 {
		t.Errorf("export mode %v", fi.Mode().Perm())
	}
	if out := mustRun(t, "", "config", "profile", "export"); !strings.Contains(out, "exportedAt") {
		t.Errorf("stdout export:\n%s", out)
	}

	// Delete asks first; declining keeps data.
	if out := mustRun(t, "n\n", "config", "profile", "delete"); !strings.Contains(out, "Aborted") {
		t.Errorf("decline:\n%s", out)
	}
	if out := mustRun(t, "", "config", "profile", "show"); !strings.Contains(out, "de") {
		t.Errorf("data lost after declined delete:\n%s", out)
	}
	mustRun(t, "", "config", "profile", "delete", "--yes")
	if out := mustRun(t, "", "config", "profile", "show", "-o", "json"); !strings.Contains(out, `"language": "en"`) {
		t.Errorf("profile not reset:\n%s", out)
	}
}

func TestProfileViaRunningDaemon(t *testing.T) {
	dataDir, _ := cfgEnv(t)
	st, err := localstore.Open(t.Context(), filepath.Join(dataDir, "daemon-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	srv := httptest.NewServer(daemon.NewServer(daemon.Deps{Store: st, Keychain: keychain.NewMemory()}).Router())
	defer srv.Close()
	t.Setenv("GOOSE_DAEMON_ADDR", strings.TrimPrefix(srv.URL, "http://"))

	mustRun(t, "", "config", "language", "de")
	// The daemon's own store holds it; the CLI's direct store was never touched.
	if _, err := os.Stat(filepath.Join(dataDir, "goose.db")); err == nil {
		t.Error("direct store opened although the daemon was up")
	}
	if out := mustRun(t, "", "config", "profile", "show", "-o", "yaml"); !strings.Contains(out, "language: de") {
		t.Errorf("daemon profile:\n%s", out)
	}
	mustRun(t, "", "config", "profile", "delete", "-y")
}

func TestLanguageAndMetricsValidation(t *testing.T) {
	cfgEnv(t)
	if _, err := runCfg(t, "", "config", "language", "Klingon!"); err == nil {
		t.Error("bad language accepted")
	}
	if _, err := runCfg(t, "", "config", "metrics", "maybe"); err == nil || !strings.Contains(err.Error(), "exactly yes or no") {
		t.Errorf("metrics err: %v", err)
	}
}
