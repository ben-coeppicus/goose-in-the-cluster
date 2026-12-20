// Package doctor runs the readiness checks behind `goose doctor` and the
// daemon's /local/readiness endpoint (FR-6/82): kubeconfig, reachability,
// credentials & permissions, tooling, cluster version, operator health and
// CLI↔operator version compatibility. Required failures block play; the rest
// are warnings.
package doctor

import (
	"time"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Check names (stable identifiers surfaced in the API).
const (
	CheckKubeconfig     = "kubeconfig"
	CheckReachable      = "cluster-reachable"
	CheckCredentials    = "credentials-work"
	CheckToolPresent    = "tool-present"
	CheckClusterVersion = "version-compatible"
	CheckOperator       = "operator-healthy"
	CheckCompat         = "cli-operator-compatible"
)

// Check is one readiness check.
type Check struct {
	Name   string `json:"name"`
	Passed bool   `json:"passed"`
	// Required checks block play when failed; others are warnings.
	Required bool   `json:"required"`
	Detail   string `json:"detail,omitempty"`
}

// Report is the outcome of a doctor run.
type Report struct {
	CheckedAt time.Time `json:"checkedAt"`
	Checks    []Check   `json:"checks"`
}

// Ready is true when every required check passed.
func (r Report) Ready() bool {
	for _, c := range r.Checks {
		if c.Required && !c.Passed {
			return false
		}
	}
	return true
}

// Failed lists failed checks (required first is the caller's concern).
func (r Report) Failed() []Check {
	var out []Check
	for _, c := range r.Checks {
		if !c.Passed {
			out = append(out, c)
		}
	}
	return out
}

// Warnings lists failed non-required checks.
func (r Report) Warnings() []Check {
	var out []Check
	for _, c := range r.Failed() {
		if !c.Required {
			out = append(out, c)
		}
	}
	return out
}

// API maps the report onto the generated api.ReadinessReport.
func (r Report) API() api.ReadinessReport {
	checks := make([]api.ReadinessCheck, len(r.Checks))
	for i, c := range r.Checks {
		checks[i] = api.ReadinessCheck{Name: c.Name, Passed: c.Passed, Required: c.Required}
		if c.Detail != "" {
			d := c.Detail
			checks[i].Detail = &d
		}
	}
	return api.ReadinessReport{CheckedAt: r.CheckedAt, Checks: checks, Ready: r.Ready()}
}
