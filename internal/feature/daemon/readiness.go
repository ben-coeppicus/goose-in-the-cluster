package daemon

import (
	"net/http"
	"sync"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// readinessCache remembers the last report so GET is cheap.
type readinessCache struct {
	mu   sync.Mutex
	last *api.ReadinessReport
}

func (s *Server) getReadiness(w http.ResponseWriter, r *http.Request) {
	s.ready.mu.Lock()
	last := s.ready.last
	s.ready.mu.Unlock()
	if last != nil {
		httpx.WriteJSON(w, http.StatusOK, last)
		return
	}
	s.runReadiness(w, r)
}

func (s *Server) runReadiness(w http.ResponseWriter, r *http.Request) {
	if s.d.Readiness == nil {
		httpx.WriteError(w, notConfigured("readiness checker"))
		return
	}
	rep, err := s.d.Readiness.Check(r.Context())
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	s.ready.mu.Lock()
	s.ready.last = &rep
	s.ready.mu.Unlock()
	httpx.WriteJSON(w, http.StatusOK, rep)
}
