package runs

import "sort"

// verbDepth ranks the four verbs by how deep the work is: reading the cluster
// is shallower than hardening it (FR-24 role-based difficulty).
var verbDepth = map[string]int{"investigate": 1, "fix": 2, "build": 3, "harden": 4}

// depthBand is the objective's difficulty band, 1 (gentle) .. 4 (deep).
func depthBand(d draft) int {
	if b, ok := verbDepth[d.Verb]; ok {
		return b
	}
	return 2
}

// bandFor is the band a goose of this level is matched with: 0–1 gentle,
// 2–3 working depth, 4–5 deep, 6 the deepest.
func bandFor(level int) int {
	switch {
	case level <= 1:
		return 1
	case level <= 3:
		return 2
	case level <= 5:
		return 3
	}
	return 4
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// eligible reports whether the seat's role may carry the objective: role-less
// objectives are open to everyone (open contribution), role-tagged ones go to
// the matching seats.
func eligible(d draft, s seat) bool {
	if len(d.RoleIDs) == 0 {
		return true
	}
	for _, r := range d.RoleIDs {
		if r == s.Role {
			return true
		}
	}
	return false
}

// matchLevels assigns personal objectives matched to each seat's level
// (FR-24). Every goose receives work at their depth; the load is balanced so a
// strong player does not hoard the table's tasks, and objectives nobody's role
// fits stay on the shared mission. The mission itself is unchanged: personal
// objectives are who leads, not a gate (open contribution).
func matchLevels(drafts []draft, seats []seat) []draft {
	order := make([]int, len(drafts))
	for i := range order {
		order[i] = i
	}
	// Deepest first so scarce deep tasks land on the most able eligible seat.
	sort.SliceStable(order, func(a, b int) bool { return depthBand(drafts[order[a]]) > depthBand(drafts[order[b]]) })
	load := make([]int, len(seats))
	capPerSeat := (len(drafts) + len(seats) - 1) / len(seats)
	for _, di := range order {
		best, bestCost := -1, 0
		for si, s := range seats {
			if !eligible(drafts[di], s) || load[si] >= capPerSeat {
				continue
			}
			cost := abs(depthBand(drafts[di])-bandFor(s.Level))*10 + load[si]
			if best == -1 || cost < bestCost {
				best, bestCost = si, cost
			}
		}
		if best >= 0 {
			drafts[di].Assignee = seats[best].PlayerID
			load[best]++
		}
	}
	return drafts
}
