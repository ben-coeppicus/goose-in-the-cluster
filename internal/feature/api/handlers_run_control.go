package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) TuneChaos(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ChaosTuneRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.TuneChaos(r.Context(), runId, req)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) AssistFlock(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.AssistRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.Assist(r.Context(), runId, req)
	httpx.Respond(w, http.StatusAccepted, nil, err)
}

func (s *Server) ResetRun(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	res, err := s.runs.Reset(r.Context(), runId)
	httpx.Respond(w, http.StatusAccepted, res, err)
}

func (s *Server) FireManualIncident(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.FireManualIncidentParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ManualIncidentRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.FireManualIncident(r.Context(), runId, req)
	httpx.Respond(w, http.StatusAccepted, nil, err)
}

func (s *Server) InjectBeat(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.InjectBeatParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ManualBeatRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.InjectBeat(r.Context(), runId, req)
	httpx.Respond(w, http.StatusAccepted, nil, err)
}

func (s *Server) SaveCliffhanger(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.CliffhangerRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.SaveCliffhanger(r.Context(), runId, req)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) MutePlayer(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.MuteRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	err := s.runs.MutePlayer(r.Context(), runId, req)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) UnmutePlayer(w http.ResponseWriter, r *http.Request, runId api.RunId, playerId api.PlayerId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.runs.UnmutePlayer(r.Context(), runId, playerId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) DeleteMessage(w http.ResponseWriter, r *http.Request, runId api.RunId, messageId api.MessageId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.runs.DeleteMessage(r.Context(), runId, messageId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) GetScoreboard(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	run, err := s.runs.Get(r.Context(), runId, httpx.GetPrincipal(r.Context()))
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, run.Scoreboard)
}

func (s *Server) AdjudicateScore(w http.ResponseWriter, r *http.Request, runId api.RunId, playerId api.PlayerId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.ScoreAdjustmentRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	err := s.scoring.Adjudicate(r.Context(), runId, playerId, p.PlayerID, req)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) ListChaosAlerts(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.ListChaosAlertsParams) {
	alerts, err := s.dashboards.Alerts(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, alerts, err)
}
