package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) GetStoryState(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetStoryStateParams) {
	st, err := s.story.StoryState(r.Context(), runId, httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, st, err)
}

func (s *Server) CreateDeclaration(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.CreateDeclarationParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.DeclarationRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	d, err := s.story.CreateDeclaration(r.Context(), runId, p.PlayerID, req)
	httpx.Respond(w, http.StatusCreated, d, err)
}

func (s *Server) ListDeclarations(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.ListDeclarationsParams) {
	list, err := s.story.ListDeclarations(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) RequestHint(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.RequestHintParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.HintRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	h, err := s.story.RequestHint(r.Context(), runId, p.PlayerID, req)
	httpx.Respond(w, http.StatusCreated, h, err)
}

func (s *Server) ListHints(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	list, err := s.story.ListHints(r.Context(), runId, httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) PostMessage(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.MessageRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	displayName := p.PlayerID
	if pl, err := s.players.Get(r.Context(), p.PlayerID); err == nil {
		displayName = pl.DisplayName
	}
	m, err := s.story.PostMessage(r.Context(), runId, p.PlayerID, displayName, req)
	httpx.Respond(w, http.StatusCreated, m, err)
}

func (s *Server) ListMessages(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.ListMessagesParams) {
	list, err := s.story.ListMessages(r.Context(), runId, "", httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, list, err)
}

func (s *Server) CastVote(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.CastVoteParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.VoteRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	p := httpx.GetPrincipal(r.Context())
	tally, err := s.story.CastVote(r.Context(), runId, p.PlayerID, req)
	httpx.Respond(w, http.StatusOK, tally, err)
}

func (s *Server) GetVoteTally(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	tally, err := s.story.VoteTally(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, tally, err)
}
