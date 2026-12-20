package metrics

import (
	"context"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Catalog returns the public transparency catalog of every typed point that may
// be sent (FR-52). Consent stays binary; the catalog is what makes it informed.
func (s *Service) Catalog(ctx context.Context) (api.MetricsCatalog, error) {
	return api.MetricsCatalog{Points: catalogPoints}, nil
}

// catalogPoint mirrors the generated MetricsCatalog.Points element exactly.
type catalogPoint = struct {
	Category    api.MetricCategory `json:"category"`
	Description string             `json:"description"`
	Name        api.MetricName     `json:"name"`
}

// catalogPoints is the static transparency catalog: 16 gameplay, 7 learning and
// 4 setup points, matching api/components/schemas/metrics.yaml.
var catalogPoints = []catalogPoint{
	// Gameplay (16).
	{Category: api.MetricCategoryGameplay, Name: "session.created", Description: "A session was created (cluster path and hardening only)."},
	{Category: api.MetricCategoryGameplay, Name: "session.ended", Description: "A session ended (duration, player count, runs played)."},
	{Category: api.MetricCategoryGameplay, Name: "run.started", Description: "A run started (module, frame, flock size, modifiers)."},
	{Category: api.MetricCategoryGameplay, Name: "run.phase_changed", Description: "A run advanced to a new phase."},
	{Category: api.MetricCategoryGameplay, Name: "run.ended", Description: "A run ended (module, duration, outcome)."},
	{Category: api.MetricCategoryGameplay, Name: "module.completed", Description: "A module completed with its six dimension scores."},
	{Category: api.MetricCategoryGameplay, Name: "chaos.incident_fired", Description: "A chaos incident fired (layer, tier, severity)."},
	{Category: api.MetricCategoryGameplay, Name: "chaos.incident_contained", Description: "A chaos incident was contained (time to contain)."},
	{Category: api.MetricCategoryGameplay, Name: "goose.defeated", Description: "The goose was defeated (module, elapsed time)."},
	{Category: api.MetricCategoryGameplay, Name: "declaration.made", Description: "A declaration was made (kind only, never the text)."},
	{Category: api.MetricCategoryGameplay, Name: "hint.requested", Description: "A hint was requested (level, objective verb)."},
	{Category: api.MetricCategoryGameplay, Name: "honk.called", Description: "A honk was called."},
	{Category: api.MetricCategoryGameplay, Name: "honk.answered", Description: "A honk was answered (time to answer, cross-flock)."},
	{Category: api.MetricCategoryGameplay, Name: "ability.activated", Description: "A role ability was activated (kind)."},
	{Category: api.MetricCategoryGameplay, Name: "interference.flagged", Description: "Interference was flagged (kind, penalized)."},
	{Category: api.MetricCategoryGameplay, Name: "reset.performed", Description: "A reset was performed (run or cluster scope)."},
	// Learning (7).
	{Category: api.MetricCategoryLearning, Name: "badge.awarded", Description: "A badge was awarded (badge id, domain)."},
	{Category: api.MetricCategoryLearning, Name: "quiz.completed", Description: "A quiz was completed (phase, score)."},
	{Category: api.MetricCategoryLearning, Name: "comprehension.check_passed", Description: "A comprehension check passed (counts only)."},
	{Category: api.MetricCategoryLearning, Name: "mentorship.formed", Description: "A mentorship formed (cross-flock flag)."},
	{Category: api.MetricCategoryLearning, Name: "mentorship.handoff", Description: "A mentorship handoff occurred (cross-flock, objective verb)."},
	{Category: api.MetricCategoryLearning, Name: "concept.demonstrated", Description: "A concept was demonstrated (concept id, verification mode)."},
	{Category: api.MetricCategoryLearning, Name: "unlock.achieved", Description: "An unlock was achieved (gate)."},
	// Setup & environment (4).
	{Category: api.MetricCategorySetup, Name: "operator.setup", Description: "The operator was set up (cluster path, hardening, metrics choice)."},
	{Category: api.MetricCategorySetup, Name: "cli.session_join", Description: "A CLI joined the session (os, arch, version, tools present)."},
	{Category: api.MetricCategorySetup, Name: "readiness.completed", Description: "Readiness checks completed (check names only)."},
	{Category: api.MetricCategorySetup, Name: "provisioning.completed", Description: "Cluster provisioning completed (provider, outcome, duration)."},
}
