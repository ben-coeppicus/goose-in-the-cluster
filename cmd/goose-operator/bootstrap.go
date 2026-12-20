package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/go-logr/logr"
	"github.com/spf13/pflag"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/auth"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/buildinfo"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// metricsConsent reads the owner's FR-52 forced choice, set at deploy time via
// GOOSE_METRICS_CONSENT. Anything but an explicit yes/no stays "unset" so the
// game asks the owner before any metric is sent.
func metricsConsent() string {
	switch v := os.Getenv("GOOSE_METRICS_CONSENT"); v {
	case "yes", "no":
		return v
	}
	return "unset"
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
		RulesMode: cfg.Session.RulesMode, MetricsConsent: metricsConsent(),
		OperatorVersion: buildinfo.Version, JoinCode: joinCode, HostKeyHash: auth.HashToken(hostKey),
	})
	if err != nil {
		return fmt.Errorf("bootstrap session: %w", err)
	}
	logger.Info("session ready", "joinCode", joinCode)
	return nil
}
