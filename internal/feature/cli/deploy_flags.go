package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/deploy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// deployFlags are the operator-deploy flags shared by `operator deploy` and
// `session create`: version/image, session settings and the metrics choice.
type deployFlags struct {
	version, image              string
	name, language, rulesMode   string
	allowSpectators             bool
	metrics, metricsDestination string
	rolloutTimeout              string
	acknowledgeDisposable       bool
}

// bind registers the flags on cmd. Session settings default from the
// session.* config keys.
func (f *deployFlags) bind(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.StringVar(&f.version, "version", "", "operator version / image tag (default: this goose's version)")
	fl.StringVar(&f.image, "image", "", "full operator image reference (overrides --version)")
	fl.StringVar(&f.name, "name", "", "session name (default: session.name)")
	fl.StringVar(&f.language, "language", "", "default narrative language, BCP-47 (default: session.language)")
	fl.StringVar(&f.rulesMode, "rules-mode", "", "gathering rules: coop or race (default: session.rulesMode)")
	fl.BoolVar(&f.allowSpectators, "allow-spectators", true, "allow read-only spectator tokens")
	fl.StringVar(&f.metrics, "metrics", "", "anonymous metrics, a forced choice with no default: yes or no (asked if omitted)")
	fl.StringVar(&f.metricsDestination, "metrics-destination", "", "metrics collector endpoint (default: metrics.endpoint); needed for --metrics yes")
	fl.BoolVar(&f.acknowledgeDisposable, "acknowledge-disposable", false, "BYO only: non-interactively confirm the cluster is disposable (otherwise you must type the acknowledgement)")
	fl.StringVar(&f.rolloutTimeout, "rollout-timeout", "", "how long to wait for the operator to become ready (default 3m)")
}

// options builds deploy.Options, resolving the forced metrics choice: from
// --metrics, otherwise by asking with no default (FR-52).
func (f *deployFlags) options(cmd *cobra.Command, defaultVersion string) (deploy.Options, error) {
	cfg, err := config.Load(cmd.Flags())
	if err != nil {
		return deploy.Options{}, err
	}
	opts, err := f.baseOptions(cfg, defaultVersion, cmd.Flags().Changed)
	if err != nil {
		return opts, err
	}
	choice, err := resolveMetricsChoice(cmd, f.metrics)
	if err != nil {
		return opts, err
	}
	return f.withMetrics(opts, cfg, &choice)
}

// optionsWith is options without any prompting: the caller (the guided
// launcher) supplies the metrics answer. A nil answer is an error, never a
// default (FR-52).
func (f *deployFlags) optionsWith(cfg *config.Config, defaultVersion string, metrics *bool, changed func(string) bool) (deploy.Options, error) {
	opts, err := f.baseOptions(cfg, defaultVersion, changed)
	if err != nil {
		return opts, err
	}
	return f.withMetrics(opts, cfg, metrics)
}

// baseOptions resolves everything except the metrics choice.
func (f *deployFlags) baseOptions(cfg *config.Config, defaultVersion string, changed func(string) bool) (deploy.Options, error) {
	opts := deploy.Options{
		Version: f.version, Image: f.image, RolloutTimeout: f.rolloutTimeout,
		SessionName: cfg.Session.Name, Language: cfg.Session.Language,
		RulesMode: cfg.Session.RulesMode, AllowSpectators: cfg.Session.AllowSpectators,
	}
	if opts.Version == "" {
		opts.Version = defaultVersion
	}
	if f.name != "" {
		opts.SessionName = f.name
	}
	if f.language != "" {
		opts.Language = f.language
	}
	if f.rulesMode != "" {
		opts.RulesMode = f.rulesMode
	}
	if changed("allow-spectators") {
		opts.AllowSpectators = f.allowSpectators
	}
	if opts.RulesMode != "coop" && opts.RulesMode != "race" {
		return opts, fmt.Errorf("invalid rules mode %q (want coop or race)", opts.RulesMode)
	}
	return opts, nil
}

// withMetrics applies the forced metrics choice (FR-52) to opts.
func (f *deployFlags) withMetrics(opts deploy.Options, cfg *config.Config, choice *bool) (deploy.Options, error) {
	if choice == nil {
		return opts, fmt.Errorf("metrics choice required (FR-52): there is no default")
	}
	opts.MetricsChoice = choice
	if *choice {
		opts.MetricsDestination = f.metricsDestination
		if opts.MetricsDestination == "" {
			opts.MetricsDestination = cfg.Metrics.Endpoint
		}
		if opts.MetricsDestination == "" {
			return opts, fmt.Errorf("metrics enabled but no destination: pass --metrics-destination URL or `goose config set metrics.endpoint URL`")
		}
	}
	return opts, nil
}

// resolveMetricsChoice answers the FR-52 forced yes/no from the flag or by
// asking. There is deliberately no default: without a flag and without an
// answer on stdin the command fails.
func resolveMetricsChoice(cmd *cobra.Command, flag string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(flag)) {
	case "yes", "y", "true":
		return true, nil
	case "no", "n", "false":
		return false, nil
	case "":
	default:
		return false, fmt.Errorf("invalid --metrics %q (want yes or no)", flag)
	}
	out := cmd.OutOrStdout()
	cliui.Title(out, "Anonymous metrics")
	cliui.Muted(out, "Goose can send anonymous gameplay metrics (see `goose metrics catalog`). You must choose; there is no default.")
	ans, err := cliui.Choose(stdin(cmd), out, "Send anonymous metrics?", "yes", "no")
	if err != nil {
		return false, fmt.Errorf("metrics choice required (FR-52): pass --metrics yes|no or answer the prompt: %w", err)
	}
	return ans == "yes", nil
}
