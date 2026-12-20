package apiserver

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// StreamEvents is the single SSE stream per session: Last-Event-ID resume,
// topic filtering, principal-filtered visibility (FR-69).
func (s *Server) StreamEvents(w http.ResponseWriter, r *http.Request, params api.StreamEventsParams) {
	p := httpx.GetPrincipal(r.Context())
	var topics []string
	if params.Topics != nil {
		topics = *params.Topics
	}
	lastID := events.LastEventID(r)
	if lastID == "" && params.LastEventID != nil {
		lastID = *params.LastEventID
	}
	s.bus.ServeSSE(w, r, p, topics, lastID)
}
