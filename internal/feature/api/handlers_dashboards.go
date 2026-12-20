package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) GetStageDashboard(w http.ResponseWriter, r *http.Request, params api.GetStageDashboardParams) {
	d, err := s.dashboards.Stage(r.Context(), httpx.GetPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSONCached(w, r, http.StatusOK, d)
}

func (s *Server) GetHostDashboard(w http.ResponseWriter, r *http.Request, params api.GetHostDashboardParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	d, err := s.dashboards.Host(r.Context())
	httpx.Respond(w, http.StatusOK, d, err)
}

func (s *Server) GetLeaderboard(w http.ResponseWriter, r *http.Request, params api.GetLeaderboardParams) {
	scope := "session"
	if params.Scope != nil {
		scope = string(*params.Scope)
	}
	moduleSlug := ""
	if params.ModuleSlug != nil {
		moduleSlug = *params.ModuleSlug
	}
	lb, err := s.dashboards.Leaderboard(r.Context(), scope, moduleSlug, httpx.ParseLimit(params.Limit))
	httpx.Respond(w, http.StatusOK, lb, err)
}
