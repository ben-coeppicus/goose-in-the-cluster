// Package role defines role declarations — the public extension surface for
// the launch roster (FR-23/67/68). A role maps to real cluster RBAC, grants
// abilities, and carries asymmetric information (FR-69).
package role

// Role is a goose job at the table.
type Role struct {
	ID           string    `yaml:"id" json:"id"`
	Title        string    `yaml:"title" json:"title"`
	Description  string    `yaml:"description,omitempty" json:"description,omitempty"`
	RBACTemplate string    `yaml:"rbacTemplate" json:"rbacTemplate"`
	Character    string    `yaml:"character,omitempty" json:"character,omitempty"`
	Information  []string  `yaml:"information,omitempty" json:"information,omitempty"`
	Abilities    []Ability `yaml:"abilities" json:"abilities"`
}

// Ability is an in-game action beyond cluster access (FR-68).
type Ability struct {
	ID          string `yaml:"id" json:"id"`
	Kind        string `yaml:"kind" json:"kind"` // report|favor|intervention|shortcut
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	Uses        int    `yaml:"uses,omitempty" json:"uses,omitempty"` // 0 = unlimited
}

// The four ability kinds (FR-68).
const (
	KindReport       = "report"
	KindFavor        = "favor"
	KindIntervention = "intervention"
	KindShortcut     = "shortcut"
)

// The launch role roster (FR-23).
const (
	SRE           = "sre"
	Developer     = "developer"
	Security      = "security"
	Observability = "observability"
	Network       = "network"
	Release       = "release"
	Lead          = "lead"
	Intern        = "intern"
)
