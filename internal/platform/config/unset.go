package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Unset removes a known key from the config file so the default (or an
// environment override) applies again. A missing file or key is not an error.
func Unset(flags *pflag.FlagSet, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	path, err := Path(flags)
	if err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := readFile(v); err != nil {
		return err
	}
	settings := v.AllSettings()
	removeKey(settings, strings.Split(strings.ToLower(key), "."))
	// Rebuild so the removed key is really gone (viper cannot delete keys).
	nv := viper.New()
	nv.SetConfigFile(path)
	nv.SetConfigType("yaml")
	if err := nv.MergeConfigMap(settings); err != nil {
		return err
	}
	if err := nv.WriteConfigAs(path); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// removeKey deletes the nested path from m, pruning emptied parents.
func removeKey(m map[string]any, path []string) {
	if len(path) == 0 {
		return
	}
	if len(path) == 1 {
		delete(m, path[0])
		return
	}
	child, ok := m[path[0]].(map[string]any)
	if !ok {
		return
	}
	removeKey(child, path[1:])
	if len(child) == 0 {
		delete(m, path[0])
	}
}
