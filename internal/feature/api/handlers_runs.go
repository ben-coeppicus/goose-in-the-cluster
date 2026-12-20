package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListRuns(w http.ResponseWriter, r *http.Request, params api.ListRunsParams) {
	phase, flockID := "", ""
	if params.Phase != nil {
		phase = string(*params.Phase)
	}
	if params.FlockId != nil {
		flockID = *params.FlockId
	}
	list, err := s.runs.List(r.Context(), phase, flockID)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) StartRun(w http.ResponseWriter, r *http.Request, params api.StartRunParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.RunStartRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	run, err := s.runs.Start(r.Context(), req, p.PlayerID)
	httpx.Respond(w, http.StatusCreated, run, err)
}

func (s *Server) GetRun(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetRunParams) {
	run, err := s.runs.Get(r.Context(), runId, httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, run, err)
}

func (s *Server) PauseRun(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.runs.Pause(r.Context(), runId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) ResumeRun(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.runs.Resume(r.Context(), runId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) AdvanceRun(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.RunAdvanceRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.Advance(r.Context(), runId, req)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}
