package runs

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// seat is one seated goose as the objective planner sees them.
type seat struct {
	PlayerID string
	Role     string
	Level    int // 0 (intern-goose) .. 6 (chief-goose)
}

// draft is an objective about to be created for a run: the authored
// declaration plus the engine's per-run decisions.
type draft struct {
	module.Objective
	Assignee string // personal objective owner (adaptive/solo/secret); "" = shared mission
	Folded   bool   // solo auto-scaling folded this task into the lone goose's story
}

// planOpts selects how the module's objectives are shaped for this table.
type planOpts struct {
	Solo bool
	// StoryCritical objective ids are referenced by beat triggers and must
	// survive solo scaling so the story plays out identically.
	StoryCritical map[string]bool
}

// rankLevels orders the career ladder awarded at the debrief (rankForPoints).
var rankLevels = map[string]int{
	"intern-goose": 0, "gosling": 1, "goose": 2, "senior-goose": 3,
	"staff-goose": 4, "principal-goose": 5, "chief-goose": 6,
}

// levelOf maps a career rank to a level, with role-based difficulty: the intern
// seat is the safe seat for beginners and never carries more than a gosling's
// depth, whatever the player's career.
func levelOf(rank, role string) int {
	lvl := rankLevels[rank]
	if role == "intern" && lvl > 1 {
		lvl = 1
	}
	return lvl
}

// buildPlan shapes the module's public objectives for the table: solo
// auto-scaling for one goose, adaptive personal objectives for a mixed-level
// table, or the plain shared mission otherwise. Secret objectives are added by
// the saboteur setup, not here.
func buildPlan(objectives []module.Objective, seats []seat, o planOpts) []draft {
	var drafts []draft
	for _, ob := range objectives {
		if !ob.Secret {
			drafts = append(drafts, draft{Objective: ob})
		}
	}
	switch {
	case o.Solo && len(seats) >= 1:
		return scaleSolo(drafts, seats[0], o.StoryCritical)
	case len(seats) > 1:
		return matchLevels(drafts, seats)
	}
	return drafts
}
