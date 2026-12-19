// goose-operator holds the actual game inside the play cluster (FR-4):
// it serves goose-stage and goose-doc and, later, runs the story engine,
// monitoring, scoring and staging. Scaffold skeleton: a controller-runtime
// manager with health probes, config and logging wired; no controllers yet.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/go-logr/logr"
	"github.com/spf13/pflag"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/healthz"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/log"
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
	flags.String("metrics-bind-address", ":8080", "address the metric endpoint binds to")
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
	logger, err := log.New(log.Options{
		Level:  cfg.Log.Level,
		Format: cfg.Log.Format,
		Prefix: "goose-operator",
	})
	if err != nil {
		return err
	}
	// Bridge the Charm logger (a slog.Handler) into controller-runtime's logr.
	ctrl.SetLogger(logr.FromSlogHandler(logger))

	metricsAddr, err := flags.GetString("metrics-bind-address")
	if err != nil {
		return err
	}
	probeAddr, err := flags.GetString("health-probe-bind-address")
	if err != nil {
		return err
	}

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Metrics:                metricsserver.Options{BindAddress: metricsAddr},
		HealthProbeBindAddress: probeAddr,
	})
	if err != nil {
		return fmt.Errorf("create manager: %w", err)
	}
	if err := mgr.AddHealthzCheck("healthz", healthz.Ping); err != nil {
		return fmt.Errorf("set up health check: %w", err)
	}
	if err := mgr.AddReadyzCheck("readyz", healthz.Ping); err != nil {
		return fmt.Errorf("set up readiness check: %w", err)
	}

	// TODO(game): register controllers, the story engine, monitoring, scoring
	// and staging, and serve goose-stage / goose-doc (internal/platform/web).

	logger.Info("starting goose-operator",
		"version", buildinfo.Version,
		"commit", buildinfo.Commit,
		"metricsAddr", metricsAddr,
		"probeAddr", probeAddr,
	)
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		return fmt.Errorf("run manager: %w", err)
	}
	return nil
}
