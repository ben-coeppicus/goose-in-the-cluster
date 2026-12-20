package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) GetMetricsConsent(w http.ResponseWriter, r *http.Request) {
	c, err := s.metrics.Consent(r.Context())
	httpx.Respond(w, http.StatusOK, c, err)
}

func (s *Server) SetMetricsConsent(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.MetricsConsentRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	c, err := s.metrics.SetConsent(r.Context(), req)
	httpx.Respond(w, http.StatusOK, c, err)
}

func (s *Server) GetMetricsStatus(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	st, err := s.metrics.Status(r.Context())
	httpx.Respond(w, http.StatusOK, st, err)
}

func (s *Server) GetMetricsCatalog(w http.ResponseWriter, r *http.Request) {
	cat, err := s.metrics.Catalog(r.Context())
	httpx.Respond(w, http.StatusOK, cat, err)
}

func (s *Server) GetMetricsDestination(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	d, err := s.metrics.Destination(r.Context())
	httpx.Respond(w, http.StatusOK, d, err)
}

func (s *Server) SetMetricsDestination(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.MetricsDestination
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	d, err := s.metrics.SetDestination(r.Context(), req)
	httpx.Respond(w, http.StatusOK, d, err)
}

func (s *Server) IngestMetrics(w http.ResponseWriter, r *http.Request) {
	var batch api.MetricsBatch
	if err := httpx.BindJSON(r, &batch); err != nil {
		httpx.WriteError(w, err)
		return
	}
	key := r.Header.Get("X-Goose-Collector-Key")
	res, err := s.metrics.Ingest(r.Context(), key, batch)
	httpx.Respond(w, http.StatusOK, res, err)
}
