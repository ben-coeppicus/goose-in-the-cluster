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

// mountPrerendered serves an embedded prerendered static site (goose-doc)
// under a prefix. Unlike mountSite there is no SPA fallback: clean URLs
// resolve to the prerendered page (`/a/b` -> `a/b.html` or `a/b/index.html`),
// and an unknown path gets the site's 404.html with a real 404 status, so a
// direct hit on a page is never answered with the home page.
func mountPrerendered(r chi.Router, prefix string, site fs.FS) {
	fileServer := http.StripPrefix(prefix, http.FileServer(http.FS(site)))
	r.Route(prefix, func(sub chi.Router) {
		sub.Get("/*", func(w http.ResponseWriter, req *http.Request) {
			upath := strings.Trim(strings.TrimPrefix(req.URL.Path, prefix), "/")
			if name, ok := resolvePrerendered(site, upath); ok {
				if name == upath {
					fileServer.ServeHTTP(w, req)
					return
				}
				// Serve the page file itself; http.FileServer would redirect *.html and index.html.
				serveFile(w, req, site, name)
				return
			}
			if page, err := fs.ReadFile(site, "404.html"); err == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(page)
				return
			}
			http.NotFound(w, req)
		})
	})
}

// resolvePrerendered maps a URL path (no leading slash) to a file in site.
func resolvePrerendered(site fs.FS, upath string) (string, bool) {
	candidates := []string{"index.html"}
	if upath != "" {
		candidates = []string{upath, upath + ".html", upath + "/index.html"}
	}
	for _, c := range candidates {
		if info, err := fs.Stat(site, c); err == nil && !info.IsDir() {
			return c, true
		}
	}
	return "", false
}

func serveFile(w http.ResponseWriter, req *http.Request, site fs.FS, name string) {
	f, err := site.Open(name)
	if err != nil {
		http.NotFound(w, req)
		return
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		http.NotFound(w, req)
		return
	}
	rs, ok := f.(interface {
		Read([]byte) (int, error)
		Seek(int64, int) (int64, error)
	})
	if !ok {
		b, _ := fs.ReadFile(site, name)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(b)
		return
	}
	http.ServeContent(w, req, name, info.ModTime(), rs)
}
