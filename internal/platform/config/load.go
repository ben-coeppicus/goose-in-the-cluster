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
	for _, sp := range specs {
		if sp.Type == TypeBool {
			v.SetDefault(sp.Key, sp.Default == "true")
		} else {
			v.SetDefault(sp.Key, sp.Default)
		}
	}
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
		for _, sp := range specs {
			if sp.Flag == "" {
				continue
			}
			if err := bind(sp.Key, sp.Flag); err != nil {
				return nil, err
			}
		}
	}
	return v, nil
}

// readFile reads the config file, tolerating a missing file. A malformed
// file yields an error naming its path.
func readFile(v *viper.Viper) error {
	if _, err := readFileMap(v.ConfigFileUsed()); err != nil {
		return err
	}
	if err := v.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("read config %s: %w", v.ConfigFileUsed(), err)
	}
	return nil
}

// Load reads the effective configuration. flags may be nil; when given, it
// should carry the --config, --log-level and --log-format flags. Invalid
// values are reported with the key, its source and the file path.
func Load(flags *pflag.FlagSet) (*Config, error) {
	v, err := newViper(flags)
	if err != nil {
		return nil, err
	}
	if err := readFile(v); err != nil {
		return nil, err
	}
	if err := validateEffective(flags); err != nil {
		return nil, err
	}
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", v.ConfigFileUsed(), err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// validateEffective checks every effective value and names its origin.
func validateEffective(flags *pflag.FlagSet) error {
	entries, err := Entries(flags)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := ValidateValue(e.Spec.Key, e.Value); err != nil {
			switch e.Source {
			case SourceFile:
				return fmt.Errorf("config file %s: %w (fix it with `goose config set %s VALUE`)", e.Origin, err, e.Spec.Key)
			case SourceEnv, SourceFlag:
				return fmt.Errorf("%s: %w", e.Origin, err)
			}
			return err
		}
	}
	return nil
}
