// Package extensions serves the public extension catalogs — chaos packs,
// scoring variants and narrative skins (FR-45) — plus author-facing repository
// validation (FR-99). It is a thin layer over the content service, which owns
// the cached declarations.
package extensions

import (
	"context"
	"slices"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service serves the extension catalogs.
type Service struct {
	content *content.Service
}

// New builds the extensions service.
func New(contentSvc *content.Service) *Service { return &Service{content: contentSvc} }

// ListChaosPacks lists incident packs across sources, optionally restricted to
// one chaos layer.
func (s *Service) ListChaosPacks(ctx context.Context, params api.ListChaosPacksParams) ([]api.ChaosPack, error) {
	packs, err := s.content.ChaosPacks(ctx)
	if err != nil {
		return nil, err
	}
	if params.Layer == nil {
		return packs, nil
	}
	out := make([]api.ChaosPack, 0, len(packs))
	for _, p := range packs {
		if slices.Contains(p.Layers, *params.Layer) {
			out = append(out, p)
		}
	}
	return out, nil
}

// GetChaosPack returns one pack with its incident definitions.
func (s *Service) GetChaosPack(ctx context.Context, slug api.ChaosPackSlug) (api.ChaosPack, error) {
	return s.content.GetChaosPack(ctx, slug)
}

// ListScoringVariants lists alternative scoring rules.
func (s *Service) ListScoringVariants(ctx context.Context) ([]api.ScoringVariant, error) {
	return s.content.ScoringVariants(ctx)
}

// ListSkins lists narrative skins, optionally restricted to one module.
func (s *Service) ListSkins(ctx context.Context, params api.ListSkinsParams) ([]api.Skin, error) {
	skins, err := s.content.Skins(ctx)
	if err != nil {
		return nil, err
	}
	if params.ModuleSlug == nil {
		return skins, nil
	}
	out := make([]api.Skin, 0, len(skins))
	for _, sk := range skins {
		if slices.Contains(sk.ModuleSlugs, *params.ModuleSlug) {
			out = append(out, sk)
		}
	}
	return out, nil
}

// ValidateContent validates a content repository without registering it
// (host/author, FR-99).
func (s *Service) ValidateContent(ctx context.Context, req api.ValidateContentJSONRequestBody) (api.ValidationReport, error) {
	if req.RepoUrl == "" {
		return api.ValidationReport{}, apperr.BadRequest(apperr.CodeInvalidRequest, "repoUrl is required")
	}
	return s.content.ValidateContent(ctx, req.RepoUrl, ptr.Deref(req.Ref))
}
