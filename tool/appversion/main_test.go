package main

import (
	"bytes"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestPrintsRequestedField(t *testing.T) {
	cases := map[string]string{"version": "2.4.1", "base": "static", "bin": "checkout", "base_image": "gcr.io/distroless/static-debian12:nonroot"}
	for field, want := range cases {
		var out bytes.Buffer
		if err := run([]string{"--file", "../../apps.yaml", "--field", field, "checkout"}, &out); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		if got := strings.TrimSpace(out.String()); got != want {
			t.Errorf("%s: got %q, want %q", field, got, want)
		}
	}
}

func TestUnknownAppIsAnError(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--file", "../../apps.yaml", "--field", "version", "nope"}, &out); err == nil {
		t.Fatal("expected error for unknown app")
	}
}

// declaredApps counts the entries in apps.yaml directly, so these tests track
// the file instead of a number somebody has to bump.
func declaredApps(t *testing.T) int {
	t.Helper()
	b, err := os.ReadFile("../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	n := len(regexp.MustCompile(`(?m)^  - \{name:`).FindAll(b, -1))
	if n == 0 {
		t.Fatal("found no apps in apps.yaml")
	}
	return n
}

func TestListPrintsAllAppNames(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--file", "../../apps.yaml", "--list"}, &out); err != nil {
		t.Fatal(err)
	}
	got := strings.Fields(out.String())
	if want := declaredApps(t); len(got) != want || got[0] != "hello-goose" {
		t.Fatalf("got %d apps %v, apps.yaml declares %d", len(got), got, want)
	}
}

func TestMatrixJSONHasEverythingTheWorkflowNeeds(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--file", "../../apps.yaml", "--matrix"}, &out); err != nil {
		t.Fatal(err)
	}
	var m struct {
		Include []struct {
			Name, Version string
			BaseImage     string `json:"base_image"`
			Bin           string
		} `json:"include"`
	}
	if err := json.Unmarshal(out.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out.String())
	}
	if want := declaredApps(t); len(m.Include) != want {
		t.Fatalf("matrix has %d entries, apps.yaml declares %d", len(m.Include), want)
	}
	by := map[string]int{}
	for i, e := range m.Include {
		by[e.Name] = i
	}
	tidy := m.Include[by["nightly-tidy"]]
	if tidy.BaseImage != "busybox:1.37-musl" || tidy.Bin != "tidy" || tidy.Version != "1.2.0" {
		t.Errorf("nightly-tidy entry wrong: %+v", tidy)
	}
	co := m.Include[by["checkout"]]
	if co.BaseImage != "gcr.io/distroless/static-debian12:nonroot" || co.Bin != "app" {
		t.Errorf("checkout entry wrong: %+v", co)
	}
}
