package story

import (
	"hash/fnv"
	"strings"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Directness is how plainly the guide goose speaks (FR-59). It scales with the
// narrator mood (chaos pressure) and the module's information scarcity.
type Directness int

// Directness levels, from warm and clear to riddling.
const (
	Plain Directness = iota
	Dry
	Veiled
	Riddling
)

// DirectnessFor maps mood plus the InformationScarcity knob (0-100) to a
// directness. High scarcity pushes one step more cryptic, low scarcity one step
// clearer, so difficulty and chaos both shape the voice.
func DirectnessFor(mood api.NarratorMood, scarcity int) Directness {
	d := Plain
	switch mood {
	case api.NarratorMoodWry:
		d = Dry
	case api.NarratorMoodCryptic:
		d = Veiled
	case api.NarratorMoodTaunting, api.NarratorMoodChaotic:
		d = Riddling
	}
	switch {
	case scarcity >= 70 && d < Riddling:
		d++
	case scarcity > 0 && scarcity <= 20 && d > Plain:
		d--
	}
	return d
}

// Fairness boundary (FR-65): frames are closed sets of purely atmospheric
// phrases that assert nothing about the cluster, the module or the goose's
// plans, so no frame can ever state something false. Substance comes only from
// authored text or real state and is passed through untouched or truncated at
// a sentence boundary (less direct, never different).
var frames = map[Directness][]string{
	Plain:    {""},
	Dry:      {"Honkbert, drily: ", "Honkbert, without enthusiasm: "},
	Veiled:   {"Honkbert, in his riddling voice: ", "Honkbert, half to himself: "},
	Riddling: {"Honkbert, as the lights flicker: ", "Honkbert, over the honking: "},
}

// taunts are atmospheric asides appended at the cryptic tiers; like frames they
// assert nothing checkable.
var taunts = map[Directness][]string{
	Veiled:   {" Read closely.", " Not everything that shouts is true."},
	Riddling: {" Mind the honking.", " Honk. Honk. Think."},
}

func pick(list []string, seed string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(seed))
	return list[int(h.Sum32())%len(list)]
}

// firstSentence returns text up to and including its first sentence break.
func firstSentence(text string) string {
	for i := 0; i+1 < len(text); i++ {
		switch text[i] {
		case '.', '!', '?', ';':
			if text[i+1] == ' ' || text[i+1] == '\n' {
				return strings.TrimSpace(text[:i+1])
			}
		}
	}
	return strings.TrimSpace(text)
}

// ShapeHint voices an authored hint for the current directness. Level 3 is
// always delivered in full; at the cryptic tiers levels 1-2 are cut to their
// first sentence. The remaining text is verbatim, so the hint can be oblique
// but never false (FR-59/65). seed varies the frame deterministically.
func ShapeHint(text string, level int, dir Directness, seed string) string {
	body := text
	if level < 3 && dir >= Veiled {
		body = firstSentence(text)
	}
	if dir == Plain {
		return body
	}
	out := pick(frames[dir], seed) + body
	if t, ok := taunts[dir]; ok {
		out += pick(t, seed+"t")
	}
	return out
}

// Voice shapes a narrator line (text is kept verbatim) with a mood-fitting
// atmospheric aside at the cryptic tiers.
func Voice(text string, dir Directness, seed string) string {
	if t, ok := taunts[dir]; ok {
		return text + pick(t, seed)
	}
	return text
}
