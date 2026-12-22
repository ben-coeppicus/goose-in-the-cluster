// Package apiserver wires the generated chi ServerInterface to the feature
// services. The Server embeds an unimplemented fallback (501) and overrides
// each method with a real handler as features land. /local/* belongs to the
// CLI background process, never the operator, and is refused here.
package apiserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/abilities"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/auth"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/campaigns"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cluster"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/dashboards"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/extensions"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/flocks"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/learning"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/metrics"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/objectives"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/players"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/runs"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/session"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/staging"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/httpx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
)

// Server implements ServerInterface by delegating to feature services. It
// embeds the generated Unimplemented fallback (501); real handlers override it.
type Server struct {
	Unimplemented

	st         *store.Store
	bus        *events.Bus
	auth       *auth.Service
	session    *session.Service
	players    *players.Service
	flocks     *flocks.Service
	content    *content.Service
	cluster    *cluster.Service
	staging    *staging.Service
	runs       *runs.Service
	scoring    *scoring.Service
	metrics    *metrics.Service
	extensions *extensions.Service
	gathering  *gathering.Service
	dashboards *dashboards.Service
	story      *story.Service
	objectives *objectives.Service
	campaigns  *campaigns.Service
	learning   *learning.Service
	access     *access.Service
	abilities  *abilities.Service

	operatorURL string
}

// Deps bundles the feature services the Server delegates to.
type Deps struct {
	Store       *store.Store
	Bus         *events.Bus
	Auth        *auth.Service
	Session     *session.Service
	Players     *players.Service
	Flocks      *flocks.Service
	Content     *content.Service
	Cluster     *cluster.Service
	Staging     *staging.Service
	Runs        *runs.Service
	Scoring     *scoring.Service
	Metrics     *metrics.Service
	Extensions  *extensions.Service
	Gathering   *gathering.Service
	Dashboards  *dashboards.Service
	Story       *story.Service
	Objectives  *objectives.Service
	Campaigns   *campaigns.Service
	Learning    *learning.Service
	Access      *access.Service
	Abilities   *abilities.Service
	OperatorURL string
}

// NewServer builds the API server from its dependencies.
func NewServer(d Deps) *Server {
	return &Server{
		st: d.Store, bus: d.Bus, auth: d.Auth, session: d.Session, players: d.Players,
		flocks: d.Flocks, content: d.Content, cluster: d.Cluster, staging: d.Staging,
		runs: d.Runs, scoring: d.Scoring, metrics: d.Metrics, extensions: d.Extensions,
		gathering: d.Gathering, dashboards: d.Dashboards, story: d.Story, objectives: d.Objectives,
		campaigns: d.Campaigns, learning: d.Learning, access: d.Access, abilities: d.Abilities, operatorURL: d.OperatorURL,
	}
}

// Compile-time check that Server implements the full generated interface.
var _ ServerInterface = (*Server)(nil)

// Router builds the full operator HTTP handler: the API under /api/v1 with auth
// and idempotency middleware, plus the embedded stage/doc web apps.
func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	// API surface.
	r.Route("/api/v1", func(api chi.Router) {
		api.Use(s.auth.Middleware)
		api.Use(httpx.Idempotency(s.st))
		HandlerFromMux(s, api)
	})

	// Embedded web apps (FR-4/7): stage is the shared presentation, doc the docs.
	mountSite(r, "/stage", webStage())
	mountPrerendered(r, "/doc", webDoc())
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/stage/", http.StatusFound)
	})
	return r
}
