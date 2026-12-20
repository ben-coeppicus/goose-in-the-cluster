package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListCampaigns(w http.ResponseWriter, r *http.Request) {
	list, err := s.campaigns.List(r.Context())
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) GetCampaign(w http.ResponseWriter, r *http.Request, slug api.CampaignSlug, params api.GetCampaignParams) {
	c, err := s.campaigns.Get(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, c, err)
}

func (s *Server) GetCampaignState(w http.ResponseWriter, r *http.Request, slug api.CampaignSlug, params api.GetCampaignStateParams) {
	st, err := s.campaigns.State(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, st, err)
}

func (s *Server) AdvanceCampaign(w http.ResponseWriter, r *http.Request, slug api.CampaignSlug) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.CampaignAdvanceRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	st, err := s.campaigns.Advance(r.Context(), slug, req)
	httpx.Respond(w, http.StatusOK, st, err)
}

func (s *Server) ExportCampaignState(w http.ResponseWriter, r *http.Request, slug api.CampaignSlug) {
	exp, err := s.campaigns.ExportState(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, exp, err)
}

func (s *Server) GetCampaignStandings(w http.ResponseWriter, r *http.Request, slug api.CampaignSlug) {
	st, err := s.campaigns.Standings(r.Context(), slug)
	httpx.Respond(w, http.StatusOK, st, err)
}
