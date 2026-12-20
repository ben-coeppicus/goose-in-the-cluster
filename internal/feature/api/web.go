package apiserver

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/web"
)

func webStage() fs.FS { return web.Stage() }
func webDoc() fs.FS   { return web.Doc() }

// mountSite serves an embedded static site under a prefix with SPA fallback to
// index.html for client-side routes.
func mountSite(r chi.Router, prefix string, site fs.FS) {
	fileServer := http.FileServer(http.FS(site))
	r.Route(prefix, func(sub chi.Router) {
		sub.Get("/*", func(w http.ResponseWriter, req *http.Request) {
			upath := strings.TrimPrefix(req.URL.Path, prefix)
			upath = strings.TrimPrefix(upath, "/")
			if upath == "" {
				upath = "index.html"
			}
			if _, err := fs.Stat(site, upath); err != nil {
				// SPA fallback: unknown paths serve index.html.
				req.URL.Path = prefix + "/"
			}
			http.StripPrefix(prefix, fileServer).ServeHTTP(w, req)
		})
	})
}
