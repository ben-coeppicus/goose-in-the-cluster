package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// GetSession returns the session singleton (join code hidden from view tokens).
func (s *Server) GetSession(w http.ResponseWriter, r *http.Request, params api.GetSessionParams) {
	sess, err := s.session.Get(r.Context(), httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, sess, err)
}

// UpdateSession updates settings (host).
func (s *Server) UpdateSession(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.SessionPatch
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	sess, err := s.session.Update(r.Context(), req)
	httpx.Respond(w, http.StatusOK, sess, err)
}

// EndSession ends the session (host, 202).
func (s *Server) EndSession(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	res, err := s.session.End(r.Context())
	httpx.Respond(w, http.StatusAccepted, res, err)
}

// TransferHost hands host to another player (host).
func (s *Server) TransferHost(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.HostTransferRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	resp, err := s.session.TransferHost(r.Context(), req)
	httpx.Respond(w, http.StatusOK, resp, err)
}

// RotateJoinCode rotates a leaked join code (host).
func (s *Server) RotateJoinCode(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	res, err := s.session.RotateJoinCode(r.Context(), s.operatorURL)
	httpx.Respond(w, http.StatusOK, res, err)
}
