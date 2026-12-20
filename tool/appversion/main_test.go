package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintsRequestedField(t *testing.T) {
	cases := map[string]string{"version": "2.4.1", "base": "static", "bin": "checkout"}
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

func TestListPrintsAllAppNames(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"--file", "../../apps.yaml", "--list"}, &out); err != nil {
		t.Fatal(err)
	}
	got := strings.Fields(out.String())
	if len(got) != 9 || got[0] != "hello-goose" {
		t.Fatalf("got %v", got)
	}
}
