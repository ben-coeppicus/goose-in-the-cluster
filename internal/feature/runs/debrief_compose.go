package runs

import (
	"fmt"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// ending names how a run ended. There is no hard fail (FR-34): every ending is
// a true account of what the cluster showed, never a verdict of "you lost".
type ending string

const (
	endingFullWin ending = "full-win" // every monitored objective verified
	endingPartial ending = "partial"  // real progress, some gaps
	endingRough   ending = "rough"    // little landed — still a lesson
)

// debriefInput is everything the pure debrief composition needs.
type debriefInput struct {
	Objectives []storegen.Objective // visible (non-secret) objectives
	Alerts     []storegen.ChaosAlert
	Defeated   bool // the goose was beaten by counterplay (FR-21)
	TrailLen   int
}

// monitored reports whether an objective can score at all: bare declarations
// never earn points (FR-31), so they do not decide the ending.
func monitored(o storegen.Objective) bool {
	return o.Verification != string(api.VerificationModeDeclaration)
}

// endingFor reads the ending from what monitoring verified.
func endingFor(objs []storegen.Objective, defeated bool) ending {
	verified, total, progress := 0, 0, 0.0
	for _, o := range objs {
		if !monitored(o) {
			continue
		}
		total++
		progress += o.Progress
		if o.State == string(api.ObjectiveStateVerified) {
			verified++
		}
	}
	switch {
	case total > 0 && verified == total:
		return endingFullWin
	case verified > 0 || progress > 0 || defeated:
		return endingPartial
	default:
		return endingRough
	}
}

// summaryText is the honest one-line ending. Counts are computed, never guessed.
func summaryText(in debriefInput) string {
	verified, total := 0, 0
	for _, o := range in.Objectives {
		if monitored(o) {
			total++
			if o.State == string(api.ObjectiveStateVerified) {
				verified++
			}
		}
	}
	tally := fmt.Sprintf("Monitoring verified %d of %d objectives.", verified, total)
	var tail string
	switch endingFor(in.Objectives, in.Defeated) {
	case endingFullWin:
		tail = "A clean ending — every fix held against real cluster state."
	case endingPartial:
		tail = "A partial ending: the parts that held are banked, and what slipped is named below."
	default:
		tail = "A rough night, and every run ends in lessons — here is exactly what to try next."
	}
	if in.Defeated {
		tail = "The goose was beaten by counterplay, and the story moved to its finale. " + tail
	}
	return tally + " " + tail
}

// objectiveSection renders one objective, with its evidence or its gaps.
func objectiveSection(o storegen.Objective) api.DebriefSection {
	oid := o.ID
	body := debriefBody(o)
	if lines := jsonx.Strings(o.Evidence); len(lines) > 0 {
		body += " " + strings.Join(lines, "; ") + "."
	}
	return api.DebriefSection{Title: o.Title, Body: body, ObjectiveIds: &[]string{oid}}
}

// slippedSection lists what did not verify and why; nil when nothing slipped.
func slippedSection(objs []storegen.Objective) *api.DebriefSection {
	var lines []string
	var ids []string
	for _, o := range objs {
		if o.State == string(api.ObjectiveStateVerified) {
			continue
		}
		ids = append(ids, o.ID)
		why := "no monitored evidence by the reckoning"
		if ev := jsonx.Strings(o.Evidence); len(ev) > 0 {
			why = strings.TrimPrefix(strings.Join(ev, "; "), "slipped: ")
		}
		lines = append(lines, fmt.Sprintf("- %s (%.0f%%): %s", o.Title, o.Progress, why))
	}
	if len(lines) == 0 {
		return nil
	}
	return &api.DebriefSection{
		Title:        "What slipped, and why",
		Body:         "Scored on what the cluster showed, not on effort:\n" + strings.Join(lines, "\n"),
		ObjectiveIds: &ids,
	}
}

// gooseSection recounts the goose's night by layer, so the flock sees which
// mischief reached them (FR-19/20).
func gooseSection(alerts []storegen.ChaosAlert, defeated bool) *api.DebriefSection {
	if len(alerts) == 0 && !defeated {
		return nil
	}
	layers := map[string]int{}
	contained := 0
	for _, a := range alerts {
		layers[a.Layer]++
		if a.ContainedAt != nil {
			contained++
		}
	}
	parts := []string{}
	for _, l := range []string{"workload", "infrastructure", "security", "misinformation"} {
		if layers[l] > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", layers[l], l))
		}
	}
	body := fmt.Sprintf("The goose struck %d time(s) (%s); the flock contained %d.", len(alerts), strings.Join(parts, ", "), contained)
	if defeated {
		body += " The flock defeated the goose by counterplay."
	}
	return &api.DebriefSection{Title: "The goose's night", Body: body}
}

// trailSection points at the replay audit trail (FR-32).
func trailSection(n int) *api.DebriefSection {
	if n == 0 {
		return nil
	}
	return &api.DebriefSection{
		Title: "The replay trail",
		Body:  fmt.Sprintf("%d moments were recorded in the audit trail — replay it to see exactly how the night unfolded.", n),
	}
}

// scoreChaseSection frames score chasing (FR-44): compare to the personal best.
func scoreChaseSection(score, best float64, bestIsThisRun bool) api.DebriefSection {
	body := fmt.Sprintf("You scored %.0f. Your best on this module is %.0f — chase it.", score, best)
	if bestIsThisRun {
		body = fmt.Sprintf("A new personal best: %.0f. Replay with a twist to chase it again.", score)
	}
	return api.DebriefSection{Title: "Score chase", Body: body}
}
