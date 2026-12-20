package daemon

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// getOperator reports the deployed operator (goose operator inspect).
func (s *Server) getOperator(w http.ResponseWriter, r *http.Request) {
	if s.d.Deployer == nil {
		httpx.WriteError(w, notConfigured("operator deployer"))
		return
	}
	st, err := s.d.Deployer.Status(r.Context())
	httpx.Respond(w, http.StatusOK, st, err)
}

// deployOperator starts an operator deploy job.
func (s *Server) deployOperator(w http.ResponseWriter, r *http.Request) {
	if s.d.Deployer == nil {
		httpx.WriteError(w, notConfigured("operator deployer"))
		return
	}
	var req api.OperatorDeployRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	job, err := s.d.Deployer.Deploy(r.Context(), req)
	httpx.Respond(w, http.StatusAccepted, job, err)
}

// undeployOperator removes the operator from the cluster.
func (s *Server) undeployOperator(w http.ResponseWriter, r *http.Request) {
	if s.d.Deployer == nil {
		httpx.WriteError(w, notConfigured("operator deployer"))
		return
	}
	if err := s.d.Deployer.Undeploy(r.Context()); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusAccepted)
}
