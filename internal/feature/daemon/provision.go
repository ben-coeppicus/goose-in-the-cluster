package daemon

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) previewProvisioning(w http.ResponseWriter, r *http.Request) {
	if s.d.Provision == nil {
		httpx.WriteError(w, notConfigured("provisioning"))
		return
	}
	var req api.ProvisionPreviewRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	pv, err := s.d.Provision.Preview(r.Context(), req)
	httpx.Respond(w, http.StatusOK, pv, err)
}

func (s *Server) provisionCluster(w http.ResponseWriter, r *http.Request) {
	if s.d.Provision == nil {
		httpx.WriteError(w, notConfigured("provisioning"))
		return
	}
	var req api.ProvisionRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	job, err := s.d.Provision.Provision(r.Context(), req)
	httpx.Respond(w, http.StatusAccepted, job, err)
}

func (s *Server) getProvisionJob(w http.ResponseWriter, r *http.Request) {
	if s.d.Provision == nil {
		httpx.WriteError(w, notConfigured("provisioning"))
		return
	}
	job, err := s.d.Provision.GetJob(r.Context(), chi.URLParam(r, "jobId"))
	httpx.Respond(w, http.StatusOK, job, err)
}

func (s *Server) destroyProvisionedCluster(w http.ResponseWriter, r *http.Request) {
	if s.d.Provision == nil {
		httpx.WriteError(w, notConfigured("provisioning"))
		return
	}
	job, err := s.d.Provision.Destroy(r.Context(), chi.URLParam(r, "jobId"))
	httpx.Respond(w, http.StatusAccepted, job, err)
}
