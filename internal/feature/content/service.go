// Package content loads and serves the content catalog: the embedded official
// launch set plus host-managed repository sources (FR-45/46). Declarations are
// cached in the store as JSON documents keyed by slug+source; the engines read
// the internal format, the API serves the projection.
package content

import (
	"context"
	"io/fs"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
	pkgrole "github.com/ben-coeppicus/goose-in-the-cluster/pkg/role"
)

// OfficialSourceID is the fixed source id of the embedded launch content.
const OfficialSourceID = "00000000000000000000000000"

// Service serves the content catalog.
type Service struct {
	st       *store.Store
	official fs.FS
}

// New builds the content service.
func New(st *store.Store) *Service { return &Service{st: st} }

// SetOfficialFS registers the embedded official content filesystem so the
// official source can be re-synced.
func (s *Service) SetOfficialFS(fsys fs.FS) { s.official = fsys }

// LoadBundle validates and caches a bundle under a source id.
func (s *Service) LoadBundle(ctx context.Context, sourceID string, b *pkgcontent.Bundle) error {
	rep := pkgcontent.Validate(b)
	if !rep.Valid {
		return apperr.BadRequest(apperr.CodeValidation, "content validation failed")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return s.st.Tx(ctx, func(q *storegen.Queries) error {
		for _, m := range b.Modules {
			if err := q.UpsertModule(ctx, storegen.UpsertModuleParams{
				Slug: m.Slug, SourceID: sourceID, Title: m.Title, CompanySlug: m.CompanySlug,
				LengthBand: m.LengthBand, Doc: jsonx.ToString(m), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, c := range b.Companies {
			if err := q.UpsertCompany(ctx, storegen.UpsertCompanyParams{
				Slug: c.Slug, SourceID: sourceID, Name: c.Name, Doc: jsonx.ToString(c), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, r := range b.Roles {
			if err := q.UpsertRole(ctx, storegen.UpsertRoleParams{
				Slug: r.ID, SourceID: sourceID, Doc: jsonx.ToString(r), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, bd := range b.Badges {
			if err := q.UpsertBadge(ctx, storegen.UpsertBadgeParams{
				Slug: bd.ID, SourceID: sourceID, Doc: jsonx.ToString(bd), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, cp := range b.ChaosPacks {
			if err := q.UpsertChaosPack(ctx, storegen.UpsertChaosPackParams{
				Slug: cp.Slug, SourceID: sourceID, Doc: jsonx.ToString(cp), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, sv := range b.ScoringVariants {
			if err := q.UpsertScoringVariant(ctx, storegen.UpsertScoringVariantParams{
				Slug: sv.Slug, SourceID: sourceID, Doc: jsonx.ToString(sv), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, sk := range b.Skins {
			if err := q.UpsertSkin(ctx, storegen.UpsertSkinParams{
				Slug: sk.Slug, SourceID: sourceID, Doc: jsonx.ToString(sk), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		for _, camp := range b.Campaigns {
			if err := q.UpsertCampaign(ctx, storegen.UpsertCampaignParams{
				Slug: camp.Slug, SourceID: sourceID, Title: camp.Title, Doc: jsonx.ToString(camp), UpdatedAt: now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// LoadOfficial loads the embedded launch content from fsys.
func (s *Service) LoadOfficial(ctx context.Context, fsys fs.FS) error {
	if _, err := s.st.Q.GetContentSource(ctx, OfficialSourceID); err != nil {
		if _, cerr := s.st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
			ID: OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
		}); cerr != nil {
			return apperr.Wrap(cerr)
		}
	}
	b, err := pkgcontent.LoadFS(fsys, ".")
	if err != nil {
		return apperr.BadRequest(apperr.CodeValidation, "load official content: "+err.Error())
	}
	if err := s.LoadBundle(ctx, OfficialSourceID, b); err != nil {
		return err
	}
	return apperr.Wrap(s.st.Q.UpdateContentSourceState(ctx, storegen.UpdateContentSourceStateParams{
		State: "synced", LastSyncAt: ptrTime(time.Now()), ModuleCount: int64(len(b.Modules)),
		Error: nil, ID: OfficialSourceID,
	}))
}

// InternalModule returns the authored module format for the engines.
func (s *Service) InternalModule(ctx context.Context, slug string) (module.Module, error) {
	row, err := s.st.Q.GetModule(ctx, slug)
	if err != nil {
		return module.Module{}, apperr.NotFound("module-not-found", "no such module: "+slug)
	}
	var m module.Module
	if err := jsonx.Unmarshal(row.Doc, &m); err != nil {
		return module.Module{}, apperr.Wrap(err)
	}
	return m, nil
}

// InternalRole returns the authored role format.
func (s *Service) InternalRole(ctx context.Context, id string) (pkgrole.Role, error) {
	row, err := s.st.Q.GetRole(ctx, id)
	if err != nil {
		return pkgrole.Role{}, apperr.NotFound("role-not-found", "no such role: "+id)
	}
	var r pkgrole.Role
	if err := jsonx.Unmarshal(row.Doc, &r); err != nil {
		return pkgrole.Role{}, apperr.Wrap(err)
	}
	return r, nil
}

func ptrTime(t time.Time) *string {
	s := t.UTC().Format(time.RFC3339)
	return &s
}
