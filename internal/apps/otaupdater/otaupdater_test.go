package otaupdater

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeRegistry serves five devices and records every PATCH.
func fakeRegistry(t *testing.T, failOn string) (*httptest.Server, *[]string) {
	var mu sync.Mutex
	var patched []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET" && r.URL.Path == "/devices":
			_, _ = w.Write([]byte(`[{"id":"d1"},{"id":"d2","firmware":"3.0.0"},{"id":"d3"},{"id":"d4"},{"id":"d5"}]`))
		case r.Method == "PATCH" && strings.HasPrefix(r.URL.Path, "/devices/"):
			id := strings.TrimPrefix(r.URL.Path, "/devices/")
			if id == failOn {
				http.Error(w, "flash failed", http.StatusInternalServerError)
				return
			}
			var b struct{ Firmware string }
			_ = json.NewDecoder(r.Body).Decode(&b)
			mu.Lock()
			patched = append(patched, id+"="+b.Firmware)
			mu.Unlock()
			_, _ = w.Write([]byte(`{}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &patched
}

func TestRollsOutInBatchesSkippingUpToDateDevices(t *testing.T) {
	srv, patched := fakeRegistry(t, "")
	var out bytes.Buffer
	code := Run(context.Background(), []string{"--registry=" + srv.URL, "--firmware=3.0.0", "--batch=2"}, &out)
	if code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if got := strings.Join(*patched, ","); got != "d1=3.0.0,d3=3.0.0" {
		t.Fatalf("patched %s, want only the first batch of out-of-date devices", got)
	}
}

func TestFailureExitsOneAndNamesTheDevice(t *testing.T) {
	srv, _ := fakeRegistry(t, "d3")
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"--registry=" + srv.URL, "--firmware=3.0.0", "--batch=5"}, &out); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if last := lines[len(lines)-1]; !strings.Contains(last, "d3") {
		t.Fatalf("last log line must name the failing device: %s", last)
	}
}

func TestUnreachableRegistryExitsOne(t *testing.T) {
	if code := Run(context.Background(), []string{"--registry=http://127.0.0.1:1", "--firmware=1"}, &bytes.Buffer{}); code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
}

func TestBadArgumentsExitTwo(t *testing.T) {
	for _, args := range [][]string{
		{"--firmware=1"},
		{"--registry=http://x"},
		{"--registry=http://x", "--firmware=1", "--batch=51"},
		{"--registry=http://x", "--firmware=1", "--batch=0"},
	} {
		if code := Run(context.Background(), args, &bytes.Buffer{}); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}
