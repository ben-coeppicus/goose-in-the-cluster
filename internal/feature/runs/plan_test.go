package runs

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func planObjs(specs ...module.Objective) []module.Objective { return specs }

func planObj(id, verb string, weight float64, roles ...string) module.Objective {
	return module.Objective{ID: id, Title: id, Verb: verb, Verification: "monitoring", Weight: weight, RoleIDs: roles, Concepts: []string{"c-" + id}}
}

func draftByID(ds []draft, id string) draft {
	for _, d := range ds {
		if d.ID == id {
			return d
		}
	}
	return draft{}
}

func TestLevelOf(t *testing.T) {
	tests := []struct {
		rank, role string
		want       int
	}{
		{"intern-goose", "sre", 0},
		{"senior-goose", "sre", 3},
		{"chief-goose", "intern", 1}, // the intern seat is always the safe seat
		{"gosling", "intern", 1},
		{"mystery", "dev", 0},
	}
	for _, tc := range tests {
		if got := levelOf(tc.rank, tc.role); got != tc.want {
			t.Errorf("levelOf(%q,%q) = %d, want %d", tc.rank, tc.role, got, tc.want)
		}
	}
}

func TestAdaptivePersonalObjectivesMatchLevel(t *testing.T) {
	o := planObjs(planObj("read", "investigate", 1), planObj("patch", "fix", 1), planObj("ship", "build", 1), planObj("lock", "harden", 1))
	seats := []seat{
		{PlayerID: "newbie", Role: "intern", Level: 0},
		{PlayerID: "vet", Role: "sre", Level: 6},
	}
	got := buildPlan(o, seats, planOpts{})
	if a := draftByID(got, "read").Assignee; a != "newbie" {
		t.Errorf("the gentlest task should go to the beginner, got %q", a)
	}
	if a := draftByID(got, "lock").Assignee; a != "vet" {
		t.Errorf("the deepest task should go to the expert, got %q", a)
	}
	load := map[string]int{}
	for _, d := range got {
		load[d.Assignee]++
	}
	if load["newbie"] != 2 || load["vet"] != 2 {
		t.Errorf("load should balance across seats, got %v", load)
	}
}

func TestAdaptiveRespectsRolesAndOpenContribution(t *testing.T) {
	o := planObjs(planObj("rbac", "harden", 1, "security"), planObj("open", "fix", 1), planObj("net", "fix", 1, "network"))
	seats := []seat{{PlayerID: "sec", Role: "security", Level: 4}, {PlayerID: "dev", Role: "developer", Level: 2}}
	got := buildPlan(o, seats, planOpts{})
	if draftByID(got, "rbac").Assignee != "sec" {
		t.Error("a role-tagged objective goes to a matching role")
	}
	if draftByID(got, "net").Assignee != "" {
		t.Error("no network goose seated: the objective stays on the shared mission (open contribution)")
	}
	if draftByID(got, "open").Assignee == "" {
		t.Error("role-less objectives are open to all and should be assigned")
	}
}

func TestSoloAutoScalingKeepsStoryVerbsAndWeight(t *testing.T) {
	o := planObjs(
		planObj("a", "investigate", 1, "observability"), planObj("b", "investigate", 1, "sre"),
		planObj("c", "fix", 2, "developer"), planObj("d", "fix", 1, "sre"), planObj("e", "fix", 1, "network"),
		planObj("f", "build", 2, "release"), planObj("g", "build", 1, "developer"),
		planObj("h", "harden", 3, "security"), planObj("i", "harden", 1, "security"), planObj("j", "harden", 1, "lead"),
	)
	critical := map[string]bool{"e": true} // a beat waits on e even though it is light
	got := buildPlan(o, []seat{{PlayerID: "solo", Role: "sre", Level: 2}}, planOpts{Solo: true, StoryCritical: critical})

	var live, folded int
	verbs := map[string]bool{}
	var weight float64
	concepts := map[string]bool{}
	for _, d := range got {
		if d.Assignee != "solo" || len(d.RoleIDs) != 0 {
			t.Fatalf("one goose holds the whole mission without role gating: %+v", d)
		}
		if d.Folded {
			folded++
			if d.Weight != 0 || len(d.Concepts) != 0 {
				t.Errorf("a folded task carries no weight or concepts: %+v", d)
			}
			continue
		}
		live++
		verbs[d.Verb] = true
		weight += d.Weight
		for _, c := range d.Concepts {
			concepts[c] = true
		}
	}
	if live != 6 || folded != 4 { // ceil(10*0.6)
		t.Errorf("live=%d folded=%d, want 6/4", live, folded)
	}
	if len(verbs) != 4 {
		t.Errorf("all four verbs must survive, got %v", verbs)
	}
	if draftByID(got, "e").Folded {
		t.Error("a story-critical objective must never be folded")
	}
	if weight < 13.999 || weight > 14.001 { // original total: 1+1+2+1+1+2+1+3+1+1 = 14
		t.Errorf("kept tasks must absorb the full weight, got %v", weight)
	}
	for _, o := range o {
		if !concepts["c-"+o.ID] {
			t.Errorf("concept %s lost to folding", o.ID)
		}
	}
}

func TestSoloSmallModuleIsNotTrimmed(t *testing.T) {
	o := planObjs(planObj("a", "fix", 1), planObj("b", "fix", 1), planObj("c", "build", 1))
	for _, d := range buildPlan(o, []seat{{PlayerID: "solo"}}, planOpts{Solo: true}) {
		if d.Folded {
			t.Errorf("modules at or under the floor keep every task: %+v", d)
		}
	}
}

func TestSoloModuleScalesChaos(t *testing.T) {
	m := module.Module{DifficultyKnobs: module.DifficultyKnobs{ChaosIntensity: 80, CoordinationComplexity: 60}, Chaos: module.Chaos{Budget: 100}}
	s := soloModule(m)
	if s.DifficultyKnobs.CoordinationComplexity != 0 || s.DifficultyKnobs.ChaosIntensity != 56 || s.Chaos.Budget != 70 {
		t.Errorf("solo module = %+v", s)
	}
	if m.Chaos.Budget != 100 {
		t.Error("soloModule must not mutate its argument")
	}
}

func TestSecretObjectivesAreNotPlannedAsMission(t *testing.T) {
	o := planObjs(planObj("a", "fix", 1), module.Objective{ID: "s", Secret: true, Verb: "fix"})
	if got := buildPlan(o, nil, planOpts{}); len(got) != 1 {
		t.Fatalf("secret objectives are the saboteur setup's job, got %d drafts", len(got))
	}
}
