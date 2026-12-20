// Package chaos defines incident packs — the public extension surface for the
// chaos goose's mischief across the four layers (FR-19/45). An incident carries
// an Effect the chaos actuator interprets against the real cluster.
package chaos

// Pack is a named collection of incidents.
type Pack struct {
	Slug        string     `yaml:"slug" json:"slug"`
	Title       string     `yaml:"title" json:"title"`
	Description string     `yaml:"description,omitempty" json:"description,omitempty"`
	Layers      []string   `yaml:"layers" json:"layers"`
	Incidents   []Incident `yaml:"incidents" json:"incidents"`
}

// Incident is one piece of mischief with its budget cost and effect.
type Incident struct {
	ID       string `yaml:"id" json:"id"`
	Title    string `yaml:"title" json:"title"`
	Summary  string `yaml:"summary,omitempty" json:"summary,omitempty"`
	Layer    string `yaml:"layer" json:"layer"` // workload|infrastructure|security|misinformation
	Cost     int    `yaml:"cost" json:"cost"`
	MinTier  int    `yaml:"minTier,omitempty" json:"minTier,omitempty"`
	Severity string `yaml:"severity,omitempty" json:"severity,omitempty"` // low|medium|high
	Effect   Effect `yaml:"effect" json:"effect"`
}

// Effect is a declarative cluster mutation interpreted by the chaos actuator.
// Kind selects the actuator; Params carries kind-specific arguments.
type Effect struct {
	Kind   string            `yaml:"kind" json:"kind"`
	Params map[string]string `yaml:"params,omitempty" json:"params,omitempty"`
}

// The mischief layers (FR-19).
const (
	LayerWorkload       = "workload"
	LayerInfrastructure = "infrastructure"
	LayerSecurity       = "security"
	LayerMisinformation = "misinformation"
)
