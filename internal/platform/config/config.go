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
)

// Config is the root configuration of goose.
type Config struct {
	Log LogConfig `mapstructure:"log"`
}

// LogConfig controls the Charm logger (internal/platform/log).
type LogConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

var (
	validLevels  = []string{"debug", "info", "warn", "error"}
	validFormats = []string{"json", "text", "logfmt"}
)

// Validate checks the configuration values.
func (c Config) Validate() error {
	if !slices.Contains(validLevels, c.Log.Level) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeyLogLevel, c.Log.Level, strings.Join(validLevels, ", "))
	}
	if !slices.Contains(validFormats, c.Log.Format) {
		return fmt.Errorf("invalid %s %q (want one of %s)", KeyLogFormat, c.Log.Format, strings.Join(validFormats, ", "))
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
	v.SetEnvPrefix(EnvPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if flags != nil {
		if f := flags.Lookup("log-level"); f != nil {
			if err := v.BindPFlag(KeyLogLevel, f); err != nil {
				return nil, err
			}
		}
		if f := flags.Lookup("log-format"); f != nil {
			if err := v.BindPFlag(KeyLogFormat, f); err != nil {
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
	return []string{KeyLogLevel, KeyLogFormat}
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
