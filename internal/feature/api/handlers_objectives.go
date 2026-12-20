package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListObjectives(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.ListObjectivesParams) {
	list, err := s.objectives.List(r.Context(), runId, httpx.GetPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if params.Scope != nil {
		filtered := list[:0]
		for _, o := range list {
			if string(o.Scope) == string(*params.Scope) {
				filtered = append(filtered, o)
			}
		}
		list = filtered
	}
	httpx.WriteJSON(w, http.StatusOK, list)
}

func (s *Server) GetObjective(w http.ResponseWriter, r *http.Request, runId api.RunId, objectiveId api.ObjectiveId, params api.GetObjectiveParams) {
	o, err := s.objectives.Get(r.Context(), runId, objectiveId, httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, o, err)
}
