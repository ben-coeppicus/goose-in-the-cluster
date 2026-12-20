package cliui

import (
	"bytes"
	"strings"
	"testing"
)

func TestConfirmDefaultsNo(t *testing.T) {
	var out bytes.Buffer
	for in, want := range map[string]bool{"\n": false, "y\n": true, "YES\n": true, "no\n": false, "": false} {
		got, err := Confirm(strings.NewReader(in), &out, "ok?")
		if err != nil || got != want {
			t.Fatalf("Confirm(%q)=%v,%v want %v", in, got, err, want)
		}
	}
}

func TestChooseNoDefault(t *testing.T) {
	var out bytes.Buffer
	got, err := Choose(strings.NewReader("maybe\nYes\n"), &out, "metrics", "yes", "no")
	if err != nil || got != "yes" {
		t.Fatalf("got %q,%v", got, err)
	}
	if _, err := Choose(strings.NewReader("\n"), &out, "metrics", "yes", "no"); err == nil {
		t.Fatal("expected error on EOF without a choice")
	}
}

func TestTableAndMarkdown(t *testing.T) {
	var b bytes.Buffer
	Table(&b, []string{"A", "B"}, [][]string{{"1", "2"}})
	if !strings.Contains(b.String(), "1") {
		t.Fatal("table missing row")
	}
	b.Reset()
	if err := Markdown(&b, "# hi"); err != nil || b.Len() == 0 {
		t.Fatal("markdown failed")
	}
}
