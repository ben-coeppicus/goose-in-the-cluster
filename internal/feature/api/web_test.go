package apiserver

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/go-chi/chi/v5"
)

func docSite() fstest.MapFS {
	return fstest.MapFS{
		"index.html":                  {Data: []byte("home")},
		"de.html":                     {Data: []byte("de home")},
		"get-started.html":            {Data: []byte("get started")},
		"de/get-started.html":         {Data: []byte("de get started")},
		"world/modules/x/index.html":  {Data: []byte("x index")},
		"get-started/__data.json":     {Data: []byte("{}")},
		"_app/immutable/entry/app.js": {Data: []byte("js")},
		"404.html":                    {Data: []byte("not found page")},
	}
}

func get(t *testing.T, h http.Handler, path string) (int, string) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec.Code, strings.TrimSpace(rec.Body.String())
}

func TestMountPrerendered(t *testing.T) {
	r := chi.NewRouter()
	mountPrerendered(r, "/doc", docSite())

	cases := []struct {
		path string
		code int
		body string
	}{
		{"/doc/", 200, "home"},
		{"/doc", 200, "home"},
		{"/doc/get-started", 200, "get started"},
		{"/doc/get-started/", 200, "get started"},
		{"/doc/de", 200, "de home"},
		{"/doc/de/get-started", 200, "de get started"},
		{"/doc/world/modules/x", 200, "x index"},
		{"/doc/get-started/__data.json", 200, "{}"},
		{"/doc/_app/immutable/entry/app.js", 200, "js"},
		{"/doc/nope/at-all", 404, "not found page"},
	}
	for _, c := range cases {
		code, body := get(t, r, c.path)
		if code != c.code || body != c.body {
			t.Errorf("%s: got %d %q, want %d %q", c.path, code, body, c.code, c.body)
		}
	}
}
