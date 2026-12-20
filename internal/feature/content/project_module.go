package content

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func moduleSummary(m module.Module, sourceID string, unlocked bool) api.ModuleSummary {
	s := api.ModuleSummary{
		Slug: m.Slug, Title: m.Title, CompanySlug: m.CompanySlug,
		LengthBand: api.LengthBand(m.LengthBand), Difficulty: api.DifficultyRating(m.Difficulty),
		Frames: toFrames(m.Frames), MinPlayers: m.MinPlayers, MaxPlayers: m.MaxPlayers,
		RecommendedRoles: toRoles(m.RecommendedRoles), ClusterPaths: toClusterPaths(m.ClusterPaths),
		SourceId: sourceID, Unlocked: unlocked,
		Tagline: ptr.OrNil(m.Tagline), CampaignSlug: ptr.OrNil(m.CampaignSlug),
		UnlockGate: ptr.OrNil(m.UnlockGate),
	}
	if len(m.AssumedKnowledge) > 0 {
		ak := m.AssumedKnowledge
		s.AssumedKnowledge = &ak
	}
	return s
}

func projectModule(m module.Module, sourceID string, unlocked bool) api.Module {
	mod := api.Module{
		Slug: m.Slug, Title: m.Title, Description: m.Description, CompanySlug: m.CompanySlug,
		LengthBand: api.LengthBand(m.LengthBand), Difficulty: api.DifficultyRating(m.Difficulty),
		Hardening: api.HardeningLevel(m.Hardening), Frames: toFrames(m.Frames),
		MinPlayers: m.MinPlayers, MaxPlayers: m.MaxPlayers,
		RecommendedRoles: toRoles(m.RecommendedRoles), ClusterPaths: toClusterPaths(m.ClusterPaths),
		Concepts: m.Concepts, SourceId: sourceID, Unlocked: unlocked,
		Tagline: ptr.OrNil(m.Tagline), CampaignSlug: ptr.OrNil(m.CampaignSlug), UnlockGate: ptr.OrNil(m.UnlockGate),
		ScoringWeights: projectWeights(m.ScoringWeights),
		DifficultyKnobs: api.DifficultyKnobs{
			ConceptTier:            ptr.To(m.DifficultyKnobs.ConceptTier),
			ChaosIntensity:         ptr.To(m.DifficultyKnobs.ChaosIntensity),
			TimePressure:           ptr.To(m.DifficultyKnobs.TimePressure),
			InformationScarcity:    ptr.To(m.DifficultyKnobs.InformationScarcity),
			CoordinationComplexity: ptr.To(m.DifficultyKnobs.CoordinationComplexity),
		},
		EntryRequirements: api.ModuleEntryRequirements{
			Tools: m.EntryRequirements.Tools, Knowledge: m.EntryRequirements.Knowledge,
			ClusterPaths: toClusterPaths(m.EntryRequirements.ClusterPaths),
		},
		Beats:      make([]api.BeatOutline, 0, len(m.Beats)),
		Objectives: make([]api.ObjectiveDecl, 0, len(m.Objectives)),
	}
	if len(m.AssumedKnowledge) > 0 {
		ak := m.AssumedKnowledge
		mod.AssumedKnowledge = &ak
	}
	for _, b := range m.Beats {
		mod.Beats = append(mod.Beats, api.BeatOutline{
			Id: b.ID, Title: b.Title, Kind: api.BeatOutlineKind(b.Kind), Summary: ptr.OrNil(b.Summary),
		})
	}
	for _, o := range m.Objectives {
		od := api.ObjectiveDecl{
			Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
			Verification: api.VerificationMode(o.Verification), Weight: float32(o.Weight),
			Description: ptr.OrNil(o.Description),
		}
		if len(o.Concepts) > 0 {
			c := o.Concepts
			od.Concepts = &c
		}
		mod.Objectives = append(mod.Objectives, od)
	}
	return mod
}

func projectWeights(w module.ScoringWeights) api.ScoringWeights {
	return api.ScoringWeights{
		Speed: float32(w.Speed), Correctness: float32(w.Correctness), Cost: float32(w.Cost),
		Style: float32(w.Style), Learning: float32(w.Learning), Teamwork: float32(w.Teamwork),
	}
}

func toFrames(in []string) []api.Frame {
	out := make([]api.Frame, 0, len(in))
	for _, f := range in {
		out = append(out, api.Frame(f))
	}
	return out
}

func framesPtr(in []string) *[]api.Frame {
	if len(in) == 0 {
		return nil
	}
	f := toFrames(in)
	return &f
}

func toRoles(in []string) []api.RoleId {
	out := make([]api.RoleId, 0, len(in))
	for _, r := range in {
		out = append(out, api.RoleId(r))
	}
	return out
}

func toClusterPaths(in []string) []api.ClusterPath {
	out := make([]api.ClusterPath, 0, len(in))
	for _, c := range in {
		out = append(out, api.ClusterPath(c))
	}
	return out
}

func toChaosLayers(in []string) []api.ChaosLayer {
	out := make([]api.ChaosLayer, 0, len(in))
	for _, l := range in {
		out = append(out, api.ChaosLayer(l))
	}
	return out
}
