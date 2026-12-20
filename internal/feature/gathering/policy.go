package gathering

import "time"

// Co-op gathering scoring policy (modes.md rules 4–6). Points are deltas on the
// 0–100 teamwork dimension, applied per player of the benefiting flock.
const (
	// HonkAnswerPoints is awarded to each member of a flock that answers a honk.
	HonkAnswerPoints = 8.0
	// IgnoredHonkPenalty is deducted at the debrief from a flock that never
	// answered any honk although others called for aid.
	IgnoredHonkPenalty = 10.0
	// CrossFlockFixPoints rewards an honest cross-flock fix (mutual aid).
	CrossFlockFixPoints = 5.0
	// SharedFindingPoints rewards a finding shared with another flock.
	SharedFindingPoints = 3.0
	// MentoringPoints rewards mentoring; cross-flock mentoring counts double.
	MentoringPoints = 3.0
	// SharedFatePoints is awarded to every flock when a shared-fate objective
	// is verified by the whole cluster.
	SharedFatePoints = 6.0

	// HonkTTL is how long a honk stays open before it expires unanswered.
	HonkTTL = 10 * time.Minute
	// GriefEscalationThreshold is the number of grief rulings against one flock
	// after which the session shifts toward race rules (modes.md rule 6).
	GriefEscalationThreshold = 3
	// GriefPenaltyPoints is the teamwork penalty applied to a grief ruling.
	GriefPenaltyPoints = 5.0
)
