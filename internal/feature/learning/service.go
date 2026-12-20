// Package learning owns role abilities (FR-68), mentorships (FR-73), quizzes and
// instructor feedback (FR-51), and the saboteur's secret-objective progress and
// sabotage report (FR-27). Monitoring stays the scoring authority (FR-31): a
// claim or a quiz answer is evidence, never a hard pass/fail (FR-34).
package learning

import (
	"context"
	"fmt"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/gathering"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service owns abilities, mentorships, quizzes, feedback and sabotage.
type Service struct {
	st      *store.Store
	bus     *events.Bus
	content *content.Service
	aid     AidRecorder
}

// AidRecorder scores cross-flock mutual aid at gatherings. The gathering
// service satisfies it; it is injected (see WithAid) to avoid an import cycle.
type AidRecorder interface {
	RecordAid(ctx context.Context, kind gathering.AidKind, actorID, targetFlockID string) (float64, error)
}

// WithAid wires the gathering aid recorder so cross-flock mentoring earns
// double teamwork points (modes.md rule 5).
func (s *Service) WithAid(a AidRecorder) *Service {
	s.aid = a
	return s
}

// New builds the learning service.
func New(st *store.Store, bus *events.Bus, contentSvc *content.Service) *Service {
	return &Service{st: st, bus: bus, content: contentSvc}
}

// ListAbilities returns the role-granted abilities and uses left (FR-68).
func (s *Service) ListAbilities(ctx context.Context, playerID string) ([]api.AbilityGrant, error) {
	rows, err := s.st.Q.ListAbilityGrants(ctx, playerID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.AbilityGrant, 0, len(rows))
	for _, r := range rows {
		g := api.AbilityGrant{
			AbilityId: r.AbilityID, Kind: api.AbilityGrantKind(r.Kind), Name: r.Name,
			Description: ptr.OrNil(r.Description),
		}
		if r.UsesLeft != nil {
			u := int(*r.UsesLeft)
			g.UsesLeft = &u
		}
		out = append(out, g)
	}
	return out, nil
}

// ActivateAbility consumes a use and returns the typed result for the ability's
// kind (FR-68). Usage is public evidence; the result itself stays private.
func (s *Service) ActivateAbility(ctx context.Context, playerID, abilityID string) (api.AbilityResult, error) {
	grant, err := s.st.Q.GetAbilityGrant(ctx, storegen.GetAbilityGrantParams{PlayerID: playerID, AbilityID: abilityID})
	if err != nil {
		return api.AbilityResult{}, apperr.NotFound("ability-not-found", "no such ability grant")
	}
	if grant.UsesLeft != nil && *grant.UsesLeft <= 0 {
		return api.AbilityResult{}, apperr.Conflict(apperr.CodeAbilityExhausted, "this ability has no uses left")
	}
	if err := s.st.Q.ConsumeAbilityUse(ctx, storegen.ConsumeAbilityUseParams{PlayerID: playerID, AbilityID: abilityID}); err != nil {
		return api.AbilityResult{}, apperr.Wrap(err)
	}
	now := time.Now().UTC()
	res := api.AbilityResult{AbilityId: abilityID, Kind: api.AbilityResultKind(grant.Kind), At: now}
	switch grant.Kind {
	case string(api.AbilityResultKindReport):
		title, body := grant.Name, grant.Description
		if body == "" {
			body = "Read-only forensics for " + grant.Name + "."
		}
		res.Report = &struct {
			Body  *string         `json:"body,omitempty"`
			Data  *map[string]any `json:"data,omitempty"`
			Title *string         `json:"title,omitempty"`
		}{Title: &title, Body: &body}
	case string(api.AbilityResultKindFavor):
		line := api.NarratorLine{
			Id: ids.New(), Speaker: api.NarratorLineSpeakerHonkbert, Tone: api.NarratorToneWarm,
			At: now, Text: fmt.Sprintf("Honkbert leans in and pulls a record: %s. Consider it done.", grant.Name),
		}
		res.Line = &line
	case string(api.AbilityResultKindIntervention):
		effect := "chaos-frozen"
		res.Effect = &effect
	case string(api.AbilityResultKindShortcut):
		title := grant.Name
		steps := []string{grant.Description}
		res.Helper = &struct {
			Commands *[]string `json:"commands,omitempty"`
			Steps    *[]string `json:"steps,omitempty"`
			Title    *string   `json:"title,omitempty"`
		}{Title: &title, Steps: &steps}
	}
	_, _ = s.bus.Publish(ctx, events.Input{
		Type: "ability.activated", Actor: playerID, Visibility: "public",
		Payload: api.AbilityActivatedPayload{
			AbilityId: abilityID, Kind: api.AbilityActivatedPayloadKind(grant.Kind),
			PlayerId: playerID, Type: api.AbilityActivatedPayloadTypeAbilityActivated,
		},
	})
	return res, nil
}
