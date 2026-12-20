package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) GetClusterVitals(w http.ResponseWriter, r *http.Request) {
	v, err := s.cluster.Vitals(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSONCached(w, r, http.StatusOK, v)
}

func (s *Server) ListClusterInventory(w http.ResponseWriter, r *http.Request, params api.ListClusterInventoryParams) {
	items, err := s.cluster.Inventory(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if params.Namespace != nil {
		filtered := items[:0]
		for _, it := range items {
			if it.Namespace == *params.Namespace {
				filtered = append(filtered, it)
			}
		}
		items = filtered
	}
	httpx.WriteJSON(w, http.StatusOK, items)
}

func (s *Server) GetClusterReadiness(w http.ResponseWriter, r *http.Request) {
	rep, err := s.cluster.Readiness(r.Context())
	httpx.Respond(w, http.StatusOK, rep, err)
}

func (s *Server) ResetCluster(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequireHost(w, r) {
		return
	}
	res, err := s.staging.Reset(r.Context(), "")
	httpx.Respond(w, http.StatusAccepted, res, err)
}

func (s *Server) GetVitalsHistory(w http.ResponseWriter, r *http.Request, params api.GetVitalsHistoryParams) {
	window := "15m"
	if params.Window != nil {
		window = *params.Window
	}
	resolution := 15
	if params.Resolution != nil {
		resolution = *params.Resolution
	}
	h, err := s.cluster.History(r.Context(), window, resolution)
	httpx.Respond(w, http.StatusOK, h, err)
}
