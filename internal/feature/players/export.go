package players

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// ExportProgression shapes career/badges/bests for the local profile (FR-84).
func (s *Service) ExportProgression(ctx context.Context, playerID string) (api.ProgressionExport, error) {
	row, err := s.st.Q.GetPlayer(ctx, playerID)
	if err != nil {
		return api.ProgressionExport{}, apperr.NotFound("player-not-found", "no such player")
	}
	return api.ProgressionExport{
		PlayerId: playerID, ExportedAt: time.Now().UTC(), Career: Career(row),
		Badges: s.badges(ctx, playerID), PersonalBests: s.bests(ctx, playerID),
	}, nil
}

// ExportData is the full personal export (FR-90).
func (s *Service) ExportData(ctx context.Context, playerID string) (api.PlayerExport, error) {
	priv, err := s.Me(ctx, playerID)
	if err != nil {
		return api.PlayerExport{}, err
	}
	prog, _ := s.ExportProgression(ctx, playerID)
	return api.PlayerExport{
		Player: priv, Progression: prog, ExportedAt: time.Now().UTC(),
	}, nil
}
