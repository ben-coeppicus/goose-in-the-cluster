package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryComplete(t *testing.T) {
	for _, s := range Specs() {
		if s.Description == "" {
			t.Errorf("%s has no description", s.Key)
		}
		if s.Type == TypeEnum && (len(s.Enum) == 0 || !contains(s.Enum, s.Default)) {
			t.Errorf("%s default %q not in enum %v", s.Key, s.Default, s.Enum)
		}
		if s.Default != "" {
			if err := ValidateValue(s.Key, s.Default); err != nil {
				t.Errorf("default invalid: %v", err)
			}
		}
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

func TestSuggest(t *testing.T) {
	for in, want := range map[string]string{
		"log.levl": KeyLogLevel, "level": KeyLogLevel, "session.clusterpath": KeySessionClusterPath,
		"daemon.adr": KeyDaemonAddr, "zzzzzzzzzz": "",
	} {
		if got := Suggest(in); got != want {
			t.Errorf("Suggest(%q) = %q, want %q", in, got, want)
		}
	}
	if err := ValidateKey("log.levl"); err == nil || !strings.Contains(err.Error(), `did you mean "log.level"`) {
		t.Errorf("error lacks suggestion: %v", err)
	}
}

func TestValidateValueTypes(t *testing.T) {
	bad := map[string]string{
		KeyLogLevel: "loud", KeySessionAllowSpectators: "maybe", KeyDaemonAddr: "nope",
		KeyOIDCIssuer: "not a url", KeySessionLanguage: "English", KeyMetricsCollector: "log",
	}
	for k, v := range bad {
		if err := ValidateValue(k, v); err == nil {
			t.Errorf("%s=%q accepted", k, v)
		}
	}
	for k, v := range map[string]string{KeyDaemonAddr: ":7777", KeyOIDCIssuer: "https://sso.example", KeySessionLanguage: "pt-BR", KeySessionAllowSpectators: "false"} {
		if err := ValidateValue(k, v); err != nil {
			t.Errorf("%s=%q rejected: %v", k, v, err)
		}
	}
}

func TestSetAtomicPermsAndOld(t *testing.T) {
	dir := isolate(t)
	old, err := SetOld(nil, KeyLogLevel, "debug")
	if err != nil || old != "" {
		t.Fatalf("first set: %q %v", old, err)
	}
	old, err = SetOld(nil, KeyLogLevel, "warn")
	if err != nil || old != "debug" {
		t.Fatalf("second set old=%q err=%v", old, err)
	}
	path := filepath.Join(dir, AppDir, FileName)
	fi, _ := os.Stat(path)
	if fi.Mode().Perm() != 0o600 {
		t.Errorf("file mode %v, want 0600", fi.Mode().Perm())
	}
	di, _ := os.Stat(filepath.Dir(path))
	if di.Mode().Perm() != 0o700 {
		t.Errorf("dir mode %v, want 0700", di.Mode().Perm())
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("temp files left behind: %v", entries)
	}
	// camelCase keys keep their case on disk.
	if err := Set(nil, KeySessionClusterPath, "provisioned"); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "clusterPath: provisioned") {
		t.Errorf("file:\n%s", data)
	}
	if err := Set(nil, KeySessionAllowSpectators, "false"); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(nil)
	if err != nil || cfg.Session.AllowSpectators || cfg.Session.ClusterPath != "provisioned" {
		t.Errorf("cfg=%+v err=%v", cfg, err)
	}
}

func TestEntriesSources(t *testing.T) {
	dir := isolate(t)
	path := writeFile(t, dir, "log:\n  format: text\ndaemon:\n  addr: ':9999'\n")
	t.Setenv("GOOSE_DAEMON_ADDR", ":1111")
	fs := flagSet(t, map[string]string{"log-level": "warn"})
	entries, err := Entries(fs)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Entry{}
	for _, e := range entries {
		got[e.Spec.Key] = e
	}
	if e := got[KeyLogLevel]; e.Source != SourceFlag || e.Value != "warn" {
		t.Errorf("log.level = %+v", e)
	}
	if e := got[KeyDaemonAddr]; e.Source != SourceEnv || e.Value != ":1111" || e.Origin != "GOOSE_DAEMON_ADDR" {
		t.Errorf("daemon.addr = %+v", e)
	}
	if e := got[KeyLogFormat]; e.Source != SourceFile || e.Origin != path {
		t.Errorf("log.format = %+v", e)
	}
	if e := got[KeyDBPath]; e.Source != SourceDefault {
		t.Errorf("db.path = %+v", e)
	}
}

func TestUnknownKeys(t *testing.T) {
	dir := isolate(t)
	writeFile(t, dir, "log:\n  levl: debug\nbogus: 1\n")
	u, err := Unknown(nil)
	if err != nil || len(u) != 2 {
		t.Fatalf("unknown = %v %v", u, err)
	}
	if u[1].Key != "log.levl" || u[1].Suggestion != KeyLogLevel {
		t.Errorf("unknown = %+v", u)
	}
}

func TestLoadErrorNamesFileAndKey(t *testing.T) {
	dir := isolate(t)
	path := writeFile(t, dir, "log:\n  level: loud\n")
	_, err := Load(nil)
	if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "log.level") {
		t.Fatalf("err = %v", err)
	}
	writeFile(t, dir, "log: [unclosed\n")
	if _, err := Load(nil); err == nil || !strings.Contains(err.Error(), path) {
		t.Fatalf("syntax err = %v", err)
	}
}

func TestSecretRedaction(t *testing.T) {
	if Redact("oidc.clientSecret", "x") != Redacted || Redact("oidc.clientSecret", "") != "" {
		t.Error("secret not redacted")
	}
	if Redact(KeyLogLevel, "debug") != "debug" {
		t.Error("non-secret redacted")
	}
}

func TestWriteRawKeepsOldOnInvalid(t *testing.T) {
	dir := isolate(t)
	path := writeFile(t, dir, "log:\n  level: debug\n")
	if err := WriteRaw(nil, []byte("log:\n  level: loud\n")); err == nil {
		t.Fatal("invalid accepted")
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "debug") {
		t.Errorf("old file lost: %s", data)
	}
	if err := WriteRaw(nil, []byte("log:\n  level: warn\n")); err != nil {
		t.Fatal(err)
	}
}
