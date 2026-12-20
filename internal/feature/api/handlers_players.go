package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListPlayers(w http.ResponseWriter, r *http.Request) {
	list, err := s.players.List(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) GetPlayer(w http.ResponseWriter, r *http.Request, playerId api.PlayerId) {
	pl, err := s.players.Get(r.Context(), playerId)
	httpx.Respond(w, http.StatusOK, pl, err)
}

func (s *Server) GetMe(w http.ResponseWriter, r *http.Request, params api.GetMeParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	pl, err := s.players.Me(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, pl, err)
}

func (s *Server) UpdateMe(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.PlayerPatch
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	pl, err := s.players.UpdateMe(r.Context(), p.PlayerID, req)
	httpx.Respond(w, http.StatusOK, pl, err)
}

func (s *Server) DeleteMyData(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	res, err := s.players.DeleteMyData(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, res, err)
}

func (s *Server) GetMyBriefing(w http.ResponseWriter, r *http.Request, params api.GetMyBriefingParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	b, err := s.players.Briefing(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, b, err)
}

func (s *Server) ExportMyProgression(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	exp, err := s.players.ExportProgression(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, exp, err)
}

func (s *Server) ExportMyData(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	exp, err := s.players.ExportData(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, exp, err)
}

func (s *Server) RequestRoleSwap(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.RoleSwapRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	rr, err := s.players.RequestRoleSwap(r.Context(), p.PlayerID, req)
	httpx.Respond(w, http.StatusCreated, rr, err)
}

func (s *Server) ListRoleRequests(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	list, err := s.players.ListRoleRequests(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) SetPlayerRole(w http.ResponseWriter, r *http.Request, playerId api.PlayerId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.RoleAssignRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	pl, err := s.players.SetRole(r.Context(), playerId, req.Role)
	httpx.Respond(w, http.StatusOK, pl, err)
}

func (s *Server) KickPlayer(w http.ResponseWriter, r *http.Request, playerId api.PlayerId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.players.Kick(r.Context(), playerId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}
