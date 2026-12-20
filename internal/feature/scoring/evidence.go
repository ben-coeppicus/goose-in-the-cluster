package scoring

import "time"

// ObjectiveFact is the scoring-relevant slice of an objective. Only monitored
// state counts: a declaration alone never earns points (FR-31).
type ObjectiveFact struct {
	Weight     float64
	Progress   float64 // 0–100
	Verified   bool
	VerifiedAt time.Time
}

// AlertFact is one chaos incident and how quickly it was contained.
type AlertFact struct {
	FiredAt     time.Time
	ContainedAt time.Time // zero when still active
}

// ResourceFact summarises the most recent cluster vitals for cost scoring.
type ResourceFact struct {
	Measured    bool
	Utilization []float64 // per-node mean of cpu/memory percent
	Restarts    int
	Desired     int
	Ready       int
}

// RunEvidence is the flock-level evidence shared by every player in a run.
type RunEvidence struct {
	Started    time.Time
	Budget     time.Duration
	Solo       bool
	Objectives []ObjectiveFact
	Alerts     []AlertFact
	Resources  ResourceFact
}

// QuizFact is a player's score for one quiz phase.
type QuizFact struct {
	Taken bool
	Score float64 // 0–100
}

// PlayerEvidence is the per-player evidence for a run.
type PlayerEvidence struct {
	HintLevels []int // level of each hint requested
	Ratings    []int // instructor ratings 1–5 addressed to the player
	Flags      int   // interference flags raised against the player

	Messages     int // table messages sent (coordination)
	Mentoring    MentoringFact
	HonksAnswers int // honks answered by the player's flock
	IgnoredHonks bool

	RunBadges          int // badges awarded from this run's verified play
	Pre, Post, Debrief QuizFact
	Retained           int // concepts re-demonstrated that earlier runs already badged
}

// MentoringFact counts a player's mentoring activity in the run window. The
// Cross* fields are the cross-flock subset of the totals, which count double
// (modes.md).
type MentoringFact struct {
	Mentor, Learner, Handoffs            int
	CrossMentor, CrossLearner, CrossHand int
}
