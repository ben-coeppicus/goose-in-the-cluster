package content

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func TestValidateRejectsUnknownForObjectives(t *testing.T) {
	m := module.Module{Slug: "m", Title: "M",
		Beats:          []module.Beat{{ID: "b"}},
		Objectives:     []module.Objective{{ID: "o1", Title: "O", Verb: "fix", Verification: "monitoring"}},
		ScoringWeights: module.ScoringWeights{Correctness: 1},
		Staging: module.Staging{Manifests: []module.Manifest{
			{Kind: "ConfigMap", Name: "ok", ForObjectives: []string{"o1"}},
			{Kind: "ConfigMap", Name: "bad", ForObjectives: []string{"nope"}},
		}}}
	rep := Validate(&Bundle{Modules: []module.Module{m}})
	if rep.Valid {
		t.Fatal("want invalid")
	}
	found := false
	for _, e := range rep.Errors {
		if e.Rule == "manifest-forobjectives" {
			found = true
		}
	}
	if !found {
		t.Fatalf("no manifest-forobjectives error: %+v", rep.Errors)
	}
}
