package cluster

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// History returns a downsampled vitals time series.
func (s *Service) History(ctx context.Context, window string, resolution int) (api.VitalsHistory, error) {
	if resolution <= 0 {
		resolution = 15
	}
	dur := parseWindow(window)
	since := time.Now().UTC().Add(-dur)
	rows, err := s.st.Q.ListVitalsSince(ctx, since.Format(time.RFC3339))
	if err != nil {
		return api.VitalsHistory{}, apperr.Wrap(err)
	}
	h := api.VitalsHistory{Window: window, ResolutionSeconds: resolution, Series: []api.VitalsSeries{}}
	overall := api.VitalsSeries{Metric: "overall.health"}
	for _, r := range rows {
		t := timex.Parse(r.At)
		overall.Points = append(overall.Points, struct {
			Time  time.Time `json:"time"`
			Value float32   `json:"value"`
		}{Time: t, Value: healthScore(r.Overall)})
	}
	h.Series = append(h.Series, overall)
	return h, nil
}

// Trim removes old samples (call periodically).
func (s *Service) Trim(ctx context.Context, olderThan time.Duration) error {
	cutoff := time.Now().UTC().Add(-olderThan).Format(time.RFC3339)
	return apperr.Wrap(s.st.Q.TrimVitalsBefore(ctx, cutoff))
}

func (s *Service) cache(v api.Vitals) {
	s.mu.Lock()
	s.latest = v
	s.has = true
	s.mu.Unlock()
}

func (s *Service) persist(ctx context.Context, v api.Vitals) {
	_ = s.st.Q.InsertVitalsSample(ctx, storegen.InsertVitalsSampleParams{
		At: v.CollectedAt.Format(time.RFC3339), Overall: string(v.Overall), Sample: jsonx.ToString(v),
	})
}

func parseWindow(w string) time.Duration {
	switch w {
	case "1h":
		return time.Hour
	case "run":
		return 24 * time.Hour
	default:
		return 15 * time.Minute
	}
}
