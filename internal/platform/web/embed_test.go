package web

import (
	"io/fs"
	"testing"
)

func TestEmbeddedSites(t *testing.T) {
	for _, tc := range []struct {
		name string
		fsys fs.FS
	}{
		{"player", Player()},
		{"stage", Stage()},
		{"doc", Doc()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := fs.ReadFile(tc.fsys, "index.html")
			if err != nil {
				t.Fatalf("read index.html: %v", err)
			}
			if len(data) == 0 {
				t.Fatal("index.html is empty")
			}
		})
	}
}
