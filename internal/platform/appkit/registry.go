package appkit

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AppSpec is one entry of apps.yaml: the image name, pinned version and the
// base image family ("static" = distroless, "shell" = busybox for apps the
// modules invoke through /bin/sh).
type AppSpec struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Base    string `yaml:"base"`
}

// LoadRegistry reads apps.yaml.
func LoadRegistry(path string) ([]AppSpec, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Apps []AppSpec `yaml:"apps"`
	}
	if err := yaml.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return doc.Apps, nil
}
