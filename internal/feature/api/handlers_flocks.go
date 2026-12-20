package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListFlocks(w http.ResponseWriter, r *http.Request) {
	list, err := s.flocks.List(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) CreateFlock(w http.ResponseWriter, r *http.Request, params api.CreateFlockParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.FlockCreateRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	f, err := s.flocks.Create(r.Context(), req)
	httpx.Respond(w, http.StatusCreated, f, err)
}

func (s *Server) GetFlock(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	f, err := s.flocks.Get(r.Context(), flockId)
	httpx.Respond(w, http.StatusOK, f, err)
}

func (s *Server) UpdateFlock(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.FlockPatch
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	f, err := s.flocks.Update(r.Context(), flockId, req)
	httpx.Respond(w, http.StatusOK, f, err)
}

func (s *Server) DissolveFlock(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.flocks.Dissolve(r.Context(), flockId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) GetFlockGeese(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	geese, err := s.flocks.Geese(r.Context(), flockId)
	httpx.Respond(w, http.StatusOK, geese, err)
}

func (s *Server) AddFlockMember(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.FlockMemberRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	f, err := s.flocks.AddMember(r.Context(), flockId, req.PlayerId)
	httpx.Respond(w, http.StatusOK, f, err)
}

func (s *Server) RemoveFlockMember(w http.ResponseWriter, r *http.Request, flockId api.FlockId, playerId api.PlayerId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	f, err := s.flocks.RemoveMember(r.Context(), flockId, playerId)
	httpx.Respond(w, http.StatusOK, f, err)
}
