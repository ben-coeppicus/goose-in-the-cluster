package content

import (
	"fmt"
	"io/fs"
	"math"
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

// Validate checks a bundle for structural errors and cross-reference warnings
// (FR-99). It returns a report; Valid is false when any error is present.
func Validate(b *Bundle) Report {
	rep := Report{Valid: true, Errors: []Issue{}, Warnings: []Issue{}}
	errf := func(path, rule, msg string) {
		rep.Valid = false
		rep.Errors = append(rep.Errors, Issue{Path: path, Message: msg, Rule: rule})
	}
	warnf := func(path, rule, msg string) {
		rep.Warnings = append(rep.Warnings, Issue{Path: path, Message: msg, Rule: rule})
	}

	badges := map[string]bool{}
	for _, bd := range b.Badges {
		if bd.ID == "" {
			errf("badge", "required", "badge id is required")
		}
		badges[bd.ID] = true
	}
	companies := map[string]bool{}
	for _, c := range b.Companies {
		if c.Slug == "" || c.Name == "" {
			errf("company/"+c.Slug, "required", "company slug and name are required")
		}
		companies[c.Slug] = true
	}
	modules := map[string]bool{}
	for _, m := range b.Modules {
		p := "module/" + m.Slug
		if m.Slug == "" || m.Title == "" {
			errf(p, "required", "module slug and title are required")
		}
		modules[m.Slug] = true
		if m.CompanySlug != "" && !companies[m.CompanySlug] {
			warnf(p, "company-ref", "unknown company "+m.CompanySlug)
		}
		if len(m.Beats) == 0 {
			errf(p, "beats", "module must declare at least one beat")
		}
		if len(m.Objectives) == 0 {
			errf(p, "objectives", "module must declare at least one objective")
		}
		if math.Abs(scoring.Sum(m.ScoringWeights)-1) > 0.01 {
			errf(p, "weights", "scoring weights must sum to 1")
		}
		seenObj := map[string]bool{}
		for _, o := range m.Objectives {
			if o.ID == "" || o.Title == "" {
				errf(p, "objective", "objective id and title are required")
			}
			if seenObj[o.ID] {
				errf(p, "objective-dup", "duplicate objective id "+o.ID)
			}
			seenObj[o.ID] = true
			if !validVerb(o.Verb) {
				errf(p, "objective-verb", "invalid verb "+o.Verb)
			}
			if !validVerification(o.Verification) {
				errf(p, "objective-verification", "invalid verification "+o.Verification)
			}
			for _, c := range o.Concepts {
				if !badges[c] {
					warnf(p, "concept-ref", "unknown badge/concept "+c)
				}
			}
		}
		seenBeat := map[string]bool{}
		for _, bt := range m.Beats {
			if bt.ID == "" {
				errf(p, "beat", "beat id is required")
			}
			if seenBeat[bt.ID] {
				errf(p, "beat-dup", "duplicate beat id "+bt.ID)
			}
			seenBeat[bt.ID] = true
		}
	}
	for _, r := range b.Roles {
		if r.ID == "" || r.Title == "" {
			errf("role/"+r.ID, "required", "role id and title are required")
		}
		for _, a := range r.Abilities {
			if !validAbilityKind(a.Kind) {
				errf("role/"+r.ID, "ability-kind", "invalid ability kind "+a.Kind)
			}
		}
	}
	for _, cp := range b.ChaosPacks {
		if cp.Slug == "" {
			errf("chaospack", "required", "chaos pack slug is required")
		}
		for _, in := range cp.Incidents {
			if in.ID == "" || in.Layer == "" {
				errf("chaospack/"+cp.Slug, "incident", "incident id and layer are required")
			}
			if in.Cost < 0 {
				errf("chaospack/"+cp.Slug, "incident-cost", "incident cost must be >= 0")
			}
		}
	}
	for _, sv := range b.ScoringVariants {
		if sv.Slug == "" {
			errf("variant", "required", "scoring variant slug is required")
		}
		if math.Abs(scoring.Sum(sv.Weights)-1) > 0.01 {
			errf("variant/"+sv.Slug, "weights", "variant weights must sum to 1")
		}
	}
	for _, camp := range b.Campaigns {
		if camp.Slug == "" || len(camp.ChapterList) == 0 {
			errf("campaign/"+camp.Slug, "required", "campaign slug and chapters are required")
		}
		for _, ch := range camp.ChapterList {
			if !modules[ch.ModuleSlug] {
				warnf("campaign/"+camp.Slug, "module-ref", "unknown module "+ch.ModuleSlug)
			}
		}
	}
	return rep
}

func validVerb(v string) bool {
	switch v {
	case "investigate", "fix", "build", "harden":
		return true
	}
	return false
}

func validVerification(v string) bool {
	switch v {
	case "monitoring", "declaration", "hybrid":
		return true
	}
	return false
}

func validAbilityKind(k string) bool {
	switch k {
	case role.KindReport, role.KindFavor, role.KindIntervention, role.KindShortcut:
		return true
	}
	return false
}
