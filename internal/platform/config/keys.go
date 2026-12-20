package config

import (
	"fmt"
	"strconv"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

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
	if err := ValidateKey(key); err != nil {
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
	_, err := SetOld(flags, key, value)
	return err
}

// SetOld is Set that also returns the value the file held before ("" if the
// key was not in the file), so callers can print "old -> new".
func SetOld(flags *pflag.FlagSet, key, value string) (old string, err error) {
	if err := ValidateValue(key, value); err != nil {
		return "", err
	}
	path, err := Path(flags)
	if err != nil {
		return "", err
	}
	m, err := readFileMap(path)
	if err != nil {
		return "", err
	}
	if v, ok := lookupNested(m, key); ok {
		old = stringify(v)
	}
	var stored any = value
	if spec, _ := Lookup(key); spec.Type == TypeBool {
		b, _ := strconv.ParseBool(value)
		stored = b
	}
	setNested(m, key, stored)
	return old, writeFileMap(path, m)
}

func stringify(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
