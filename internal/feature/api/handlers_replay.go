package apiserver

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (s *Server) GetDebrief(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetDebriefParams) {
	scope := "flock"
	if params.Scope != nil {
		scope = string(*params.Scope)
	}
	playerID := ""
	if params.PlayerId != nil {
		playerID = *params.PlayerId
	}
	d, err := s.runs.Debrief(r.Context(), runId, scope, playerID)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	if params.Format != nil && string(*params.Format) == "md" {
		w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(debriefMarkdown(d)))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, d)
}

func (s *Server) GetReplay(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetReplayParams) {
	cursor := ""
	if params.Cursor != nil {
		cursor = *params.Cursor
	}
	trail, err := s.runs.Replay(r.Context(), runId, cursor, httpx.ParseLimit(params.Limit))
	httpx.Respond(w, http.StatusOK, trail, err)
}

func (s *Server) GetTrail(w http.ResponseWriter, r *http.Request, runId api.RunId, params api.GetTrailParams) {
	offset := 0
	if params.Cursor != nil {
		offset = httpx.ParseSeqCursor(params.Cursor)
	}
	trail, err := s.runs.Trail(r.Context(), runId, offset, httpx.ParseLimit(params.Limit), httpx.GetPrincipal(r.Context()))
	httpx.Respond(w, http.StatusOK, trail, err)
}

func (s *Server) UnmaskTrailEntry(w http.ResponseWriter, r *http.Request, runId api.RunId, seq api.TrailSeq, params api.UnmaskTrailEntryParams) {
	if !httpx.RequirePlayer(w, r) {
		return
	}
	var req api.UnmaskRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	res, err := s.runs.Unmask(r.Context(), runId, seq, req)
	httpx.Respond(w, http.StatusOK, res, err)
}

func (s *Server) SnapshotRun(w http.ResponseWriter, r *http.Request, runId api.RunId) {
	if !httpx.RequireHost(w, r) {
		return
	}
	snap, err := s.runs.Snapshot(r.Context(), runId)
	httpx.Respond(w, http.StatusOK, snap, err)
}

func (s *Server) ResumeRunFromSnapshot(w http.ResponseWriter, r *http.Request, params api.ResumeRunFromSnapshotParams) {
	if !httpx.RequireHost(w, r) {
		return
	}
	var req api.RunResumeRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	run, err := s.runs.ResumeFromSnapshot(r.Context(), req)
	httpx.Respond(w, http.StatusCreated, run, err)
}

func (s *Server) CompareRuns(w http.ResponseWriter, r *http.Request, params api.CompareRunsParams) {
	cmp, err := s.runs.Compare(r.Context(), params.Ids)
	httpx.Respond(w, http.StatusOK, cmp, err)
}

func debriefMarkdown(d api.Debrief) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Debrief — run %s\n\n", d.RunId)
	fmt.Fprintf(&b, "> %s\n\n", d.Summary.Text)
	for _, sec := range d.Sections {
		fmt.Fprintf(&b, "## %s\n\n%s\n\n", sec.Title, sec.Body)
	}
	if len(d.Lessons) > 0 {
		b.WriteString("## Lessons\n\n")
		for _, l := range d.Lessons {
			fmt.Fprintf(&b, "- %s\n", l)
		}
	}
	return b.String()
}
