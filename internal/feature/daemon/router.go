package daemon

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
)

// Router builds the localhost HTTP handler: the /local section, a health
// probe, the 1:1 operator proxy, and the goose-player static site.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Route("/api/v1/local", func(r chi.Router) {
		r.Get("/state", s.getState)

		r.Get("/readiness", s.getReadiness)
		r.Post("/readiness", s.runReadiness)

		r.Get("/profile", s.getProfile)
		r.Put("/profile", s.updateProfile)
		r.Patch("/profile", s.updateProfile)
		r.Delete("/profile", s.deleteProfile)
		r.Get("/profile/export", s.exportProfile)

		r.Get("/sessions", s.listSessions)

		r.Get("/operator", s.getOperator)
		r.Delete("/operator", s.undeployOperator)
		r.Post("/operator/deploy", s.deployOperator)

		r.Post("/content/validate", s.validateContent)

		r.Post("/provision/preview", s.previewProvisioning)
		r.Post("/provision", s.provisionCluster)
		r.Get("/provision/jobs/{jobId}", s.getProvisionJob)
		r.Post("/provision/jobs/{jobId}/destroy", s.destroyProvisionedCluster)

		// Unknown /local paths are never forwarded to the operator.
		r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
			httpx.WriteError(w, apperr.NotFound(apperr.CodeNotFound, "unknown local endpoint"))
		})
	})
	r.Handle("/api/v1/*", s.proxyHandler())
	// goose-player static site (placeholder until `task embed`).
	r.Handle("/*", http.FileServer(http.FS(s.player)))
	return r
}

// notConfigured is the 503 for endpoints whose dependency was not wired.
func notConfigured(what string) error {
	return apperr.New(http.StatusServiceUnavailable, apperr.CodeNotConfigured, what+" is not configured in this goose process")
}
