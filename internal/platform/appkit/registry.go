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
	// Bin is the binary name inside the image (default: Name). Shell-base
	// apps are invoked by the modules as e.g. "tidy --target=checkout".
	Bin string `yaml:"bin,omitempty"`
}

// BinName returns the binary name inside the image.
func (a AppSpec) BinName() string {
	if a.Bin != "" {
		return a.Bin
	}
	return a.Name
}

// Validate rejects empty/duplicate names, empty versions and unknown bases.
func Validate(apps []AppSpec) error {
	seen := map[string]bool{}
	for _, a := range apps {
		switch {
		case a.Name == "":
			return fmt.Errorf("app with empty name")
		case seen[a.Name]:
			return fmt.Errorf("duplicate app %q", a.Name)
		case a.Version == "":
			return fmt.Errorf("app %q: empty version", a.Name)
		case a.Base != "static" && a.Base != "shell":
			return fmt.Errorf("app %q: base %q must be static or shell", a.Name, a.Base)
		}
		seen[a.Name] = true
	}
	return nil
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
	if err := Validate(doc.Apps); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc.Apps, nil
}

// BaseImage maps an apps.yaml base family to its runtime image.
func BaseImage(base string) string {
	if base == "shell" {
		return "busybox:1.37-musl"
	}
	return "gcr.io/distroless/static-debian12:nonroot"
}
