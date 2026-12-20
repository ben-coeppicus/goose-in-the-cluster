package deploy

import (
	"bytes"
	"embed"
	"fmt"
	"strconv"
	"strings"
	"text/template"
)

//go:embed manifests/*.yaml
var manifestFS embed.FS

// manifestData is the template input of the embedded manifests.
type manifestData struct {
	Image, VersionLabel              string
	SessionName, Language, RulesMode string
	AllowSpectators, ClusterPath     string
	MetricsConsent, MetricsCollector string
	MetricsEndpoint, HostKey         string
}

// quote renders a string as a YAML double-quoted scalar.
func quote(v any) string { return strconv.Quote(fmt.Sprint(v)) }

// labelSafe maps a version onto a valid label value.
func labelSafe(v string) string {
	v = strings.Map(func(r rune) rune {
		if r == '+' {
			return '-'
		}
		return r
	}, v)
	if len(v) > 63 {
		v = v[:63]
	}
	return strings.Trim(v, "-_.")
}

// data derives template input from options, applying non-forced defaults
// (never for the metrics choice, which Deploy validates beforehand).
func (o Options) data(t Target, hostKey string) manifestData {
	version := o.Version
	if version == "" {
		version = "dev"
	}
	image := o.Image
	if image == "" {
		image = DefaultRepository + ":" + version
	}
	d := manifestData{
		Image: image, VersionLabel: labelSafe(version),
		SessionName:     orDefault(o.SessionName, "GOOSE table"),
		Language:        orDefault(o.Language, "en"),
		RulesMode:       orDefault(o.RulesMode, "coop"),
		AllowSpectators: strconv.FormatBool(o.AllowSpectators),
		ClusterPath:     "provisioned",
		MetricsConsent:  "no", MetricsCollector: "noop",
		HostKey: hostKey,
	}
	if t.BYO {
		d.ClusterPath = "byo"
	}
	if o.MetricsChoice != nil && *o.MetricsChoice {
		d.MetricsConsent, d.MetricsCollector, d.MetricsEndpoint = "yes", "http", o.MetricsDestination
	}
	return d
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

// render produces the multi-document operator manifest.
func render(d manifestData) ([]byte, error) {
	entries, err := manifestFS.ReadDir("manifests")
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, e := range entries {
		raw, err := manifestFS.ReadFile("manifests/" + e.Name())
		if err != nil {
			return nil, err
		}
		tpl, err := template.New(e.Name()).Funcs(template.FuncMap{"q": quote}).Option("missingkey=error").Parse(string(raw))
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		if err := tpl.Execute(&out, d); err != nil {
			return nil, fmt.Errorf("render %s: %w", e.Name(), err)
		}
		out.WriteString("\n---\n")
	}
	return out.Bytes(), nil
}
