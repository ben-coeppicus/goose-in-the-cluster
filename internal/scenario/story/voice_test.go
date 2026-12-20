package story

import (
	"strings"
	"testing"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestDirectnessFor(t *testing.T) {
	cases := []struct {
		mood     api.NarratorMood
		scarcity int
		want     Directness
	}{
		{api.NarratorMoodCalm, 50, Plain},
		{api.NarratorMoodCalm, 90, Dry},
		{api.NarratorMoodWry, 50, Dry},
		{api.NarratorMoodWry, 10, Plain},
		{api.NarratorMoodCryptic, 50, Veiled},
		{api.NarratorMoodTaunting, 50, Riddling},
		{api.NarratorMoodChaotic, 100, Riddling},
		{api.NarratorMoodCalm, 0, Plain},
	}
	for _, c := range cases {
		if got := DirectnessFor(c.mood, c.scarcity); got != c.want {
			t.Errorf("DirectnessFor(%s,%d)=%d want %d", c.mood, c.scarcity, got, c.want)
		}
	}
}

// TestShapeHintNeverFalse is the FR-65 fairness property: at every directness
// and level the shaped hint is atmosphere plus a verbatim sentence-prefix of
// the authored hint, and level 3 is always delivered whole.
func TestShapeHintNeverFalse(t *testing.T) {
	authored := "Check the CronJob schedule. It runs at midnight; the pod restarts follow."
	for dir := Plain; dir <= Riddling; dir++ {
		for level := 1; level <= 3; level++ {
			got := ShapeHint(authored, level, dir, "seed")
			if level == 3 || dir < Veiled {
				if !strings.Contains(got, authored) {
					t.Errorf("dir=%d level=%d must keep the full hint, got %q", dir, level, got)
				}
				continue
			}
			if !strings.Contains(got, "Check the CronJob schedule.") {
				t.Errorf("dir=%d level=%d lost the truthful lead: %q", dir, level, got)
			}
			if strings.Contains(got, "midnight") {
				t.Errorf("dir=%d level=%d should be more oblique: %q", dir, level, got)
			}
		}
	}
	if got := ShapeHint(authored, 1, Plain, "s"); got != authored {
		t.Errorf("calm hints are plain, got %q", got)
	}
}

func TestVoiceKeepsTextVerbatim(t *testing.T) {
	text := "The cluster is quiet."
	for dir := Plain; dir <= Riddling; dir++ {
		got := Voice(text, dir, "s")
		if !strings.HasPrefix(got, text) {
			t.Errorf("dir=%d altered the text: %q", dir, got)
		}
		if (dir == Plain || dir == Dry) && got != text {
			t.Errorf("dir=%d should not add asides: %q", dir, got)
		}
	}
}

func TestFramesAssertNothing(t *testing.T) {
	for dir, fs := range frames {
		for _, f := range fs {
			if strings.ContainsAny(f, "0123456789") {
				t.Errorf("frame for dir %d states a figure: %q", dir, f)
			}
		}
	}
}
