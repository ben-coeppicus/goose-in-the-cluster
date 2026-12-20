// Package scoring defines scoring variants — the public extension surface for
// alternative dimension weights and frames (FR-45/70).
package scoring

import "github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"

// Variant is an alternative weighting of the six dimensions.
type Variant struct {
	Slug        string                `yaml:"slug" json:"slug"`
	Title       string                `yaml:"title" json:"title"`
	Description string                `yaml:"description,omitempty" json:"description,omitempty"`
	Frames      []string              `yaml:"frames,omitempty" json:"frames,omitempty"`
	Weights     module.ScoringWeights `yaml:"weights" json:"weights"`
}

// Dimensions are the six scored dimensions (FR-30), each 0–100.
const (
	Speed       = "speed"
	Correctness = "correctness"
	Cost        = "cost"
	Style       = "style"
	Learning    = "learning"
	Teamwork    = "teamwork"
)

// Dimensions lists all six in stable order.
func Dimensions() []string {
	return []string{Speed, Correctness, Cost, Style, Learning, Teamwork}
}

// Weight returns the weight for a dimension.
func Weight(w module.ScoringWeights, dimension string) float64 {
	switch dimension {
	case Speed:
		return w.Speed
	case Correctness:
		return w.Correctness
	case Cost:
		return w.Cost
	case Style:
		return w.Style
	case Learning:
		return w.Learning
	case Teamwork:
		return w.Teamwork
	}
	return 0
}

// Sum returns the total weight (should be 1 for a valid variant).
func Sum(w module.ScoringWeights) float64 {
	return w.Speed + w.Correctness + w.Cost + w.Style + w.Learning + w.Teamwork
}

// Normalize scales weights to sum to 1, guarding against a zero total.
func Normalize(w module.ScoringWeights) module.ScoringWeights {
	total := Sum(w)
	if total <= 0 {
		return module.ScoringWeights{
			Speed: 1.0 / 6, Correctness: 1.0 / 6, Cost: 1.0 / 6,
			Style: 1.0 / 6, Learning: 1.0 / 6, Teamwork: 1.0 / 6,
		}
	}
	w.Speed /= total
	w.Correctness /= total
	w.Cost /= total
	w.Style /= total
	w.Learning /= total
	w.Teamwork /= total
	return w
}
