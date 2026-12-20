package content

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgchaos "github.com/ben-coeppicus/goose-in-the-cluster/pkg/chaos"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	pkgscoring "github.com/ben-coeppicus/goose-in-the-cluster/pkg/scoring"
	pkgskin "github.com/ben-coeppicus/goose-in-the-cluster/pkg/skin"
)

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
			Description: ptr.OrNil(v.Description), Weights: projectWeights(v.Weights),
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
			Description: ptr.OrNil(sk.Description), ModuleSlugs: sk.ModuleSlugs,
			CompanySlug: ptr.OrNil(sk.CompanySlug),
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
			SourceId: r.SourceID, Tagline: ptr.OrNil(c.Tagline),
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
