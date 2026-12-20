package runs

import (
	"math"
	"sort"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// soloKeepRatio is the share of a group module's tasks one goose holds in
// parallel. The story, verbs and ending are unchanged (FR-25).
const soloKeepRatio = 0.6

// soloMinKeep is the floor of live tasks, so a small module is never trimmed.
const soloMinKeep = 3

// soloChaosScale trims the goose's parallel mischief for a lone player.
const soloChaosScale = 0.7

// scaleSolo auto-scales a group module for one goose: one player holds the
// whole mission (every task assigned to them, role gating dropped) while the
// number of parallel tasks falls. Tasks are folded away lowest-weight first,
// but never one a beat waits on (the story must play out the same), and never
// the last task of a verb (the same four verbs). A folded task keeps its
// concepts by moving to a surviving task of the same verb, so the learning
// coverage is unchanged, and the kept tasks absorb the folded weight so the
// score scale and ending are comparable to a full table.
func scaleSolo(drafts []draft, lone seat, critical map[string]bool) []draft {
	keep := int(math.Ceil(float64(len(drafts)) * soloKeepRatio))
	if keep < soloMinKeep {
		keep = soloMinKeep
	}
	perVerb := map[string]int{}
	totalWeight := 0.0
	for _, d := range drafts {
		perVerb[d.Verb]++
		totalWeight += d.Weight
	}
	live := len(drafts)
	order := make([]int, len(drafts))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return drafts[order[a]].Weight < drafts[order[b]].Weight })
	for _, i := range order {
		if live <= keep {
			break
		}
		d := &drafts[i]
		if critical[d.ID] || perVerb[d.Verb] <= 1 {
			continue
		}
		d.Folded = true
		perVerb[d.Verb]--
		live--
	}
	keptWeight := 0.0
	for i := range drafts {
		if !drafts[i].Folded {
			keptWeight += drafts[i].Weight
		}
	}
	for i := range drafts {
		d := &drafts[i]
		d.Assignee = lone.PlayerID
		d.RoleIDs = nil
		if d.Folded {
			continue
		}
		if keptWeight > 0 {
			d.Weight = d.Weight * totalWeight / keptWeight
		}
	}
	foldConcepts(drafts)
	return drafts
}

// foldConcepts moves each folded task's concepts onto a surviving task of the
// same verb and zeroes the folded task, so no concept is lost or double-counted.
func foldConcepts(drafts []draft) {
	for i := range drafts {
		f := &drafts[i]
		if !f.Folded {
			continue
		}
		for j := range drafts {
			k := &drafts[j]
			if !k.Folded && k.Verb == f.Verb {
				k.Concepts = unionStrings(k.Concepts, f.Concepts)
				break
			}
		}
		f.Concepts = nil
		f.Weight = 0
	}
}

func unionStrings(a, b []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, a...), b...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// soloModule returns the module adjusted for a lone goose: no cross-role
// coordination and a smaller chaos budget (fewer parallel incidents). The
// authored story, beats and verbs are untouched.
func soloModule(m module.Module) module.Module {
	m.DifficultyKnobs.CoordinationComplexity = 0
	m.DifficultyKnobs.ChaosIntensity = int(float64(m.DifficultyKnobs.ChaosIntensity) * soloChaosScale)
	if m.Chaos.Budget > 0 {
		m.Chaos.Budget = int(float64(m.Chaos.Budget) * soloChaosScale)
	}
	return m
}
