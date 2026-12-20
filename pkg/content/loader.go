package content

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/scoring"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/skin"
)

// kindHeader discriminates a content document.
type kindHeader struct {
	Kind string `yaml:"kind"`
}

// LoadFS reads every YAML content document under root in fsys into a Bundle.
// Each document carries a `kind` discriminator (Module, Company, Role, Badge,
// ChaosPack, ScoringVariant, Skin, Campaign).
func LoadFS(fsys fs.FS, root string) (*Bundle, error) {
	b := &Bundle{}
	err := fs.WalkDir(fsys, root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if ext != ".yaml" && ext != ".yml" {
			return nil
		}
		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return fmt.Errorf("read %s: %w", path, err)
		}
		if err := decodeInto(b, data); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return b, nil
}

func decodeInto(b *Bundle, data []byte) error {
	var h kindHeader
	if err := yaml.Unmarshal(data, &h); err != nil {
		return fmt.Errorf("parse kind: %w", err)
	}
	switch h.Kind {
	case "Module":
		var v module.Module
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Modules = append(b.Modules, v)
	case "Company":
		var v Company
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Companies = append(b.Companies, v)
	case "Role":
		var v role.Role
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Roles = append(b.Roles, v)
	case "Badge":
		var v Badge
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Badges = append(b.Badges, v)
	case "ChaosPack":
		var v chaos.Pack
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.ChaosPacks = append(b.ChaosPacks, v)
	case "ScoringVariant":
		var v scoring.Variant
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.ScoringVariants = append(b.ScoringVariants, v)
	case "Skin":
		var v skin.Skin
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Skins = append(b.Skins, v)
	case "Campaign":
		var v Campaign
		if err := yaml.Unmarshal(data, &v); err != nil {
			return err
		}
		b.Campaigns = append(b.Campaigns, v)
	case "":
		return fmt.Errorf("missing kind discriminator")
	default:
		return fmt.Errorf("unknown kind %q", h.Kind)
	}
	return nil
}
