package content

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	pkgrole "github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
)

func projectRole(r pkgrole.Role) api.RoleDefinition {
	rd := api.RoleDefinition{
		Id: api.RoleId(r.ID), Title: r.Title, RbacTemplate: r.RBACTemplate,
		Description: ptr.OrNil(r.Description), Abilities: make([]api.RoleAbility, 0, len(r.Abilities)),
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
		ra := api.RoleAbility{Kind: api.RoleAbilityKind(a.Kind), Name: a.Name, Description: ptr.OrNil(a.Description)}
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
		Tagline: ptr.OrNil(c.Tagline),
	}
}

func projectCompany(c pkgcontent.Company) api.Company {
	out := api.Company{
		Slug: c.Slug, Name: c.Name, Industry: c.Industry, Domain: api.CompanyDomain(c.Domain),
		DifficultyOrder: c.DifficultyOrder, Fiction: c.Fiction, Tagline: ptr.OrNil(c.Tagline),
		Cast:           make([]api.CastMember, 0, len(c.Cast)),
		Applications:   make([]api.Application, 0, len(c.Applications)),
		ProblemCatalog: make([]api.Problem, 0, len(c.ProblemCatalog)),
	}
	for _, cm := range c.Cast {
		out.Cast = append(out.Cast, api.CastMember{
			Id: cm.ID, Name: cm.Name, Role: cm.Role,
			Personality: ptr.OrNil(cm.Personality), Appearance: ptr.OrNil(cm.Appearance),
		})
	}
	for _, a := range c.Applications {
		out.Applications = append(out.Applications, api.Application{
			Slug: a.Slug, Name: a.Name, Architecture: api.ApplicationArchitecture(a.Architecture),
			Description: ptr.OrNil(a.Description), RepoPath: ptr.OrNil(a.RepoPath),
		})
	}
	for _, p := range c.ProblemCatalog {
		out.ProblemCatalog = append(out.ProblemCatalog, api.Problem{
			Id: p.ID, Title: p.Title, ChaosLayer: api.ChaosLayer(p.ChaosLayer),
			Severity: api.ProblemSeverity(p.Severity), Summary: ptr.OrNil(p.Summary),
		})
	}
	return out
}

func projectChaosPack(p pkgchaos.Pack, sourceID string) api.ChaosPack {
	out := api.ChaosPack{
		Slug: p.Slug, Title: p.Title, SourceId: sourceID, Description: ptr.OrNil(p.Description),
		Layers: toChaosLayers(p.Layers), Incidents: make([]api.ChaosIncidentDef, 0, len(p.Incidents)),
	}
	for _, in := range p.Incidents {
		def := api.ChaosIncidentDef{
			Id: in.ID, Title: in.Title, Layer: api.ChaosLayer(in.Layer), Cost: in.Cost,
			Summary: ptr.OrNil(in.Summary),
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
		Chapters: len(c.ChapterList), RecurringCast: c.RecurringCast, Tagline: ptr.OrNil(c.Tagline),
		ChapterList: make([]api.CampaignChapter, 0, len(c.ChapterList)),
	}
	if c.Capstone {
		out.Capstone = &c.Capstone
	}
	for _, ch := range c.ChapterList {
		ac := api.CampaignChapter{
			Id: ch.ID, ModuleSlug: ch.ModuleSlug, Title: ch.Title, Summary: ptr.OrNil(ch.Summary),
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
