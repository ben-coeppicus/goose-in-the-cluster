// Package daemon is the player-side background process (FR-5). It serves the
// /local API section on localhost and the goose-player web app. The full
// daemon also proxies the operator API 1:1 and keeps the player live; this
// milestone implements the local provisioning surface it is built around.
package daemon

import (
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/web"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Server serves the local API and goose-player on localhost.
type Server struct {
	provision *provisionfeat.Service
	st        *localstore.Store
	version   string
	player    fs.FS
}

// Deps are the daemon's dependencies.
type Deps struct {
	Provision *provisionfeat.Service
	Store     *localstore.Store
	Version   string
}

// NewServer builds the daemon server.
func NewServer(d Deps) *Server {
	return &Server{provision: d.Provision, st: d.Store, version: d.Version, player: web.Player()}
}

// Router builds the localhost HTTP handler: the /local section, a health
// probe, and the goose-player static site.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	r.Route("/api/v1/local", func(r chi.Router) {
		r.Get("/state", s.getState)
		r.Post("/provision/preview", s.previewProvisioning)
		r.Post("/provision", s.provisionCluster)
		r.Get("/provision/jobs/{jobId}", s.getProvisionJob)
		r.Post("/provision/jobs/{jobId}/destroy", s.destroyProvisionedCluster)
	})
	// goose-player static site (placeholder until `task embed`).
	r.Handle("/*", http.FileServer(http.FS(s.player)))
	return r
}

func (s *Server) getState(w http.ResponseWriter, r *http.Request) {
	state := api.LocalState{Connection: api.Offline, GooseVersion: s.version}
	// Surface the most recent known session, if any, for rejoin context.
	if sessions, err := s.st.Q.ListLocalSessions(r.Context()); err == nil && len(sessions) > 0 {
		sess := sessions[0]
		if sess.Ended == 0 {
			state.Connection = api.Reconnecting
			state.OperatorUrl = &sess.OperatorUrl
			sid := sess.SessionID
			state.SessionId = &sid
			if sess.PlayerID != "" {
				pid := sess.PlayerID
				state.PlayerId = &pid
			}
		}
	}
	httpx.WriteJSON(w, http.StatusOK, state)
}

func (s *Server) previewProvisioning(w http.ResponseWriter, r *http.Request) {
	var req api.ProvisionPreviewRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	pv, err := s.provision.Preview(r.Context(), req)
	httpx.Respond(w, http.StatusOK, pv, err)
}

func (s *Server) provisionCluster(w http.ResponseWriter, r *http.Request) {
	var req api.ProvisionRequest
	if err := httpx.BindJSON(r, &req); err != nil {
		httpx.WriteError(w, err)
		return
	}
	job, err := s.provision.Provision(r.Context(), req)
	httpx.Respond(w, http.StatusAccepted, job, err)
}

func (s *Server) getProvisionJob(w http.ResponseWriter, r *http.Request) {
	job, err := s.provision.GetJob(r.Context(), chi.URLParam(r, "jobId"))
	httpx.Respond(w, http.StatusOK, job, err)
}

func (s *Server) destroyProvisionedCluster(w http.ResponseWriter, r *http.Request) {
	job, err := s.provision.Destroy(r.Context(), chi.URLParam(r, "jobId"))
	httpx.Respond(w, http.StatusAccepted, job, err)
}
