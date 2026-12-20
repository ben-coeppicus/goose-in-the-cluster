package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) CallHonk(w http.ResponseWriter, r *http.Request, flockId api.FlockId, params api.CallHonkParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.HonkRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	h, err := s.gathering.CallHonk(r.Context(), flockId, req)
	httpx.Respond(w, http.StatusCreated, h, err)
}

func (s *Server) ListHonks(w http.ResponseWriter, r *http.Request, params api.ListHonksParams) {
	list, err := s.gathering.ListHonks(r.Context(), params.Status)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) AnswerHonk(w http.ResponseWriter, r *http.Request, honkId api.HonkId, params api.AnswerHonkParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.HonkAnswerRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	h, err := s.gathering.AnswerHonk(r.Context(), honkId, req)
	httpx.Respond(w, http.StatusOK, h, err)
}

func (s *Server) ListFlags(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	list, err := s.gathering.ListFlags(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) PenalizeFlock(w http.ResponseWriter, r *http.Request, flockId api.FlockId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.PenaltyRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p, err := s.gathering.PenalizeFlock(r.Context(), flockId, req)
	httpx.Respond(w, http.StatusCreated, p, err)
}

func (s *Server) AdjudicateFlag(w http.ResponseWriter, r *http.Request, flagId api.FlagId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.FlagRulingRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	f, err := s.gathering.AdjudicateFlag(r.Context(), flagId, req)
	httpx.Respond(w, http.StatusOK, f, err)
}
