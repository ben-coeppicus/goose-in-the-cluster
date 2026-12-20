// goose-operator holds the actual game inside the play cluster (FR-4): it
// serves the API and the goose-stage / goose-doc web apps, runs the story
// engine, chaos, monitoring, scoring and staging, and persists the session in
// SQLite. The operator IS the session (FR-75).
package main

import (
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

	apiserver "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/trail"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/log"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	flags := newFlags()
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
	restCfg := ctrl.GetConfigOrDie()
	mgr, err := ctrl.NewManager(restCfg, ctrl.Options{
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
	})
	if err != nil {
		return fmt.Errorf("create manager: %w", err)
	}

	// Feature services + embedded official content.
	svc, err := wire(ctx, st, bus, cfg, mgr.GetClient(), restCfg)
	if err != nil {
		return err
	}

	// Bootstrap the session singleton (join code + host key).
	if err := bootstrapSession(ctx, st, cfg, flags, lr); err != nil {
		return err
	}

	handler := apiserver.NewServer(svc.apiDeps(st, bus, cfg)).Router()
	if token := os.Getenv("GOOSE_AUDIT_TOKEN"); token != "" {
		// The cluster's audit webhook feeds the attributed action trail (FR-28).
		mux := http.NewServeMux()
		mux.Handle(trail.AuditPath, svc.trail.AuditHandler(token))
		mux.Handle("/", handler)
		handler = mux
	}
	httpServer := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	// The automated goose-master + background maintenance run with the manager.
	engine := scenario.New(st, bus, svc.content, svc.runs, svc.chaos, svc.verifier, svc.director,
		svc.scoring, svc.cluster, 5*time.Second, lr).WithBadges(svc.learning)
	if err := mgr.Add(engine); err != nil {
		return err
	}
	// Rules that run on their own clock: the saboteur's timed reveal, the
	// capstone's arc memory, honk expiry / shared fate / debrief settlement.
	if err := mgr.Add(svc.runs.Reconciler()); err != nil {
		return err
	}
	if err := mgr.Add(svc.campaigns); err != nil {
		return err
	}
	if err := mgr.Add(svc.gathering); err != nil {
		return err
	}
	if err := mgr.Add(&httpRunnable{srv: httpServer, log: lr}); err != nil {
		return err
	}
	if err := mgr.Add(&maintenance{st: st, metrics: svc.metrics, cluster: svc.cluster, log: lr}); err != nil {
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
