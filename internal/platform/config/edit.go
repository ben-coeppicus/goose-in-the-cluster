package config

import (
	"fmt"
	"strings"

	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"
)

// ValidateData parses candidate config-file content and checks every known
// key against the registry. Unknown keys are not errors (see Unknown). name
// is used in error messages (the file path).
func ValidateData(name string, data []byte) error {
	m := map[string]any{}
	if err := yaml.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("%s: invalid YAML: %w", name, err)
	}
	for _, s := range specs {
		v, ok := lookupNested(m, s.Key)
		if !ok {
			continue
		}
		if _, isMap := v.(map[string]any); isMap {
			return fmt.Errorf("%s: %s must be a scalar value, not a mapping", name, s.Key)
		}
		if err := ValidateValue(s.Key, stringify(v)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// WriteRaw validates data and atomically replaces the config file with it
// (0600). The old file is left untouched when validation fails.
func WriteRaw(flags *pflag.FlagSet, data []byte) error {
	path, err := Path(flags)
	if err != nil {
		return err
	}
	if err := ValidateData(path, data); err != nil {
		return err
	}
	if len(strings.TrimSpace(string(data))) == 0 {
		data = []byte("{}\n")
	}
	return writeAtomic(path, data)
}
