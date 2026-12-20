package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Keys returns the known configuration keys in stable order.
func Keys() []string {
	return []string{
		KeyLogLevel, KeyLogFormat,
		KeyServerAddr, KeyDBPath,
		KeySessionName, KeySessionClusterPath, KeySessionHardening,
		KeySessionLanguage, KeySessionAllowSpectators, KeySessionRulesMode,
		KeyOIDCIssuer, KeyOIDCClientID, KeyOIDCRedirectURL,
		KeyMetricsCollector, KeyMetricsEndpoint,
		KeyDaemonAddr, KeyClusterKubeconfig, KeyClusterContext,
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
