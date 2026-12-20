package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// IssueClusterCredentials signs the caller's CSR into role-scoped credentials.
func (s *Server) IssueClusterCredentials(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var body api.ClusterCredentialsRequest
	if err := httpx.BindJSON(r, &body); err != nil {
		httpx.WriteError(w, err)
		return
	}
	creds, err := s.access.IssueCredentials(r.Context(), httpx.GetPrincipal(r.Context()), body.Csr)
	httpx.Respond(w, http.StatusOK, creds, err)
}
