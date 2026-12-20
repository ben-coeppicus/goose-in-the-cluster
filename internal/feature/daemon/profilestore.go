package daemon

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/localstore/localgen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Caps keep the local profile bounded.
const (
	maxCampaignStates = 20
	maxRunSnapshots   = 10
)

// loadProfile reads the local-bound profile, or a fresh default if none yet.
func (s *Sessions) loadProfile(ctx context.Context) (api.LocalProfile, error) {
	row, err := s.d.Store.Q.GetLocalProfile(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultProfile(), nil
	}
	if err != nil {
		return api.LocalProfile{}, err
	}
	return profileFromRow(row)
}

func defaultProfile() api.LocalProfile {
	lang := "en"
	return api.LocalProfile{
		Career: api.Career{Rank: api.InternGoose, Unlocks: []string{}},
		Badges: []api.BadgeAward{}, PersonalBests: []api.PersonalBest{},
		Language: &lang,
	}
}

func profileFromRow(r localgen.LocalProfile) (api.LocalProfile, error) {
	p := defaultProfile()
	p.DisplayName, p.Language = &r.DisplayName, &r.Language
	created, updated := parseTime(r.CreatedAt), parseTime(r.UpdatedAt)
	p.CreatedAt, p.UpdatedAt = &created, &updated
	var cs []api.CampaignStateExport
	var rs []api.RunSnapshot
	for _, d := range []struct {
		src string
		dst any
	}{{r.Career, &p.Career}, {r.Badges, &p.Badges}, {r.PersonalBests, &p.PersonalBests}, {r.CampaignStates, &cs}, {r.RunSnapshots, &rs}} {
		if err := json.Unmarshal([]byte(d.src), d.dst); err != nil {
			return p, err
		}
	}
	p.CampaignStates, p.RunSnapshots = &cs, &rs
	if p.Badges == nil {
		p.Badges = []api.BadgeAward{}
	}
	if p.PersonalBests == nil {
		p.PersonalBests = []api.PersonalBest{}
	}
	return p, nil
}

// saveProfile persists p (creating the row on first save).
func (s *Sessions) saveProfile(ctx context.Context, p api.LocalProfile) error {
	cs, rs := []api.CampaignStateExport{}, []api.RunSnapshot{}
	if p.CampaignStates != nil {
		cs = *p.CampaignStates
	}
	if p.RunSnapshots != nil {
		rs = *p.RunSnapshots
	}
	enc := func(v any) string { b, _ := json.Marshal(v); return string(b) }
	ts := time.Now().UTC().Format(time.RFC3339Nano)
	created := ts
	if p.CreatedAt != nil {
		created = p.CreatedAt.UTC().Format(time.RFC3339Nano)
	}
	_, err := s.d.Store.Q.UpsertLocalProfile(ctx, localgen.UpsertLocalProfileParams{
		DisplayName: deref(p.DisplayName), Language: orDefault(deref(p.Language), "en"),
		Career: enc(p.Career), Badges: enc(p.Badges), PersonalBests: enc(p.PersonalBests),
		CampaignStates: enc(cs), RunSnapshots: enc(rs), CreatedAt: created, UpdatedAt: ts,
	})
	return err
}

// mutateProfile runs fn on the loaded profile and saves it, serialised so the
// periodic merge and PUT /local/profile cannot interleave.
func (s *Sessions) mutateProfile(ctx context.Context, fn func(*api.LocalProfile)) (api.LocalProfile, error) {
	s.profMu.Lock()
	defer s.profMu.Unlock()
	p, err := s.loadProfile(ctx)
	if err != nil {
		return p, err
	}
	fn(&p)
	if err := s.saveProfile(ctx, p); err != nil {
		return p, err
	}
	return s.loadProfile(ctx)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func orDefault(s, d string) string {
	if s == "" {
		return d
	}
	return s
}
