package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
)

// apiVersion is the OpenAPI info.version this operator serves.
const apiVersion = "0.2.0"

// GetHealth is the liveness probe.
func (s *Server) GetHealth(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GetVersion returns version + API compatibility metadata (public, FR-82).
func (s *Server) GetVersion(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"version":    buildinfo.Version,
		"commit":     buildinfo.Commit,
		"apiVersion": apiVersion,
	})
}

// GetReadiness checks cluster access and game state (public, FR-82).
func (s *Server) GetReadiness(w http.ResponseWriter, r *http.Request) {
	rep, err := s.cluster.Readiness(r.Context())
	if err != nil || !rep.Ready {
		httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "not-ready"})
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
