// goose-operator holds the actual game inside the play cluster (FR-4): it
// serves the API and the goose-stage / goose-doc web apps, runs the story
// engine, chaos, monitoring, scoring and staging, and persists the session in
// SQLite. The operator IS the session (FR-75).
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/go-logr/logr"
	"github.com/spf13/pflag"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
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
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/log"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario"
	chaosengine "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/chaos"
	scenariostory "github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/verifier"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	flags := pflag.NewFlagSet("goose-operator", pflag.ContinueOnError)
	flags.String("config", "", "config file (default ~/.config/goose/config.yaml)")
	flags.String("log-level", "", "log level: debug, info, warn, error (default info)")
	flags.String("log-format", "", "log format: json, text, logfmt (default json)")
	flags.String("server-addr", "", "address the API + web server binds to (default :8080)")
	flags.String("db-path", "", "SQLite database path (default /var/lib/goose/goose.db)")
	flags.String("host-key", "", "host key (or GOOSE_HOST_KEY); generated when empty")
	flags.String("metrics-bind-address", ":8082", "address the controller metrics endpoint binds to")
	flags.String("health-probe-bind-address", ":8081", "address the health probe endpoint binds to")
	if err := flags.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			return nil
		}
		return err
	}

	cfg, err := config.Load(flags)
	if err != nil {
		return err
	}
	logger, err := log.New(log.Options{Level: cfg.Log.Level, Format: cfg.Log.Format, Prefix: "goose-operator"})
	if err != nil {
		return err
	}
	ctrl.SetLogger(logr.FromSlogHandler(logger))
	lr := logr.FromSlogHandler(logger)

	ctx := ctrl.SetupSignalHandler()

	// Persistence: SQLite + embedded migrations (session-lifetime, FR-75).
	st, err := store.Open(ctx, cfg.DB.Path)
	if err != nil {
		return fmt.Errorf("open store: %w", err)
	}
	defer func() { _ = st.Close() }()
	bus := events.NewBus(st)

	// Kubernetes: the official operator framework (controller-runtime).
	metricsAddr, _ := flags.GetString("metrics-bind-address")
	probeAddr, _ := flags.GetString("health-probe-bind-address")
	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
	})
	if err != nil {
		return fmt.Errorf("create manager: %w", err)
	}
	k8s := mgr.GetClient()

	// Feature services.
	contentSvc := content.New(st)
	contentSvc.SetOfficialFS(contentfs.Official)
	authSvc := auth.New(st, bus, cfg.OIDC, os.Getenv("GOOSE_OIDC_CLIENT_SECRET"))
	sessionSvc := session.New(st, bus, authSvc)
	playersSvc := players.New(st, bus, contentSvc)
	flocksSvc := flocks.New(st, bus)
	clusterSvc := cluster.New(k8s, st, bus)
	stagingSvc := staging.New(k8s, st, bus, contentSvc)
	scoringSvc := scoring.New(st, bus)
	chaosEng := chaosengine.New(k8s, st, bus, contentSvc.InternalChaosPack)
	director := scenariostory.New(st, bus)
	verifierEng := verifier.New(k8s, st, bus, scoringSvc)
	runsSvc := runs.New(st, bus, contentSvc, scoringSvc, stagingSvc, sessionSvc, clusterSvc, chaosEng, director)
	metricsSvc := metrics.New(st, bus, collectorFor(cfg), os.Getenv("GOOSE_COLLECTOR_KEY"))
	extensionsSvc := extensions.New(contentSvc)
	gatheringSvc := gathering.New(st, bus)
	dashboardsSvc := dashboards.New(st, sessionSvc, flocksSvc, clusterSvc, scoringSvc)
	campaignsSvc := campaigns.New(st, bus, contentSvc, runsSvc)
	learningSvc := learning.New(st, bus, contentSvc)
	storySvc := storyfeature.New(st, bus, director).WithContent(contentSvc)
	objectivesSvc := objectives.New(st)

	// Load the embedded official launch content.
	if err := contentSvc.LoadOfficial(ctx, contentfs.Official); err != nil {
		return fmt.Errorf("load official content: %w", err)
	}

	// Bootstrap the session singleton (join code + host key).
	if err := bootstrapSession(ctx, st, cfg, flags, lr); err != nil {
		return err
	}

	server := apiserver.NewServer(apiserver.Deps{
		Store: st, Bus: bus, Auth: authSvc, Session: sessionSvc, Players: playersSvc,
		Flocks: flocksSvc, Content: contentSvc, Cluster: clusterSvc, Staging: stagingSvc,
		Runs: runsSvc, Scoring: scoringSvc, Metrics: metricsSvc, Extensions: extensionsSvc,
		Gathering: gatheringSvc, Dashboards: dashboardsSvc, Story: storySvc, Objectives: objectivesSvc,
		Campaigns: campaignsSvc, Learning: learningSvc, OperatorURL: "http://localhost" + cfg.Server.Addr,
	})
	httpServer := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           server.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	// The automated goose-master + background maintenance run with the manager.
	engine := scenario.New(st, bus, contentSvc, runsSvc, chaosEng, verifierEng, director,
		scoringSvc, clusterSvc, 5*time.Second, lr)
	if err := mgr.Add(engine); err != nil {
		return err
	}
	if err := mgr.Add(&httpRunnable{srv: httpServer, log: lr}); err != nil {
		return err
	}
	if err := mgr.Add(&maintenance{st: st, metrics: metricsSvc, cluster: clusterSvc, log: lr}); err != nil {
		return err
	}

	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return err
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return err
	}

	logger.Info("starting goose-operator",
		"version", buildinfo.Version, "commit", buildinfo.Commit,
		"apiAddr", cfg.Server.Addr, "dbPath", cfg.DB.Path,
		"metricsAddr", metricsAddr, "probeAddr", probeAddr,
	)
	if err := mgr.Start(ctx); err != nil {
		return fmt.Errorf("run manager: %w", err)
	}
	return nil
}

// collectorFor builds the pluggable metrics collector from config (FR-52).
func collectorFor(cfg *config.Config) pkgmetrics.Collector {
	if cfg.Metrics.Collector == "http" && cfg.Metrics.Endpoint != "" {
		return pkgmetrics.HTTP{Endpoint: cfg.Metrics.Endpoint}
	}
	return pkgmetrics.Noop{}
}

// bootstrapSession creates the session singleton on first boot.
func bootstrapSession(ctx context.Context, st *store.Store, cfg *config.Config, flags *pflag.FlagSet, logger logr.Logger) error {
	if _, err := st.Q.GetSession(ctx); err == nil {
		return nil // already bootstrapped (restart)
	}
	joinCode, err := auth.NewJoinCode()
	if err != nil {
		return err
	}
	hostKey, _ := flags.GetString("host-key")
	if hostKey == "" {
		hostKey = os.Getenv("GOOSE_HOST_KEY")
	}
	if hostKey == "" {
		hostKey, err = auth.NewHostKey()
		if err != nil {
			return err
		}
		logger.Info("generated host key (set --host-key or GOOSE_HOST_KEY to control it)", "hostKey", hostKey)
	}
	allow := int64(0)
	if cfg.Session.AllowSpectators {
		allow = 1
	}
	_, err = st.Q.CreateSession(ctx, storegen.CreateSessionParams{
		ID: ids.New(), Phase: "lobby", ClusterPath: cfg.Session.ClusterPath,
		Hardening: cfg.Session.Hardening, CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Name: cfg.Session.Name, Language: cfg.Session.Language, AllowSpectators: allow,
		RulesMode: cfg.Session.RulesMode, MetricsConsent: "unset",
		OperatorVersion: buildinfo.Version, JoinCode: joinCode, HostKeyHash: auth.HashToken(hostKey),
	})
	if err != nil {
		return fmt.Errorf("bootstrap session: %w", err)
	}
	logger.Info("session ready", "joinCode", joinCode)
	return nil
}

// httpRunnable serves the API + web apps under the manager lifecycle.
type httpRunnable struct {
	srv *http.Server
	log logr.Logger
}

func (h *httpRunnable) Start(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		h.log.Info("api + web listening", "addr", h.srv.Addr)
		if err := h.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return h.srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}

// maintenance drains metrics and trims expired state periodically.
type maintenance struct {
	st      *store.Store
	metrics *metrics.Service
	cluster *cluster.Service
	log     logr.Logger
}

func (m *maintenance) Start(ctx context.Context) error {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := m.metrics.Drain(ctx); err != nil {
				m.log.V(1).Info("metrics drain", "err", err.Error())
			}
			_ = m.cluster.Trim(ctx, 24*time.Hour)
			cutoff := time.Now().UTC().Add(-24 * time.Hour).Format(time.RFC3339)
			_ = m.st.Q.DeleteExpiredIdempotencyKeys(ctx, cutoff)
			_ = m.st.Q.DeleteExpiredTokens(ctx, &cutoff)
			_ = m.st.Q.DeleteExpiredOIDCStates(ctx, cutoff)
		}
	}
}
