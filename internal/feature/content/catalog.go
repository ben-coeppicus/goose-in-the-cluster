package content

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	pkgrole "github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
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
			Domain: api.ConceptDomain(b.Domain), Description: ptr.OrNil(b.Description),
		})
	}
	return out, nil
}

// --- projections ---
