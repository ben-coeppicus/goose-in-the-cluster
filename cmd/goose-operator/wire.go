package main

import (
	"context"
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/abilities"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/access"
	apiserver "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/api"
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
	storyfeature "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	chaosengine "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	scenariostory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
)

// services is the fully wired set of feature services and scenario engines.
type services struct {
	content    *content.Service
	auth       *auth.Service
	session    *session.Service
	players    *players.Service
	flocks     *flocks.Service
	cluster    *cluster.Service
	staging    *staging.Service
	scoring    *scoring.Service
	chaos      *chaosengine.Engine
	director   *scenariostory.Director
	verifier   *verifier.Engine
	runs       *runs.Service
	metrics    *metrics.Service
	extensions *extensions.Service
	gathering  *gathering.Service
	dashboards *dashboards.Service
	campaigns  *campaigns.Service
	learning   *learning.Service
	story      *storyfeature.Service
	objectives *objectives.Service
	access     *access.Service
	abilities  *abilities.Service
	trail      *trail.Trail
}

// wire constructs every feature service on top of the store, bus and
// Kubernetes client, then loads the embedded official content.
func wire(ctx context.Context, st *store.Store, bus *events.Bus, cfg *config.Config, k8s client.Client, restCfg *rest.Config) (*services, error) {
	s := &services{}
	s.content = content.New(st)
	s.content.SetOfficialFS(contentfs.Official)
	s.auth = auth.New(st, bus, cfg.OIDC, os.Getenv("GOOSE_OIDC_CLIENT_SECRET"))
	s.session = session.New(st, bus, s.auth)
	s.players = players.New(st, bus, s.content)
	s.flocks = flocks.New(st, bus)
	s.cluster = cluster.New(k8s, st, bus)
	s.staging = staging.New(k8s, st, bus, s.content)
	s.scoring = scoring.New(st, bus)
	s.chaos = chaosengine.New(k8s, st, bus, s.content.InternalChaosPack)
	s.director = scenariostory.New(st, bus).WithPacks(s.content.InternalChaosPack).WithDefeater(s.chaos.Defeat)
	s.verifier = verifier.New(k8s, st, bus, s.scoring)
	s.runs = runs.New(st, bus, s.content, s.scoring, s.staging, s.session, s.cluster, s.chaos, s.director)
	s.metrics = metrics.New(st, bus, collectorFor(cfg), os.Getenv("GOOSE_COLLECTOR_KEY"))
	s.extensions = extensions.New(s.content)
	s.gathering = gathering.New(st, bus, gathering.WithScorer(s.scoring))
	s.trail = trail.New(st, bus, s.scoring, s.gathering)
	s.runs.WithTrail(s.trail)
	s.dashboards = dashboards.New(st, s.session, s.flocks, s.cluster, s.scoring)
	s.campaigns = campaigns.New(st, bus, s.content, s.runs)
	s.learning = learning.New(st, bus, s.content).WithAid(s.gathering)
	s.story = storyfeature.New(st, bus, s.director).WithContent(s.content).WithAid(s.gathering)
	s.objectives = objectives.New(st)
	kubeClient, err := kubernetes.NewForConfig(restCfg)
	if err != nil {
		return nil, fmt.Errorf("create kube client: %w", err)
	}
	s.access = access.New(kubeClient, restCfg, s.cluster, bus)
	s.abilities = abilities.New(st, bus, s.content,
		abilities.WithChaos(s.chaos), abilities.WithClient(k8s), abilities.WithVitals(s.cluster),
		abilities.WithHonk(s.gathering.CallHonk),
		abilities.WithEndgame(func(ctx context.Context, runID string) (string, error) {
			_, saboteur, err := s.runs.ResolveEndgame(ctx, runID)
			return saboteur, err
		}))

	if err := s.content.LoadOfficial(ctx, contentfs.Official); err != nil {
		return nil, fmt.Errorf("load official content: %w", err)
	}
	return s, nil
}

// apiDeps maps the wired services onto the HTTP server's dependencies.
func (s *services) apiDeps(st *store.Store, bus *events.Bus, cfg *config.Config) apiserver.Deps {
	return apiserver.Deps{
		Store: st, Bus: bus, Auth: s.auth, Session: s.session, Players: s.players,
		Flocks: s.flocks, Content: s.content, Cluster: s.cluster, Staging: s.staging,
		Runs: s.runs, Scoring: s.scoring, Metrics: s.metrics, Extensions: s.extensions,
		Gathering: s.gathering, Dashboards: s.dashboards, Story: s.story, Objectives: s.objectives,
		Campaigns: s.campaigns, Learning: s.learning, Access: s.access, Abilities: s.abilities,
		OperatorURL: "http://localhost" + cfg.Server.Addr,
	}
}
