package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListChaosPacks(w http.ResponseWriter, r *http.Request, params api.ListChaosPacksParams) {
	list, err := s.extensions.ListChaosPacks(r.Context(), params)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) GetChaosPack(w http.ResponseWriter, r *http.Request, slug api.ChaosPackSlug) {
	p, err := s.extensions.GetChaosPack(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, p, err)
}

func (s *Server) ListScoringVariants(w http.ResponseWriter, r *http.Request) {
	list, err := s.extensions.ListScoringVariants(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) ListSkins(w http.ResponseWriter, r *http.Request, params api.ListSkinsParams) {
	list, err := s.extensions.ListSkins(r.Context(), params)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) ValidateContent(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ValidateContentJSONRequestBody
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	rep, err := s.extensions.ValidateContent(r.Context(), req)
	httpx.Respond(w, http.StatusOK, rep, err)
}
