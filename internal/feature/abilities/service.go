// Package abilities makes role abilities do real things (FR-68). The four
// kinds each have an effect on the live game: request reports read the cluster
// and the run read-only, narrative favors pull records and move the story,
// one-time interventions act on the engines (freeze chaos, contain an
// incident, call the vote) and tool shortcuts hand back guided helpers filled
// with the table's actual workloads. A use is spent only when the effect
// lands, usage is public evidence, and the result stays with the requester.
package abilities

import (
	"context"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Chaos is the slice of the chaos engine interventions act on.
type Chaos interface {
	Freeze(ctx context.Context, runID string, d time.Duration) error
	ContainAlert(ctx context.Context, alertID string) error
}

// VitalsSource reads current cluster vitals.
type VitalsSource interface {
	Vitals(ctx context.Context) (api.Vitals, error)
}

// Service activates abilities.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service

	chaos   Chaos
	client  client.Client
	vitals  VitalsSource
	endgame func(ctx context.Context, runID string) (saboteur string, err error)
	honk    func(ctx context.Context, flockID string, req api.HonkRequest) (api.Honk, error)
}

// Option wires an engine into the service.
type Option func(*Service)

// WithChaos enables chaos interventions.
func WithChaos(c Chaos) Option { return func(s *Service) { s.chaos = c } }

// WithClient enables cluster forensics reports and shortcuts.
func WithClient(c client.Client) Option { return func(s *Service) { s.client = c } }

// WithVitals enables the vitals snapshot report.
func WithVitals(v VitalsSource) Option { return func(s *Service) { s.vitals = v } }

// WithEndgame enables the lead's call-the-vote / force-a-reveal intervention.
func WithEndgame(f func(ctx context.Context, runID string) (string, error)) Option {
	return func(s *Service) { s.endgame = f }
}

// WithHonk enables the lead's call-the-honk favor.
func WithHonk(f func(ctx context.Context, flockID string, req api.HonkRequest) (api.Honk, error)) Option {
	return func(s *Service) { s.honk = f }
}

// New builds the abilities service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service, opts ...Option) *Service {
	s := &Service{st: st, bus: bus, content: contentSvc}
	for _, o := range opts {
		o(s)
	}
	return s
}

// effect applies one ability and fills its typed result. An error means the
// ability did nothing, so no use is spent.
type effect func(ctx context.Context, s *Service, ac *actor, res *api.AbilityResult) error

// Activate spends a use and returns the typed result (FR-68).
func (s *Service) Activate(ctx context.Context, playerID, abilityID string) (api.AbilityResult, error) {
	grant, err := s.st.Q.GetAbilityGrant(ctx, storegen.GetAbilityGrantParams{PlayerID: playerID, AbilityID: abilityID})
	if err != nil {
		return api.AbilityResult{}, apperr.NotFound("ability-not-found", "no such ability grant")
	}
	if grant.UsesLeft != nil && *grant.UsesLeft <= 0 {
		return api.AbilityResult{}, apperr.Conflict(apperr.CodeAbilityExhausted, "this ability has no uses left")
	}
	ac, err := s.actorFor(ctx, playerID, grant)
	if err != nil {
		return api.AbilityResult{}, err
	}
	res := api.AbilityResult{AbilityId: abilityID, Kind: api.AbilityResultKind(grant.Kind), At: time.Now().UTC()}
	if err := lookup(grant).apply(ctx, s, ac, &res); err != nil {
		return api.AbilityResult{}, err
	}
	if err := s.st.Q.ConsumeAbilityUse(ctx, storegen.ConsumeAbilityUseParams{PlayerID: playerID, AbilityID: abilityID}); err != nil {
		return api.AbilityResult{}, apperr.Wrap(err)
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "ability.activated", RunID: ac.runID(), Actor: playerID, Visibility: "public",
		Payload: api.AbilityActivatedPayload{
			AbilityId: abilityID, Kind: api.AbilityActivatedPayloadKind(grant.Kind),
			PlayerId: playerID, Type: api.AbilityActivatedPayloadTypeAbilityActivated,
		},
	})
	return res, nil
}
