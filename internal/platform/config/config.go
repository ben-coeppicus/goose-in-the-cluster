// Package config loads goose configuration with the precedence
// flags > environment (GOOSE_*) > config file > defaults.
//
// The config file is YAML at $XDG_CONFIG_HOME/goose/config.yaml
// (falling back to ~/.config/goose/config.yaml), overridable with --config.
package config

import (
	"fmt"
	"slices"
	"strings"
)

const (
	// EnvPrefix prefixes environment overrides, e.g. GOOSE_LOG_LEVEL.
	EnvPrefix = "GOOSE"
	// AppDir is the directory name under the user's config home.
	AppDir = "goose"
	// FileName is the config file name inside AppDir.
	FileName = "config.yaml"
)

// Known configuration keys.
const (
	KeyLogLevel  = "log.level"
	KeyLogFormat = "log.format"

	KeyServerAddr = "server.addr"

	KeyDBPath = "db.path"

	KeySessionName            = "session.name"
	KeySessionClusterPath     = "session.clusterPath"
	KeySessionHardening       = "session.hardening"
	KeySessionLanguage        = "session.language"
	KeySessionAllowSpectators = "session.allowSpectators"
	KeySessionRulesMode       = "session.rulesMode"

	KeyOIDCIssuer      = "oidc.issuer"
	KeyOIDCClientID    = "oidc.clientId"
	KeyOIDCRedirectURL = "oidc.redirectUrl"

	KeyMetricsCollector = "metrics.collector"
	KeyMetricsEndpoint  = "metrics.endpoint"

	// KeyDaemonAddr is where the player-side daemon binds and the CLI reaches it.
	KeyDaemonAddr = "daemon.addr"
	// KeyClusterKubeconfig is the default kubeconfig the CLI targets.
	KeyClusterKubeconfig = "cluster.kubeconfig"
	// KeyClusterContext is the default kubeconfig context.
	KeyClusterContext = "cluster.context"
)

// Config is the root configuration of goose.
type Config struct {
	Log     LogConfig     `mapstructure:"log"`
	Server  ServerConfig  `mapstructure:"server"`
	DB      DBConfig      `mapstructure:"db"`
	Session SessionConfig `mapstructure:"session"`
	OIDC    OIDCConfig    `mapstructure:"oidc"`
	Metrics MetricsConfig `mapstructure:"metrics"`
	Daemon  DaemonConfig  `mapstructure:"daemon"`
	Cluster ClusterConfig `mapstructure:"cluster"`
}

// DaemonConfig controls the player-side background process (FR-5).
type DaemonConfig struct {
	Addr string `mapstructure:"addr"`
}

// ClusterConfig holds CLI defaults for the target cluster.
type ClusterConfig struct {
	Kubeconfig string `mapstructure:"kubeconfig"`
	Context    string `mapstructure:"context"`
}

// LogConfig controls the Charm logger (internal/platform/log).
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

// ServerConfig controls the operator's HTTP listener (API + embedded web).
type ServerConfig struct {
	Addr string `mapstructure:"addr"`
}

// DBConfig controls the operator's SQLite persistence.
type DBConfig struct {
	Path string `mapstructure:"path"`
}

// SessionConfig seeds the session singleton the operator boots (FR-75).
type SessionConfig struct {
	Name            string `mapstructure:"name"`
	ClusterPath     string `mapstructure:"clusterPath"`
	Hardening       string `mapstructure:"hardening"`
	Language        string `mapstructure:"language"`
	AllowSpectators bool   `mapstructure:"allowSpectators"`
	RulesMode       string `mapstructure:"rulesMode"`
}

// OIDCConfig is the optional OIDC provider (FR-83). Empty Issuer = local mode.
// The client secret is a secret and comes from the environment, not the file.
type OIDCConfig struct {
	Issuer      string `mapstructure:"issuer"`
	ClientID    string `mapstructure:"clientId"`
	RedirectURL string `mapstructure:"redirectUrl"`
}

// MetricsConfig is the pluggable anonymous-metrics destination (FR-52).
type MetricsConfig struct {
	Collector string `mapstructure:"collector"`
	Endpoint  string `mapstructure:"endpoint"`
}

// IdentityMode reports local-bound vs OIDC identity (FR-83).
func (c Config) IdentityMode() string {
	if c.OIDC.Issuer != "" {
		return "oidc"
	}
	return "local"
}

var (
	validLevels       = []string{"debug", "info", "warn", "error"}
	validFormats      = []string{"json", "text", "logfmt"}
	validClusterPaths = []string{"byo", "provisioned"}
	validHardening    = []string{"relaxed", "standard", "hardened"}
	validRulesModes   = []string{"coop", "race"}
)

// Validate checks the configuration values.
func (c Config) Validate() error {
	if !slices.Contains(validLevels, c.Log.Level) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeyLogLevel, c.Log.Level, strings.Join(validLevels, ", "))
	}
	if !slices.Contains(validFormats, c.Log.Format) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeyLogFormat, c.Log.Format, strings.Join(validFormats, ", "))
	}
	if !slices.Contains(validClusterPaths, c.Session.ClusterPath) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeySessionClusterPath, c.Session.ClusterPath, strings.Join(validClusterPaths, ", "))
	}
	if !slices.Contains(validHardening, c.Session.Hardening) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeySessionHardening, c.Session.Hardening, strings.Join(validHardening, ", "))
	}
	if !slices.Contains(validRulesModes, c.Session.RulesMode) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeySessionRulesMode, c.Session.RulesMode, strings.Join(validRulesModes, ", "))
	}
	return nil
}
