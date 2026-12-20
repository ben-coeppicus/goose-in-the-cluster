package abilities

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

type entry struct{ run effect }

// byID are the launch roster's abilities with their own behaviour; any other
// ability (community roles) gets its kind's generic effect.
var byID = map[string]effect{
	// request reports
	"rbac-audit":      reportRBAC,
	"traffic-map":     reportTraffic,
	"trace-request":   reportTrace,
	"pipeline-report": reportPipeline,
	"vitals-snapshot": reportVitals,
	"clue-trail":      reportClues,
	"change-record":   reportChanges,
	"fresh-eyes":      reportFreshEyes,
	// narrative favors
	"interview-the-author": favorInterview,
	"mentor-ping":          favorMentor,
	"breach-ruling":        favorBreachRuling,
	"delegate":             favorDelegate,
	"call-the-honk":        favorHonk,
	// one-time interventions
	"freeze-the-storm":  interveneFreeze(freezeStorm),
	"freeze-releases":   interveneFreeze(freezeReleases),
	"emergency-reroute": interveneContain("infrastructure", "network"),
	"revoke-access":     interveneContain("security"),
	"force-the-vote":    interveneVote,
	// tool shortcuts
	"rollback-helper": shortcutRollback,
	"starter-helper":  shortcutStarter,
	"dns-check":       shortcutDNS,
	"signal-filter":   shortcutSignal,
	"gitops-helper":   shortcutGitOps,
	"triage-helper":   shortcutTriage,
}

// byKind are the generic effects for abilities that have no specific one.
var byKind = map[string]effect{
	string(api.AbilityResultKindReport):       reportRunSummary,
	string(api.AbilityResultKindFavor):        favorGeneric,
	string(api.AbilityResultKindIntervention): interveneFreeze(freezeStorm),
	string(api.AbilityResultKindShortcut):     shortcutTriage,
}

func lookup(g storegen.AbilityGrant) entry {
	if e, ok := byID[g.AbilityID]; ok {
		return entry{run: e}
	}
	if e, ok := byKind[g.Kind]; ok {
		return entry{run: e}
	}
	return entry{run: reportRunSummary}
}

func (e entry) apply(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
	return e.run(ctx, s, a, res)
}

// --- result setters -------------------------------------------------------

func setReport(res *api.AbilityResult, title, body string, data map[string]any) {
	r := &struct {
		Body  *string         `json:"body,omitempty"`
		Data  *map[string]any `json:"data,omitempty"`
		Title *string         `json:"title,omitempty"`
	}{Title: &title, Body: &body}
	if len(data) > 0 {
		r.Data = &data
	}
	res.Report = r
}

func setLine(res *api.AbilityResult, speaker api.NarratorLineSpeaker, text string) {
	line := api.NarratorLine{
		Id: ids.New(), Speaker: speaker, Tone: api.NarratorToneWarm, At: res.At, Text: text,
	}
	res.Line = &line
}

func setEffect(res *api.AbilityResult, name string) { res.Effect = &name }

func setHelper(res *api.AbilityResult, title string, steps, commands []string) {
	res.Helper = &struct {
		Commands *[]string `json:"commands,omitempty"`
		Steps    *[]string `json:"steps,omitempty"`
		Title    *string   `json:"title,omitempty"`
	}{Title: &title, Steps: &steps, Commands: &commands}
}
