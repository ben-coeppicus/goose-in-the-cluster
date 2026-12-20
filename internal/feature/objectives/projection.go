// Package objectives owns the live objective tracker: the run's objectives
// with monitoring progress and evidence. Secret objectives (FR-27/69) are
// included only for the owning player or the host.
package objectives

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// objective projects an objective row to the API Objective.
func objective(o storegen.Objective) api.Objective {
	obj := api.Objective{
		Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
		Verification: api.VerificationMode(o.Verification), State: api.ObjectiveState(o.State),
		Progress: float32(o.Progress), Weight: float32(o.Weight), Scope: api.ObjectiveScope(o.Scope),
		Secret: o.Secret != 0, Description: strPtr(o.Description),
		AssigneePlayerId: o.AssigneePlayerID,
	}
	if o.VerifiedAt != nil {
		t := parseTime(*o.VerifiedAt)
		obj.VerifiedAt = &t
	}
	if concepts := jsonx.Strings(o.Concepts); len(concepts) > 0 {
		obj.Concepts = &concepts
	}
	if evidence := jsonx.Strings(o.Evidence); len(evidence) > 0 {
		obj.Evidence = &evidence
	}
	if roles := jsonx.Strings(o.AssignedRoleIds); len(roles) > 0 {
		rr := make([]api.RoleId, 0, len(roles))
		for _, r := range roles {
			rr = append(rr, api.RoleId(r))
		}
		obj.AssignedRoleIds = &rr
	}
	return obj
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
