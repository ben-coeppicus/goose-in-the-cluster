// Package module defines the authored module format — the public extension
// surface (FR-54). A module declaration is a superset of the API Module
// projection: it carries the engine data (beat scripts, objective verification
// specs, staging manifests, chaos economy, quizzes, briefings) that the API
// does not expose. Content is authored as YAML and loaded/validated here.
package module

// Module is a complete adventure declaration.
type Module struct {
	Slug             string   `yaml:"slug" json:"slug"`
	Title            string   `yaml:"title" json:"title"`
	Tagline          string   `yaml:"tagline,omitempty" json:"tagline,omitempty"`
	Description      string   `yaml:"description" json:"description"`
	CompanySlug      string   `yaml:"companySlug" json:"companySlug"`
	CampaignSlug     string   `yaml:"campaignSlug,omitempty" json:"campaignSlug,omitempty"`
	LengthBand       string   `yaml:"lengthBand" json:"lengthBand"`
	Frames           []string `yaml:"frames" json:"frames"`
	MinPlayers       int      `yaml:"minPlayers" json:"minPlayers"`
	MaxPlayers       int      `yaml:"maxPlayers" json:"maxPlayers"`
	Difficulty       string   `yaml:"difficulty" json:"difficulty"`
	Hardening        string   `yaml:"hardening" json:"hardening"`
	ClusterPaths     []string `yaml:"clusterPaths" json:"clusterPaths"`
	AssumedKnowledge []string `yaml:"assumedKnowledge,omitempty" json:"assumedKnowledge,omitempty"`
	RecommendedRoles []string `yaml:"recommendedRoles" json:"recommendedRoles"`
	Concepts         []string `yaml:"concepts" json:"concepts"`

	EntryRequirements EntryRequirements `yaml:"entryRequirements" json:"entryRequirements"`
	DifficultyKnobs   DifficultyKnobs   `yaml:"difficultyKnobs" json:"difficultyKnobs"`
	ScoringWeights    ScoringWeights    `yaml:"scoringWeights" json:"scoringWeights"`
	AvailableMods     Modifiers         `yaml:"availableModifiers,omitempty" json:"availableModifiers,omitempty"`

	Beats      []Beat      `yaml:"beats" json:"beats"`
	Objectives []Objective `yaml:"objectives" json:"objectives"`
	Staging    Staging     `yaml:"staging" json:"staging"`
	Chaos      Chaos       `yaml:"chaos" json:"chaos"`
	Briefings  []Briefing  `yaml:"briefings,omitempty" json:"briefings,omitempty"`
	Quizzes    []Quiz      `yaml:"quizzes,omitempty" json:"quizzes,omitempty"`

	// Endgame lists the hidden-saboteur resolution mechanisms this module
	// combines (FR-27): "vote" (accusation), "race" (the saboteur's objective
	// race) and "reveal" (timed reveal + scoring). Empty means all three.
	Endgame []string `yaml:"endgame,omitempty" json:"endgame,omitempty"`

	// UnlockGate, when set, locks the module behind a gentle gate (FR-74).
	UnlockGate string `yaml:"unlockGate,omitempty" json:"unlockGate,omitempty"`
}

// EntryRequirements declares what a table needs before play.
type EntryRequirements struct {
	Tools        []string `yaml:"tools,omitempty" json:"tools,omitempty"`
	Knowledge    []string `yaml:"knowledge,omitempty" json:"knowledge,omitempty"`
	ClusterPaths []string `yaml:"clusterPaths,omitempty" json:"clusterPaths,omitempty"`
}

// DifficultyKnobs are the five adaptive knobs (FR-41), 0–100 unless noted.
type DifficultyKnobs struct {
	ConceptTier            int `yaml:"conceptTier" json:"conceptTier"` // 1–5
	ChaosIntensity         int `yaml:"chaosIntensity" json:"chaosIntensity"`
	TimePressure           int `yaml:"timePressure" json:"timePressure"`
	InformationScarcity    int `yaml:"informationScarcity" json:"informationScarcity"`
	CoordinationComplexity int `yaml:"coordinationComplexity" json:"coordinationComplexity"`
}

// ScoringWeights weights the six dimensions (FR-30/70); they sum to 1.
type ScoringWeights struct {
	Speed       float64 `yaml:"speed" json:"speed"`
	Correctness float64 `yaml:"correctness" json:"correctness"`
	Cost        float64 `yaml:"cost" json:"cost"`
	Style       float64 `yaml:"style" json:"style"`
	Learning    float64 `yaml:"learning" json:"learning"`
	Teamwork    float64 `yaml:"teamwork" json:"teamwork"`
}

// Modifiers declares replayability options (FR-44).
type Modifiers struct {
	Twists           []Twist `yaml:"twists,omitempty" json:"twists,omitempty"`
	RoleRotation     bool    `yaml:"roleRotation,omitempty" json:"roleRotation,omitempty"`
	SaboteurRotation bool    `yaml:"saboteurRotation,omitempty" json:"saboteurRotation,omitempty"`
	ChaosSeeds       bool    `yaml:"chaosSeeds,omitempty" json:"chaosSeeds,omitempty"`
}

// Twist is a declared difficulty modifier for veterans.
type Twist struct {
	ID          string `yaml:"id" json:"id"`
	Title       string `yaml:"title" json:"title"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// Beat is a scripted story moment with its trigger and narration.
type Beat struct {
	ID      string   `yaml:"id" json:"id"`
	Title   string   `yaml:"title" json:"title"`
	Kind    string   `yaml:"kind" json:"kind"` // scripted | chaos | reactive | choice
	Summary string   `yaml:"summary,omitempty" json:"summary,omitempty"`
	Body    string   `yaml:"body" json:"body"` // markdown narration
	Speaker string   `yaml:"speaker,omitempty" json:"speaker,omitempty"`
	Tone    string   `yaml:"tone,omitempty" json:"tone,omitempty"`
	Trigger Trigger  `yaml:"trigger" json:"trigger"`
	Choices []Choice `yaml:"choices,omitempty" json:"choices,omitempty"`
}

// Trigger decides when a scripted beat fires.
type Trigger struct {
	// On is the trigger kind: phase | objective | declaration | time | manual |
	// defeat (the finale, fired when the goose is beaten) | aftermath (fired after
	// the finale, FR-21).
	On string `yaml:"on" json:"on"`
	// Phase fires when the run enters this phase (On=phase).
	Phase string `yaml:"phase,omitempty" json:"phase,omitempty"`
	// ObjectiveID fires when this objective verifies (On=objective).
	ObjectiveID string `yaml:"objectiveId,omitempty" json:"objectiveId,omitempty"`
	// DeclarationKind fires on a declaration of this kind (On=declaration).
	DeclarationKind string `yaml:"declarationKind,omitempty" json:"declarationKind,omitempty"`
	// AfterMinutes fires this many minutes into the adventure (On=time).
	AfterMinutes int `yaml:"afterMinutes,omitempty" json:"afterMinutes,omitempty"`
}

// Choice is a player decision that branches the story.
type Choice struct {
	ID      string         `yaml:"id" json:"id"`
	Prompt  string         `yaml:"prompt" json:"prompt"`
	Options []ChoiceOption `yaml:"options" json:"options"`
}

// ChoiceOption is one branch of a choice.
type ChoiceOption struct {
	ID          string `yaml:"id" json:"id"`
	Label       string `yaml:"label" json:"label"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// Objective is a declared objective plus its verification spec.
type Objective struct {
	ID           string   `yaml:"id" json:"id"`
	Title        string   `yaml:"title" json:"title"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
	Verb         string   `yaml:"verb" json:"verb"`                 // investigate|fix|build|harden
	Verification string   `yaml:"verification" json:"verification"` // monitoring|declaration|hybrid
	Weight       float64  `yaml:"weight" json:"weight"`
	Scope        string   `yaml:"scope,omitempty" json:"scope,omitempty"` // flock|session
	Concepts     []string `yaml:"concepts,omitempty" json:"concepts,omitempty"`
	Secret       bool     `yaml:"secret,omitempty" json:"secret,omitempty"`
	RoleIDs      []string `yaml:"assignedRoleIds,omitempty" json:"assignedRoleIds,omitempty"`
	Check        Check    `yaml:"check,omitempty" json:"check,omitempty"`
	Hints        []string `yaml:"hints,omitempty" json:"hints,omitempty"` // level 1..3
}

// Check is a declarative monitoring verification spec interpreted by the
// scenario verifier against real cluster state (FR-16/31). Kind selects the
// check; Params carries kind-specific arguments.
type Check struct {
	Kind   string            `yaml:"kind" json:"kind"`
	Params map[string]string `yaml:"params,omitempty" json:"params,omitempty"`
}

// Staging describes what the module deploys into the play area.
type Staging struct {
	Namespaces []string           `yaml:"namespaces" json:"namespaces"`
	Manifests  []Manifest         `yaml:"manifests,omitempty" json:"manifests,omitempty"`
	RBAC       map[string]RBACRef `yaml:"rbac,omitempty" json:"rbac,omitempty"` // roleId -> template
	// RoleClues are clues only one role can read from the cluster (FR-69).
	// Each is staged as a Secret plus a Role granting `get` on just that
	// Secret to the role's group; the generic role templates are unchanged.
	RoleClues []RoleClue `yaml:"roleClues,omitempty" json:"roleClues,omitempty"`
}

// RoleClue declares a role-only cluster clue (FR-69).
type RoleClue struct {
	ID        string            `yaml:"id" json:"id"`               // names the Secret
	Role      string            `yaml:"role" json:"role"`           // the only role that may read it
	Namespace string            `yaml:"namespace" json:"namespace"` // a staged play-area namespace
	Data      map[string]string `yaml:"data" json:"data"`           // the clue content
}

// Manifest is a Kubernetes object to stage, expressed as inline YAML/JSON.
type Manifest struct {
	APIVersion string `yaml:"apiVersion" json:"apiVersion"`
	Kind       string `yaml:"kind" json:"kind"`
	Name       string `yaml:"name" json:"name"`
	Namespace  string `yaml:"namespace,omitempty" json:"namespace,omitempty"`
	// Spec is the object body (metadata/spec) as a free-form map.
	Spec map[string]any `yaml:"spec,omitempty" json:"spec,omitempty"`
	// ForObjectives optionally lists the objective ids this manifest exists
	// for. When every listed objective was folded away by solo auto-scaling
	// (FR-25), the manifest is not staged: nothing is left to fix in it. Empty
	// means the manifest is shared and always staged.
	ForObjectives []string `yaml:"forObjectives,omitempty" json:"forObjectives,omitempty"`
}

// LiveManifests returns the manifests to stage when the given objective ids
// were folded away: a manifest naming objectives is dropped only when all of
// them are folded; an unscoped manifest is always kept.
func (s Staging) LiveManifests(folded map[string]bool) []Manifest {
	if len(folded) == 0 {
		return s.Manifests
	}
	out := make([]Manifest, 0, len(s.Manifests))
	for _, mf := range s.Manifests {
		if len(mf.ForObjectives) > 0 && allFolded(mf.ForObjectives, folded) {
			continue
		}
		out = append(out, mf)
	}
	return out
}

func allFolded(ids []string, folded map[string]bool) bool {
	for _, id := range ids {
		if !folded[id] {
			return false
		}
	}
	return true
}

// RBACRef names the Role/ClusterRole template staged for a role (FR-22/88).
type RBACRef struct {
	Kind string `yaml:"kind" json:"kind"` // Role | ClusterRole
	Name string `yaml:"name" json:"name"`
}

// Chaos configures the module's chaos economy (FR-20).
type Chaos struct {
	Budget         int      `yaml:"budget" json:"budget"`                 // starting points
	RegenPerMinute int      `yaml:"regenPerMinute" json:"regenPerMinute"` // budget regen
	Packs          []string `yaml:"packs,omitempty" json:"packs,omitempty"`
	// TierThresholds maps escalation tier (2..5) to minutes elapsed.
	TierThresholds map[int]int `yaml:"tierThresholds,omitempty" json:"tierThresholds,omitempty"`
	// DirectorMode default: adaptive | manual.
	DirectorMode string `yaml:"directorMode,omitempty" json:"directorMode,omitempty"`
}

// Briefing is a role's private briefing and whispers (FR-69).
type Briefing struct {
	RoleID    string   `yaml:"roleId" json:"roleId"`
	Title     string   `yaml:"title" json:"title"`
	Body      string   `yaml:"body" json:"body"`
	RoleNotes string   `yaml:"roleNotes,omitempty" json:"roleNotes,omitempty"`
	Whispers  []string `yaml:"whispers,omitempty" json:"whispers,omitempty"`
}

// Quiz is a set of comprehension questions for a phase (FR-51).
type Quiz struct {
	Phase     string     `yaml:"phase" json:"phase"` // pre | post | debrief
	Questions []Question `yaml:"questions" json:"questions"`
}

// Question is a multiple-choice comprehension check.
type Question struct {
	ID              string   `yaml:"id" json:"id"`
	Question        string   `yaml:"question" json:"question"`
	Options         []Option `yaml:"options" json:"options"`
	CorrectOptionID string   `yaml:"correctOptionId" json:"correctOptionId"`
	Concept         string   `yaml:"concept,omitempty" json:"concept,omitempty"`
}

// Option is one answer option.
type Option struct {
	ID    string `yaml:"id" json:"id"`
	Label string `yaml:"label" json:"label"`
}
