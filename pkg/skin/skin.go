// Package skin defines setting/narrative skins for existing modules — the
// public extension surface (FR-45). A skin restyles a module's narrative and
// optionally swaps its company.
package skin

// Skin restyles one or more modules.
type Skin struct {
	Slug        string   `yaml:"slug" json:"slug"`
	Title       string   `yaml:"title" json:"title"`
	Description string   `yaml:"description,omitempty" json:"description,omitempty"`
	ModuleSlugs []string `yaml:"moduleSlugs" json:"moduleSlugs"`
	CompanySlug string   `yaml:"companySlug,omitempty" json:"companySlug,omitempty"`
	// Narrative overrides keyed by beat id (optional restyling).
	Narrative map[string]string `yaml:"narrative,omitempty" json:"narrative,omitempty"`
}
