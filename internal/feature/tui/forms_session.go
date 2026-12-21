package tui

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"
)

var errChooseMetrics = errors.New("choose yes or no: there is no default")

// newSessionForm asks the session settings and the forced metrics choice
// (FR-52): one form, three groups, no default for the metrics answer.
func newSessionForm(cfg ConfigInfo, onDone func(SessionSettings) (screen, tea.Cmd), onBack func() (screen, tea.Cmd)) screen {
	d := cfg.SessionDefaults
	if d.Language == "" {
		d.Language = "en"
	}
	if d.RulesMode == "" {
		d.RulesMode = "coop"
	}
	name, lang, rules, spectators := d.Name, d.Language, d.RulesMode, d.AllowSpectators
	metrics, dest := "", cfg.MetricsEndpoint

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewInput().Title("Session name").Value(&name),
			huh.NewInput().Title("Language").Description("BCP-47, e.g. en or de").Value(&lang),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Rules mode").Options(
				huh.NewOption("coop (everyone works together)", "coop"),
				huh.NewOption("race (flocks compete)", "race"),
			).Value(&rules),
			huh.NewConfirm().Title("Allow spectators?").Value(&spectators),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Send anonymous metrics?").
				Description("You must choose. See `goose metrics catalog` for what is sent.").
				Options(
					huh.NewOption("— choose —", ""),
					huh.NewOption("yes", "yes"),
					huh.NewOption("no", "no"),
				).Value(&metrics).
				Validate(func(v string) error {
					if v == "" {
						return errChooseMetrics
					}
					return nil
				}),
		),
		huh.NewGroup(
			huh.NewInput().Title("Metrics destination").Description("Collector endpoint URL").Value(&dest).
				Validate(func(v string) error {
					if strings.TrimSpace(v) == "" {
						return errors.New("a destination is required when metrics are on")
					}
					return nil
				}),
		).WithHideFunc(func() bool { return metrics != "yes" }),
	)
	return newFormScreen("Session settings", nil, form, func() (screen, tea.Cmd) {
		st := SessionSettings{
			Name: name, Language: lang, RulesMode: rules, AllowSpectators: spectators,
			MetricsChosen: true, Metrics: metrics == "yes",
		}
		if st.Metrics {
			st.MetricsDestination = strings.TrimSpace(dest)
		}
		return onDone(st)
	}, onBack)
}
