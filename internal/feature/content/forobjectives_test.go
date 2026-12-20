package content

import (
	"testing"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

func loadOfficialBundle(t *testing.T) *pkgcontent.Bundle {
	t.Helper()
	b, err := pkgcontent.LoadFS(contentfs.Official, contentfs.Root)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// Every forObjectives id in the shipped modules names a real objective.
func TestOfficialForObjectivesExist(t *testing.T) {
	b := loadOfficialBundle(t)
	if rep := pkgcontent.Validate(b); !rep.Valid {
		t.Fatalf("official content invalid: %+v", rep.Errors)
	}
	for _, m := range b.Modules {
		ids := map[string]bool{}
		for _, o := range m.Objectives {
			ids[o.ID] = true
		}
		for _, mf := range m.Staging.Manifests {
			for _, id := range mf.ForObjectives {
				if !ids[id] {
					t.Errorf("%s: %s/%s forObjectives %q unknown", m.Slug, mf.Kind, mf.Name, id)
				}
			}
		}
	}
}

// A manifest a chaos incident of the module's packs targets is never tagged:
// folding must not stage-away what chaos acts on.
func TestOfficialForObjectivesSkipChaosTargets(t *testing.T) {
	b := loadOfficialBundle(t)
	packs := map[string]map[string]bool{}
	for _, cp := range b.ChaosPacks {
		names := map[string]bool{}
		for _, in := range cp.Incidents {
			if n := in.Effect.Params["name"]; n != "" {
				names[n] = true
			}
		}
		packs[cp.Slug] = names
	}
	for _, m := range b.Modules {
		targeted := map[string]bool{}
		for _, p := range m.Chaos.Packs {
			for n := range packs[p] {
				targeted[n] = true
			}
		}
		for _, mf := range m.Staging.Manifests {
			if len(mf.ForObjectives) > 0 && targeted[mf.Name] {
				t.Errorf("%s: %s/%s is tagged but targeted by chaos", m.Slug, mf.Kind, mf.Name)
			}
		}
	}
}

// Folding any subset of objectives keeps staged every manifest that an
// unfolded objective needs, and every untagged manifest.
func TestOfficialSoloFoldingKeepsNeededManifests(t *testing.T) {
	b := loadOfficialBundle(t)
	for _, m := range b.Modules {
		n := len(m.Objectives)
		for mask := 0; mask < 1<<n; mask++ {
			folded := map[string]bool{}
			for i, o := range m.Objectives {
				if mask&(1<<i) != 0 {
					folded[o.ID] = true
				}
			}
			live := map[string]bool{}
			for _, mf := range m.Staging.LiveManifests(folded) {
				live[mf.Kind+"/"+mf.Namespace+"/"+mf.Name] = true
			}
			for _, mf := range m.Staging.Manifests {
				needed := len(mf.ForObjectives) == 0
				for _, id := range mf.ForObjectives {
					if !folded[id] {
						needed = true
					}
				}
				key := mf.Kind + "/" + mf.Namespace + "/" + mf.Name
				if needed && !live[key] {
					t.Fatalf("%s: folding %v dropped needed manifest %s", m.Slug, folded, key)
				}
				if !needed && live[key] {
					t.Fatalf("%s: folding %v kept folded-only manifest %s", m.Slug, folded, key)
				}
			}
		}
	}
}
