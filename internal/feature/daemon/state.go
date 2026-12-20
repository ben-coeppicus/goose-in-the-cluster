package daemon

import (
	"net/http"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// State builds the /local/state view: live connection state plus the active
// session's identity.
func (s *Sessions) State(version string) api.LocalState {
	st := api.LocalState{Connection: api.Offline, GooseVersion: version}
	s.mu.Lock()
	defer s.mu.Unlock()
	a := s.active
	if a == nil {
		return st
	}
	st.Connection = a.conn
	url, sid := a.info.OperatorURL, a.info.SessionID
	st.OperatorUrl, st.SessionId = &url, &sid
	if a.info.PlayerID != "" {
		pid := a.info.PlayerID
		st.PlayerId = &pid
	}
	if a.info.OperatorVersion != "" {
		v := a.info.OperatorVersion
		st.OperatorVersion = &v
	}
	if a.joinCode != "" {
		c := a.joinCode
		st.SessionCode = &c
	}
	return st
}

func (s *Server) getState(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, s.sessions.State(s.d.Version))
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	if s.d.Store == nil {
		httpx.WriteError(w, notConfigured("local store"))
		return
	}
	items, err := s.sessions.List(r.Context())
	httpx.Respond(w, http.StatusOK, api.LocalSessionList{Items: items}, err)
}
