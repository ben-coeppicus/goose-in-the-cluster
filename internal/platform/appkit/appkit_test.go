package appkit

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestHealthzReflectsReady(t *testing.T) {
	a := New("x", "1")
	if got := get(t, a.Mux(), "/healthz").Code; got != http.StatusServiceUnavailable {
		t.Fatalf("before ready: got %d, want 503", got)
	}
	a.SetReady(true)
	if got := get(t, a.Mux(), "/healthz").Code; got != http.StatusOK {
		t.Fatalf("after ready: got %d, want 200", got)
	}
}

func TestMetricsExposed(t *testing.T) {
	a := New("x", "1")
	body := get(t, a.Mux(), "/metrics").Body.String()
	if !strings.Contains(body, `goose_app_info{app="x",version="1"} 1`) {
		t.Fatalf("metrics missing goose_app_info:\n%s", body)
	}
}

func TestRunShutsDownOnCancel(t *testing.T) {
	a := New("x", "1")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- a.Run(ctx, "127.0.0.1:0") }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v, want nil", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after cancel")
	}
}

func TestSabotageFromEnvAndFile(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	if !Sabotage("").Active() {
		t.Fatal("env GOOSE_SABOTAGE=true should be active")
	}
	t.Setenv("GOOSE_SABOTAGE", "")

	dir := t.TempDir()
	f := Sabotage(dir)
	f.tick = 10 * time.Millisecond
	if f.Active() {
		t.Fatal("should start inactive")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go f.Watch(ctx)
	if err := os.WriteFile(filepath.Join(dir, "GOOSE_SABOTAGE"), []byte("true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for !f.Active() {
		if time.Now().After(deadline) {
			t.Fatal("file flag never became active")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestHealthzFailsWhenSabotagedAndLogsKey(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	var buf bytes.Buffer
	a := New("x", "1")
	a.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	a.Fault = Sabotage("")
	a.SetReady(true)
	if got := get(t, a.Mux(), "/healthz").Code; got != http.StatusServiceUnavailable {
		t.Fatalf("sabotaged healthz: got %d, want 503", got)
	}
	if !strings.Contains(buf.String(), "GOOSE_SABOTAGE") {
		t.Fatalf("log should name the key, got: %s", buf.String())
	}
}

func TestLoadRegistry(t *testing.T) {
	apps, err := LoadRegistry("../../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"hello-goose": "1.0.0", "checkout": "2.4.1", "storefront": "3.1.0",
		"nightly-tidy": "1.2.0", "fleet-registry": "2.0.1", "telemetry-ingest": "1.3.0",
		"telemetry-generator": "1.0.0", "records-service": "2.2.0", "privacy-audit": "1.4.0",
		"cart": "1.0.0", "search": "1.0.0", "payments": "1.0.0", "flash-sale": "1.0.0", "floor-watch": "1.0.0",
		"scheduling": "1.0.0", "patient-portal": "1.0.0", "billing": "1.0.0", "clinic-traffic": "1.0.0",
		"retail-core": "4.0.0", "logistics-api": "2.3.0", "finance-ledger": "1.9.0", "media-stream": "3.2.0",
		"log-shipper": "1.1.0", "nightly-reconcile": "1.0.0", "division-traffic": "1.0.0",
		"factory-dashboard": "1.0.0", "ota-updater": "1.0.0",
	}
	if len(apps) != len(want) {
		t.Fatalf("got %d apps, want %d", len(apps), len(want))
	}
	for _, a := range apps {
		if want[a.Name] != a.Version {
			t.Errorf("%s: version %q, want %q", a.Name, a.Version, want[a.Name])
		}
		wantBase := "static"
		if a.Name == "nightly-tidy" || a.Name == "telemetry-generator" || a.Name == "flash-sale" || a.Name == "floor-watch" || a.Name == "clinic-traffic" || a.Name == "nightly-reconcile" || a.Name == "division-traffic" || a.Name == "ota-updater" {
			wantBase = "shell"
		}
		if a.Base != wantBase {
			t.Errorf("%s: base %q, want %q", a.Name, a.Base, wantBase)
		}
	}
}

func TestRegistryValidateRejectsBadEntries(t *testing.T) {
	cases := map[string][]AppSpec{
		"unknown base":  {{Name: "a", Version: "1", Base: "alpine"}},
		"empty version": {{Name: "a", Version: "", Base: "static"}},
		"empty name":    {{Name: "", Version: "1", Base: "static"}},
		"duplicate":     {{Name: "a", Version: "1", Base: "static"}, {Name: "a", Version: "2", Base: "static"}},
	}
	for name, apps := range cases {
		if err := Validate(apps); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
	if err := Validate([]AppSpec{{Name: "a", Version: "1", Base: "shell"}}); err != nil {
		t.Errorf("valid entry rejected: %v", err)
	}
}

func TestShellAppsDeclareTheBinaryTheModulesInvoke(t *testing.T) {
	apps, err := LoadRegistry("../../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"nightly-tidy": "tidy", "telemetry-generator": "generate", "flash-sale": "traffic", "floor-watch": "traffic", "clinic-traffic": "traffic", "nightly-reconcile": "reconcile", "division-traffic": "traffic", "ota-updater": "ota"}
	for _, a := range apps {
		if got := a.BinName(); a.Base == "shell" && got != want[a.Name] {
			t.Errorf("%s: BinName %q, want %q", a.Name, got, want[a.Name])
		}
		if a.Base == "static" && a.BinName() != a.Name {
			t.Errorf("%s: static apps use the app name as binary, got %q", a.Name, a.BinName())
		}
	}
}

func TestContextEndsWhenRunReturns(t *testing.T) {
	a := New("x", "1")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = a.Run(ctx, "127.0.0.1:0"); close(done) }()
	time.Sleep(50 * time.Millisecond)
	if a.Context().Err() != nil {
		t.Fatal("app context should be live while serving")
	}
	cancel()
	<-done
	if a.Context().Err() == nil {
		t.Fatal("app context should end when Run returns (background loops must stop)")
	}
}

func TestRunLogsSabotageAtStartupNamingTheKey(t *testing.T) {
	t.Setenv("GOOSE_SABOTAGE", "true")
	var buf bytes.Buffer
	a := New("x", "1")
	a.Log = slog.New(slog.NewJSONHandler(&buf, nil))
	a.Fault = Sabotage("")
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { _ = a.Run(ctx, "127.0.0.1:0"); close(done) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	<-done
	if !strings.Contains(buf.String(), "GOOSE_SABOTAGE") {
		t.Fatalf("a sabotaged app must say so at startup (no probe needed), got:\n%s", buf.String())
	}
}
