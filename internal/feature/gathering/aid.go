package gathering

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
)

// AidKind classifies a mutual-aid act (modes.md rule 5).
type AidKind string

// Mutual-aid kinds that earn teamwork points.
const (
	AidFix       AidKind = "fix"       // a cross-flock fix inside another flock's territory
	AidFinding   AidKind = "finding"   // a finding shared with another flock
	AidMentoring AidKind = "mentoring" // explaining or demonstrating to another goose
)

// AidPoints returns the teamwork award for an aid act. Cross-flock mentoring
// counts double (rule 5); same-flock aid earns nothing here because it is the
// ordinary mentor mechanic scored elsewhere.
func AidPoints(kind AidKind, crossFlock bool) float64 {
	if !crossFlock {
		return 0
	}
	switch kind {
	case AidFix:
		return CrossFlockFixPoints
	case AidFinding:
		return SharedFindingPoints
	case AidMentoring:
		return MentoringPoints * 2
	}
	return 0
}

// RecordAid scores a mutual-aid act by actorID toward targetFlockID. It is
// cross-flock only when the actor belongs to a different flock; it returns the
// points awarded (0 when same flock).
func (s *Service) RecordAid(ctx context.Context, kind AidKind, actorID, targetFlockID string) (float64, error) {
	actor, err := s.st.Q.GetPlayer(ctx, actorID)
	if err != nil {
		return 0, apperr.NotFound("player-not-found", "no such player")
	}
	cross := actor.FlockID != nil && targetFlockID != "" && *actor.FlockID != targetFlockID
	pts := AidPoints(kind, cross)
	if pts == 0 {
		return 0, nil
	}
	if !s.awardPlayer(ctx, actorID, pts) {
		return 0, nil
	}
	return pts, nil
}
