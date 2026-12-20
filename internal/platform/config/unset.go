package config

import (
	"os"
	"strings"

	"github.com/spf13/pflag"
)

// Unset removes a known key from the config file so the default (or an
// environment override) applies again. A missing file or key is not an error.
func Unset(flags *pflag.FlagSet, key string) error {
	_, err := UnsetOld(flags, key)
	return err
}

// UnsetOld is Unset that also returns the value the file held ("" if none).
func UnsetOld(flags *pflag.FlagSet, key string) (old string, err error) {
	if err := ValidateKey(key); err != nil {
		return "", err
	}
	path, err := Path(flags)
	if err != nil {
		return "", err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return "", nil
	}
	m, err := readFileMap(path)
	if err != nil {
		return "", err
	}
	if v, ok := lookupNested(m, key); ok {
		old = stringify(v)
	}
	removeNested(m, strings.Split(key, "."))
	return old, writeFileMap(path, m)
}
