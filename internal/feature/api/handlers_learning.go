package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) ListMyAbilities(w http.ResponseWriter, r *http.Request) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	list, err := s.learning.ListAbilities(r.Context(), p.PlayerID)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) ActivateAbility(w http.ResponseWriter, r *http.Request, abilityId api.AbilityId, params api.ActivateAbilityParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	p := httpx.GetPrincipal(r.Context())
	// Abilities have real effects (FR-68); the learning service's inert
	// fallback only serves servers built without the abilities engine.
	var res api.AbilityResult
	var err error
	if s.abilities != nil {
		res, err = s.abilities.Activate(r.Context(), p.PlayerID, abilityId)
	} else {
		res, err = s.learning.ActivateAbility(r.Context(), p.PlayerID, abilityId)
	}
	httpx.Respond(w, http.StatusOK, res, err)
}

func (s *Server) FormMentorship(w http.ResponseWriter, r *http.Request, params api.FormMentorshipParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.MentorshipRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	m, err := s.learning.FormMentorship(r.Context(), p.PlayerID, req)
	httpx.Respond(w, http.StatusCreated, m, err)
}

func (s *Server) ListMentorships(w http.ResponseWriter, r *http.Request) {
	p := httpx.GetPrincipal(r.Context())
	playerID := p.PlayerID
	if p.IsHost() {
		playerID = ""
	}
	list, err := s.learning.ListMentorships(r.Context(), playerID)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) HandoffTask(w http.ResponseWriter, r *http.Request, mentorshipId api.MentorshipId) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.HandoffRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	m, err := s.learning.Handoff(r.Context(), mentorshipId, req)
	httpx.Respond(w, http.StatusOK, m, err)
}

func (s *Server) EndMentorship(w http.ResponseWriter, r *http.Request, mentorshipId api.MentorshipId) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	err := s.learning.EndMentorship(r.Context(), mentorshipId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}

func (s *Server) GetQuiz(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetQuizParams) {
	q, err := s.learning.Quiz(r.Context(), runId, params.Phase)
	httpx.Respond(w, http.StatusOK, q, err)
}

func (s *Server) SubmitQuizAnswers(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.SubmitQuizAnswersParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.QuizAnswersRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	res, err := s.learning.SubmitQuiz(r.Context(), runId, p.PlayerID, req)
	httpx.Respond(w, http.StatusOK, res, err)
}

func (s *Server) GiveFeedback(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	p := httpx.GetPrincipal(r.Context())
	if !p.IsHost() && p.Kind != api.PrincipalInstructor {
		httpx.WriteError(w, apperr.Forbidden("feedback requires the instructor or host principal"))
		return
	}
	var req api.FeedbackRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	f, err := s.learning.GiveFeedback(r.Context(), runId, p.PlayerID, req)
	httpx.Respond(w, http.StatusCreated, f, err)
}

func (s *Server) ListFeedback(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	list, err := s.learning.ListFeedback(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) ClaimSecretProgress(w http.ResponseWriter, r *http.Request, objectiveId api.ObjectiveId) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.SecretProgressRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	o, err := s.learning.ClaimSecretProgress(r.Context(), p.PlayerID, objectiveId, req)
	httpx.Respond(w, http.StatusOK, o, err)
}

func (s *Server) GetSabotageReport(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	rep, err := s.learning.SabotageReport(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, rep, err)
}

func (s *Server) RevealSaboteur(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	err := s.runs.RevealSaboteur(r.Context(), runId)
	httpx.Respond(w, http.StatusNoContent, nil, err)
}
