package config

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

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
	v.SetDefault(KeyDaemonAddr, "127.0.0.1:7777")
	v.SetDefault(KeyClusterKubeconfig, "")
	v.SetDefault(KeyClusterContext, "")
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
