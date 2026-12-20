package content

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	pkgrole "github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
	pkgscoring "github.com/ben-coeppicus/goose-in-the-cluster/pkg/scoring"
	pkgskin "github.com/ben-coeppicus/goose-in-the-cluster/pkg/skin"
)

// Modules lists the catalog with per-player unlock state (FR-74).
func (s *Service) Modules(ctx context.Context, unlockedFn func(m module.Module) bool) ([]api.ModuleSummary, error) {
	rows, err := s.st.Q.ListModules(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ModuleSummary, 0, len(rows))
	for _, r := range rows {
		var m module.Module
		if err := jsonx.Unmarshal(r.Doc, &m); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, moduleSummary(m, r.SourceID, unlockedFn(m)))
	}
	return out, nil
}

// GetModule returns the full module projection.
func (s *Service) GetModule(ctx context.Context, slug string, unlocked bool) (api.Module, error) {
	m, err := s.InternalModule(ctx, slug)
	if err != nil {
		return api.Module{}, err
	}
	row, _ := s.st.Q.GetModule(ctx, slug)
	return projectModule(m, row.SourceID, unlocked), nil
}

// Companies lists company summaries.
func (s *Service) Companies(ctx context.Context) ([]api.CompanySummary, error) {
	rows, err := s.st.Q.ListCompanies(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.CompanySummary, 0, len(rows))
	for _, r := range rows {
		var c pkgcontent.Company
		if err := jsonx.Unmarshal(r.Doc, &c); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, companySummary(c))
	}
	return out, nil
}

// GetCompany returns the full company projection.
func (s *Service) GetCompany(ctx context.Context, slug string) (api.Company, error) {
	row, err := s.st.Q.GetCompany(ctx, slug)
	if err != nil {
		return api.Company{}, apperr.NotFound("company-not-found", "no such company: "+slug)
	}
	var c pkgcontent.Company
	if err := jsonx.Unmarshal(row.Doc, &c); err != nil {
		return api.Company{}, apperr.Wrap(err)
	}
	return projectCompany(c), nil
}

// InternalCompany returns the authored company for the engines.
func (s *Service) InternalCompany(ctx context.Context, slug string) (pkgcontent.Company, error) {
	row, err := s.st.Q.GetCompany(ctx, slug)
	if err != nil {
		return pkgcontent.Company{}, apperr.NotFound("company-not-found", "no such company: "+slug)
	}
	var c pkgcontent.Company
	if err := jsonx.Unmarshal(row.Doc, &c); err != nil {
		return pkgcontent.Company{}, apperr.Wrap(err)
	}
	return c, nil
}

// Roles lists the role roster.
func (s *Service) Roles(ctx context.Context) ([]api.RoleDefinition, error) {
	rows, err := s.st.Q.ListRoles(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.RoleDefinition, 0, len(rows))
	for _, r := range rows {
		var role pkgrole.Role
		if err := jsonx.Unmarshal(r.Doc, &role); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, projectRole(role))
	}
	return out, nil
}

// Badges lists the mastery badge map.
func (s *Service) Badges(ctx context.Context) ([]api.Badge, error) {
	rows, err := s.st.Q.ListBadges(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Badge, 0, len(rows))
	for _, r := range rows {
		var b pkgcontent.Badge
		if err := jsonx.Unmarshal(r.Doc, &b); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, api.Badge{
			Id: b.ID, Title: b.Title, Concept: b.Concept,
			Domain: api.ConceptDomain(b.Domain), Description: strPtr(b.Description),
		})
	}
	return out, nil
}

// ChaosPacks lists incident packs.
func (s *Service) ChaosPacks(ctx context.Context) ([]api.ChaosPack, error) {
	rows, err := s.st.Q.ListChaosPacks(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ChaosPack, 0, len(rows))
	for _, r := range rows {
		var p pkgchaos.Pack
		if err := jsonx.Unmarshal(r.Doc, &p); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, projectChaosPack(p, r.SourceID))
	}
	return out, nil
}

// GetChaosPack returns one pack.
func (s *Service) GetChaosPack(ctx context.Context, slug string) (api.ChaosPack, error) {
	p, err := s.InternalChaosPack(ctx, slug)
	if err != nil {
		return api.ChaosPack{}, err
	}
	row, _ := s.st.Q.GetChaosPack(ctx, slug)
	return projectChaosPack(p, row.SourceID), nil
}

// InternalChaosPack returns the authored pack for the chaos engine.
func (s *Service) InternalChaosPack(ctx context.Context, slug string) (pkgchaos.Pack, error) {
	row, err := s.st.Q.GetChaosPack(ctx, slug)
	if err != nil {
		return pkgchaos.Pack{}, apperr.NotFound("chaos-pack-not-found", "no such chaos pack: "+slug)
	}
	var p pkgchaos.Pack
	if err := jsonx.Unmarshal(row.Doc, &p); err != nil {
		return pkgchaos.Pack{}, apperr.Wrap(err)
	}
	return p, nil
}

// ScoringVariants lists scoring variants.
func (s *Service) ScoringVariants(ctx context.Context) ([]api.ScoringVariant, error) {
	rows, err := s.st.Q.ListScoringVariants(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.ScoringVariant, 0, len(rows))
	for _, r := range rows {
		var v pkgscoring.Variant
		if err := jsonx.Unmarshal(r.Doc, &v); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, api.ScoringVariant{
			Slug: v.Slug, Title: v.Title, SourceId: r.SourceID,
			Description: strPtr(v.Description), Weights: projectWeights(v.Weights),
			Frames: framesPtr(v.Frames),
		})
	}
	return out, nil
}

// Skins lists narrative skins.
func (s *Service) Skins(ctx context.Context) ([]api.Skin, error) {
	rows, err := s.st.Q.ListSkins(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Skin, 0, len(rows))
	for _, r := range rows {
		var sk pkgskin.Skin
		if err := jsonx.Unmarshal(r.Doc, &sk); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, api.Skin{
			Slug: sk.Slug, Title: sk.Title, SourceId: r.SourceID,
			Description: strPtr(sk.Description), ModuleSlugs: sk.ModuleSlugs,
			CompanySlug: strPtr(sk.CompanySlug),
		})
	}
	return out, nil
}

// Campaigns lists campaign summaries.
func (s *Service) Campaigns(ctx context.Context) ([]api.CampaignSummary, error) {
	rows, err := s.st.Q.ListCampaigns(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.CampaignSummary, 0, len(rows))
	for _, r := range rows {
		var c pkgcontent.Campaign
		if err := jsonx.Unmarshal(r.Doc, &c); err != nil {
			return nil, apperr.Wrap(err)
		}
		out = append(out, api.CampaignSummary{
			Slug: c.Slug, Title: c.Title, Chapters: len(c.ChapterList),
			SourceId: r.SourceID, Tagline: strPtr(c.Tagline),
		})
	}
	return out, nil
}

// GetCampaign returns the full campaign declaration.
func (s *Service) GetCampaign(ctx context.Context, slug string) (api.Campaign, error) {
	c, err := s.InternalCampaign(ctx, slug)
	if err != nil {
		return api.Campaign{}, err
	}
	row, _ := s.st.Q.GetCampaign(ctx, slug)
	return projectCampaign(c, row.SourceID), nil
}

// InternalCampaign returns the authored campaign for the engines.
func (s *Service) InternalCampaign(ctx context.Context, slug string) (pkgcontent.Campaign, error) {
	row, err := s.st.Q.GetCampaign(ctx, slug)
	if err != nil {
		return pkgcontent.Campaign{}, apperr.NotFound("campaign-not-found", "no such campaign: "+slug)
	}
	var c pkgcontent.Campaign
	if err := jsonx.Unmarshal(row.Doc, &c); err != nil {
		return pkgcontent.Campaign{}, apperr.Wrap(err)
	}
	return c, nil
}

// --- projections ---

func moduleSummary(m module.Module, sourceID string, unlocked bool) api.ModuleSummary {
	s := api.ModuleSummary{
		Slug: m.Slug, Title: m.Title, CompanySlug: m.CompanySlug,
		LengthBand: api.LengthBand(m.LengthBand), Difficulty: api.DifficultyRating(m.Difficulty),
		Frames: toFrames(m.Frames), MinPlayers: m.MinPlayers, MaxPlayers: m.MaxPlayers,
		RecommendedRoles: toRoles(m.RecommendedRoles), ClusterPaths: toClusterPaths(m.ClusterPaths),
		SourceId: sourceID, Unlocked: unlocked,
		Tagline: strPtr(m.Tagline), CampaignSlug: strPtr(m.CampaignSlug),
		UnlockGate: strPtr(m.UnlockGate),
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
		Tagline: strPtr(m.Tagline), CampaignSlug: strPtr(m.CampaignSlug), UnlockGate: strPtr(m.UnlockGate),
		ScoringWeights: projectWeights(m.ScoringWeights),
		DifficultyKnobs: api.DifficultyKnobs{
			ConceptTier:            intPtr(m.DifficultyKnobs.ConceptTier),
			ChaosIntensity:         intPtr(m.DifficultyKnobs.ChaosIntensity),
			TimePressure:           intPtr(m.DifficultyKnobs.TimePressure),
			InformationScarcity:    intPtr(m.DifficultyKnobs.InformationScarcity),
			CoordinationComplexity: intPtr(m.DifficultyKnobs.CoordinationComplexity),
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
			Id: b.ID, Title: b.Title, Kind: api.BeatOutlineKind(b.Kind), Summary: strPtr(b.Summary),
		})
	}
	for _, o := range m.Objectives {
		od := api.ObjectiveDecl{
			Id: o.ID, Title: o.Title, Verb: api.ObjectiveVerb(o.Verb),
			Verification: api.VerificationMode(o.Verification), Weight: float32(o.Weight),
			Description: strPtr(o.Description),
		}
		if len(o.Concepts) > 0 {
			c := o.Concepts
			od.Concepts = &c
		}
		mod.Objectives = append(mod.Objectives, od)
	}
	return mod
}

func projectRole(r pkgrole.Role) api.RoleDefinition {
	rd := api.RoleDefinition{
		Id: api.RoleId(r.ID), Title: r.Title, RbacTemplate: r.RBACTemplate,
		Description: strPtr(r.Description), Abilities: make([]api.RoleAbility, 0, len(r.Abilities)),
	}
	if r.Character != "" {
		rd.Appearance = &struct {
			Character string `json:"character"`
		}{Character: r.Character}
	}
	if len(r.Information) > 0 {
		info := r.Information
		rd.Information = &info
	}
	for _, a := range r.Abilities {
		ra := api.RoleAbility{Kind: api.RoleAbilityKind(a.Kind), Name: a.Name, Description: strPtr(a.Description)}
		if a.Uses > 0 {
			u := a.Uses
			ra.Uses = &u
		}
		rd.Abilities = append(rd.Abilities, ra)
	}
	return rd
}

func companySummary(c pkgcontent.Company) api.CompanySummary {
	return api.CompanySummary{
		Slug: c.Slug, Name: c.Name, Industry: c.Industry,
		Domain: api.CompanySummaryDomain(c.Domain), DifficultyOrder: c.DifficultyOrder,
		Tagline: strPtr(c.Tagline),
	}
}

func projectCompany(c pkgcontent.Company) api.Company {
	out := api.Company{
		Slug: c.Slug, Name: c.Name, Industry: c.Industry, Domain: api.CompanyDomain(c.Domain),
		DifficultyOrder: c.DifficultyOrder, Fiction: c.Fiction, Tagline: strPtr(c.Tagline),
		Cast:           make([]api.CastMember, 0, len(c.Cast)),
		Applications:   make([]api.Application, 0, len(c.Applications)),
		ProblemCatalog: make([]api.Problem, 0, len(c.ProblemCatalog)),
	}
	for _, cm := range c.Cast {
		out.Cast = append(out.Cast, api.CastMember{
			Id: cm.ID, Name: cm.Name, Role: cm.Role,
			Personality: strPtr(cm.Personality), Appearance: strPtr(cm.Appearance),
		})
	}
	for _, a := range c.Applications {
		out.Applications = append(out.Applications, api.Application{
			Slug: a.Slug, Name: a.Name, Architecture: api.ApplicationArchitecture(a.Architecture),
			Description: strPtr(a.Description), RepoPath: strPtr(a.RepoPath),
		})
	}
	for _, p := range c.ProblemCatalog {
		out.ProblemCatalog = append(out.ProblemCatalog, api.Problem{
			Id: p.ID, Title: p.Title, ChaosLayer: api.ChaosLayer(p.ChaosLayer),
			Severity: api.ProblemSeverity(p.Severity), Summary: strPtr(p.Summary),
		})
	}
	return out
}

func projectChaosPack(p pkgchaos.Pack, sourceID string) api.ChaosPack {
	out := api.ChaosPack{
		Slug: p.Slug, Title: p.Title, SourceId: sourceID, Description: strPtr(p.Description),
		Layers: toChaosLayers(p.Layers), Incidents: make([]api.ChaosIncidentDef, 0, len(p.Incidents)),
	}
	for _, in := range p.Incidents {
		def := api.ChaosIncidentDef{
			Id: in.ID, Title: in.Title, Layer: api.ChaosLayer(in.Layer), Cost: in.Cost,
			Summary: strPtr(in.Summary),
		}
		if in.MinTier > 0 {
			mt := in.MinTier
			def.MinTier = &mt
		}
		if in.Severity != "" {
			sev := api.ChaosIncidentDefSeverity(in.Severity)
			def.Severity = &sev
		}
		out.Incidents = append(out.Incidents, def)
	}
	return out
}

func projectCampaign(c pkgcontent.Campaign, sourceID string) api.Campaign {
	out := api.Campaign{
		Slug: c.Slug, Title: c.Title, Description: c.Description, SourceId: sourceID,
		Chapters: len(c.ChapterList), RecurringCast: c.RecurringCast, Tagline: strPtr(c.Tagline),
		ChapterList: make([]api.CampaignChapter, 0, len(c.ChapterList)),
	}
	if c.Capstone {
		out.Capstone = &c.Capstone
	}
	for _, ch := range c.ChapterList {
		ac := api.CampaignChapter{
			Id: ch.ID, ModuleSlug: ch.ModuleSlug, Title: ch.Title, Summary: strPtr(ch.Summary),
		}
		if ch.DayIndex > 0 {
			d := ch.DayIndex
			ac.DayIndex = &d
		}
		if ch.Frame != "" {
			f := api.Frame(ch.Frame)
			ac.Frame = &f
		}
		out.ChapterList = append(out.ChapterList, ac)
	}
	return out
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

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func intPtr(i int) *int { return &i }
