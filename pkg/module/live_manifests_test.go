package module

import "testing"

func TestLiveManifestsDropsOnlyFullyFoldedOnes(t *testing.T) {
	s := Staging{Manifests: []Manifest{
		{Name: "shared"}, {Name: "a", ForObjectives: []string{"o1"}},
		{Name: "ab", ForObjectives: []string{"o1", "o2"}},
	}}
	if got := s.LiveManifests(nil); len(got) != 3 {
		t.Fatalf("no fold keeps all: %d", len(got))
	}
	got := s.LiveManifests(map[string]bool{"o1": true})
	if len(got) != 2 || got[0].Name != "shared" || got[1].Name != "ab" {
		t.Fatalf("got %+v", got)
	}
}
