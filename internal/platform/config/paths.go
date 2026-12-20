package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/pflag"
)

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
