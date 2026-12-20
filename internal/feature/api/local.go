package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// The /local/* surface belongs to the CLI background process, never the
// operator (doc/api.md). The routes exist on the generated interface but are
// refused here with a clean 404.

func localRefused(w http.ResponseWriter) {
	httpx.WriteError(w, apperr.New(http.StatusNotFound, apperr.CodeNotAvailable,
		"the /local surface is served by the goose background process, not the operator"))
}

func (s *Server) GetLocalState(w http.ResponseWriter, r *http.Request)       { localRefused(w) }
func (s *Server) GetLocalReadiness(w http.ResponseWriter, r *http.Request)   { localRefused(w) }
func (s *Server) RunLocalReadiness(w http.ResponseWriter, r *http.Request)   { localRefused(w) }
func (s *Server) GetLocalProfile(w http.ResponseWriter, r *http.Request)     { localRefused(w) }
func (s *Server) UpdateLocalProfile(w http.ResponseWriter, r *http.Request)  { localRefused(w) }
func (s *Server) DeleteLocalProfile(w http.ResponseWriter, r *http.Request)  { localRefused(w) }
func (s *Server) ExportLocalProfile(w http.ResponseWriter, r *http.Request)  { localRefused(w) }
func (s *Server) ListLocalSessions(w http.ResponseWriter, r *http.Request)   { localRefused(w) }
func (s *Server) PreviewProvisioning(w http.ResponseWriter, r *http.Request) { localRefused(w) }
func (s *Server) ProvisionCluster(w http.ResponseWriter, r *http.Request, params api.ProvisionClusterParams) {
	localRefused(w)
}
func (s *Server) GetProvisionJob(w http.ResponseWriter, r *http.Request, jobId api.JobId) {
	localRefused(w)
}
func (s *Server) DestroyProvisionedCluster(w http.ResponseWriter, r *http.Request, jobId api.JobId) {
	localRefused(w)
}
func (s *Server) GetLocalOperator(w http.ResponseWriter, r *http.Request) { localRefused(w) }
func (s *Server) UndeployOperator(w http.ResponseWriter, r *http.Request) { localRefused(w) }
func (s *Server) DeployOperator(w http.ResponseWriter, r *http.Request, params api.DeployOperatorParams) {
	localRefused(w)
}
func (s *Server) ValidateLocalContent(w http.ResponseWriter, r *http.Request) { localRefused(w) }
