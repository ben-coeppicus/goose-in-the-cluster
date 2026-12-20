package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) PreviewStaging(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.StagingPreviewRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	preview, err := s.staging.Preview(r.Context(), req)
	httpx.Respond(w, http.StatusOK, preview, err)
}

func (s *Server) ApplyStaging(w http.ResponseWriter, r *http.Request, params api.ApplyStagingParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.StagingApplyRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	job, err := s.staging.Apply(r.Context(), req)
	httpx.Respond(w, http.StatusAccepted, job, err)
}

func (s *Server) GetStagingJob(w http.ResponseWriter, r *http.Request, jobId api.JobId) {
	job, err := s.staging.GetJob(r.Context(), jobId)
	httpx.Respond(w, http.StatusOK, job, err)
}
