// Package config loads goose configuration with the precedence
// flags > environment (GOOSE_*) > config file > defaults.
//
// The config file is YAML at $XDG_CONFIG_HOME/goose/config.yaml
// (falling back to ~/.config/goose/config.yaml), overridable with --config.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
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
)

// Config is the root configuration of goose.
type Config struct {
	Log     LogConfig     `mapstructure:"log"`
	Server  ServerConfig  `mapstructure:"server"`
	DB      DBConfig      `mapstructure:"db"`
	Session SessionConfig `mapstructure:"session"`
	OIDC    OIDCConfig    `mapstructure:"oidc"`
	Metrics MetricsConfig `mapstructure:"metrics"`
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

// DefaultPath returns the default config file path:
// $XDG_CONFIG_HOME/goose/config.yaml, or ~/.config/goose/config.yaml.
func DefaultPath() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, AppDir, FileName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".config", AppDir, FileName), nil
}

// Path returns the config file path in effect, honoring --config.
// flags may be nil.
func Path(flags *pflag.FlagSet) (string, error) {
	if flags != nil && flags.Changed("config") {
		return flags.GetString("config")
	}
	return DefaultPath()
}

// DataDir returns the goose data directory: $XDG_DATA_HOME/goose, or
// ~/.local/share/goose. It holds the local store, provisioning state, and
// kubeconfigs — durable player-side data, distinct from the config file.
func DataDir() (string, error) {
	if dir := os.Getenv("XDG_DATA_HOME"); dir != "" {
		return filepath.Join(dir, AppDir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, ".local", "share", AppDir), nil
}

// newViper builds a viper instance with defaults, env and file sources, and
// binds the log flags when present.
func newViper(flags *pflag.FlagSet) (*viper.Viper, error) {
	path, err := Path(flags)
	if err != nil {
		return nil, err
	}
	v := viper.New()
	v.SetDefault(KeyLogLevel, "info")
	v.SetDefault(KeyLogFormat, "json")
	v.SetDefault(KeyServerAddr, ":8080")
	v.SetDefault(KeyDBPath, "/var/lib/goose/goose.db")
	v.SetDefault(KeySessionName, "GOOSE table")
	v.SetDefault(KeySessionClusterPath, "byo")
	v.SetDefault(KeySessionHardening, "standard")
	v.SetDefault(KeySessionLanguage, "en")
	v.SetDefault(KeySessionAllowSpectators, true)
	v.SetDefault(KeySessionRulesMode, "coop")
	v.SetDefault(KeyOIDCIssuer, "")
	v.SetDefault(KeyOIDCClientID, "")
	v.SetDefault(KeyOIDCRedirectURL, "")
	v.SetDefault(KeyMetricsCollector, "noop")
	v.SetDefault(KeyMetricsEndpoint, "")
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if flags != nil {
		bind := func(key, flag string) error {
			if f := flags.Lookup(flag); f != nil {
				return v.BindPFlag(key, f)
			}
			return nil
		}
		for _, b := range []struct{ key, flag string }{
			{KeyLogLevel, "log-level"},
			{KeyLogFormat, "log-format"},
			{KeyServerAddr, "server-addr"},
			{KeyDBPath, "db-path"},
		} {
			if err := bind(b.key, b.flag); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}

// readFile reads the config file, tolerating a missing file.
func readFile(v *viper.Viper) error {
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read config: %w", err)
	}
	return nil
}

// Load reads the effective configuration. flags may be nil; when given, it
// should carry the --config, --log-level and --log-format flags.
func Load(flags *pflag.FlagSet) (*Config, error) {
	v, err := newViper(flags)
	if err != nil {
		return nil, err
	}
	if err := readFile(v); err != nil {
		return nil, err
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Keys returns the known configuration keys in stable order.
func Keys() []string {
	return []string{
		KeyLogLevel, KeyLogFormat,
		KeyServerAddr, KeyDBPath,
		KeySessionName, KeySessionClusterPath, KeySessionHardening,
		KeySessionLanguage, KeySessionAllowSpectators, KeySessionRulesMode,
		KeyOIDCIssuer, KeyOIDCClientID, KeyOIDCRedirectURL,
		KeyMetricsCollector, KeyMetricsEndpoint,
	}
}

// validateKey reports whether key is a known configuration key.
func validateKey(key string) error {
	if !slices.Contains(Keys(), key) {
		return fmt.Errorf("unknown config key %q (known keys: %s)", key, strings.Join(Keys(), ", "))
	}
	return nil
}

// validateValue checks a value for a known key.
func validateValue(key, value string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	switch key {
	case KeyLogLevel:
		if !slices.Contains(validLevels, value) {
			return fmt.Errorf("invalid %s %q (want one of %s)", key, value, strings.Join(validLevels, ", "))
		}
	case KeyLogFormat:
		if !slices.Contains(validFormats, value) {
			return fmt.Errorf("invalid %s %q (want one of %s)", key, value, strings.Join(validFormats, ", "))
		}
	case KeySessionClusterPath:
		if !slices.Contains(validClusterPaths, value) {
			return fmt.Errorf("invalid %s %q (want one of %s)", key, value, strings.Join(validClusterPaths, ", "))
		}
	case KeySessionHardening:
		if !slices.Contains(validHardening, value) {
			return fmt.Errorf("invalid %s %q (want one of %s)", key, value, strings.Join(validHardening, ", "))
		}
	case KeySessionRulesMode:
		if !slices.Contains(validRulesModes, value) {
			return fmt.Errorf("invalid %s %q (want one of %s)", key, value, strings.Join(validRulesModes, ", "))
		}
	}
	return nil
}

// Effective returns all effective settings (flags > env > file > defaults).
func Effective(flags *pflag.FlagSet) (map[string]any, error) {
	v, err := newViper(flags)
	if err != nil {
		return nil, err
	}
	if err := readFile(v); err != nil {
		return nil, err
	}
	return v.AllSettings(), nil
}

// Get returns the effective value of a known key.
func Get(flags *pflag.FlagSet, key string) (any, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	settings, err := Effective(flags)
	if err != nil {
		return nil, err
	}
	v := viper.New()
	if err := v.MergeConfigMap(settings); err != nil {
		return nil, err
	}
	return v.Get(key), nil
}

// Set validates a key/value pair and persists it to the config file,
// creating the file if needed. Only file-backed settings are written;
// env and flag overrides are never persisted.
func Set(flags *pflag.FlagSet, key, value string) error {
	if err := validateValue(key, value); err != nil {
		return err
	}
	path, err := Path(flags)
	if err != nil {
		return err
	}
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := readFile(v); err != nil {
		return err
	}
	v.Set(key, value)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	if err := v.WriteConfigAs(path); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}
