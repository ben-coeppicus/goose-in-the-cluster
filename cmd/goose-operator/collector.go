package main

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	pkgmetrics "github.com/ben-coeppicus/goose-in-the-cluster/pkg/metrics"
)

// collectorFor builds the pluggable metrics collector from config (FR-52).
func collectorFor(cfg *config.Config) pkgmetrics.Collector {
	if cfg.Metrics.Collector == "http" && cfg.Metrics.Endpoint != "" {
		return pkgmetrics.HTTP{Endpoint: cfg.Metrics.Endpoint}
	}
	return pkgmetrics.Noop{}
}
