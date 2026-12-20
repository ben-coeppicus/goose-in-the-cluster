// Package flocks owns sub-teams at the table: seats, home territories
// (FR-10/29), one active run per flock, and the goose avatar states that drive
// the 2D rig on stage.
package flocks

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Service manages flocks and their members.
type Service struct {
	st  *store.Store
	bus *events.Bus
}

// New builds the flocks service.
func New(st *store.Store, bus *events.Bus) *Service { return &Service{st: st, bus: bus} }

// Create creates a flock, optionally seeding members and territory.
func (s *Service) Create(ctx context.Context, req api.FlockCreateRequest) (api.Flock, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	id := ids.New()
	var namespaces []string
	if req.HomeNamespaces != nil {
		namespaces = *req.HomeNamespaces
	} else {
		namespaces = []string{"goose-" + id[:8]}
	}
	if _, err := s.st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: id, Name: req.Name, HomeNamespaces: jsonx.ToString(namespaces), CreatedAt: now,
	}); err != nil {
		return api.Flock{}, apperr.Wrap(err)
	}
	if req.PlayerIds != nil {
		for _, pid := range *req.PlayerIds {
			if err := s.st.Q.SetPlayerFlock(ctx, storegen.SetPlayerFlockParams{FlockID: &id, ID: pid}); err != nil {
				return api.Flock{}, apperr.Wrap(err)
			}
		}
	}
	return s.Get(ctx, id)
}

// Get returns one flock with its seats.
func (s *Service) Get(ctx context.Context, id string) (api.Flock, error) {
	row, err := s.st.Q.GetFlock(ctx, id)
	if err != nil {
		return api.Flock{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	return s.project(ctx, row)
}

// List returns all flocks.
func (s *Service) List(ctx context.Context) ([]api.Flock, error) {
	rows, err := s.st.Q.ListFlocks(ctx)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.Flock, 0, len(rows))
	for _, r := range rows {
		f, err := s.project(ctx, r)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, nil
}

// Update renames or re-territories a flock.
func (s *Service) Update(ctx context.Context, id string, patch api.FlockPatch) (api.Flock, error) {
	row, err := s.st.Q.GetFlock(ctx, id)
	if err != nil {
		return api.Flock{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	name := row.Name
	ns := jsonx.Strings(row.HomeNamespaces)
	if patch.Name != nil {
		name = *patch.Name
	}
	if patch.HomeNamespaces != nil {
		ns = *patch.HomeNamespaces
	}
	if _, err := s.st.Q.UpdateFlock(ctx, storegen.UpdateFlockParams{
		Name: name, HomeNamespaces: jsonx.ToString(ns), ID: id,
	}); err != nil {
		return api.Flock{}, apperr.Wrap(err)
	}
	return s.Get(ctx, id)
}

// Dissolve removes a flock, releasing its members' seats.
func (s *Service) Dissolve(ctx context.Context, id string) error {
	if _, err := s.st.Q.GetFlock(ctx, id); err != nil {
		return apperr.NotFound("flock-not-found", "no such flock")
	}
	members, _ := s.st.Q.ListPlayersByFlock(ctx, &id)
	for _, m := range members {
		_ = s.st.Q.SetPlayerFlock(ctx, storegen.SetPlayerFlockParams{FlockID: nil, ID: m.ID})
	}
	return apperr.Wrap(s.st.Q.DeleteFlock(ctx, id))
}

// AddMember moves a player into the flock.
func (s *Service) AddMember(ctx context.Context, flockID, playerID string) (api.Flock, error) {
	if _, err := s.st.Q.GetFlock(ctx, flockID); err != nil {
		return api.Flock{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	if _, err := s.st.Q.GetPlayer(ctx, playerID); err != nil {
		return api.Flock{}, apperr.NotFound("player-not-found", "no such player")
	}
	if err := s.st.Q.SetPlayerFlock(ctx, storegen.SetPlayerFlockParams{FlockID: &flockID, ID: playerID}); err != nil {
		return api.Flock{}, apperr.Wrap(err)
	}
	return s.Get(ctx, flockID)
}

// RemoveMember removes a player from the flock.
func (s *Service) RemoveMember(ctx context.Context, flockID, playerID string) (api.Flock, error) {
	if _, err := s.st.Q.GetFlock(ctx, flockID); err != nil {
		return api.Flock{}, apperr.NotFound("flock-not-found", "no such flock")
	}
	if err := s.st.Q.SetPlayerFlock(ctx, storegen.SetPlayerFlockParams{FlockID: nil, ID: playerID}); err != nil {
		return api.Flock{}, apperr.Wrap(err)
	}
	return s.Get(ctx, flockID)
}

// Geese returns the flock's avatar states.
func (s *Service) Geese(ctx context.Context, flockID string) ([]api.GooseAvatar, error) {
	if _, err := s.st.Q.GetFlock(ctx, flockID); err != nil {
		return nil, apperr.NotFound("flock-not-found", "no such flock")
	}
	members, err := s.st.Q.ListPlayersByFlock(ctx, &flockID)
	if err != nil {
		return nil, apperr.Wrap(err)
	}
	out := make([]api.GooseAvatar, 0, len(members))
	for _, m := range members {
		out = append(out, Avatar(ctx, s.st, m))
	}
	return out, nil
}

func (s *Service) project(ctx context.Context, row storegen.Flock) (api.Flock, error) {
	members, err := s.st.Q.ListPlayersByFlock(ctx, &row.ID)
	if err != nil {
		return api.Flock{}, apperr.Wrap(err)
	}
	ids := make([]string, 0, len(members))
	for _, m := range members {
		ids = append(ids, m.ID)
	}
	return api.Flock{
		Id:             row.ID,
		Name:           row.Name,
		HomeNamespaces: jsonx.Strings(row.HomeNamespaces),
		PlayerIds:      ids,
		ActiveRunId:    row.ActiveRunID,
		CreatedAt:      parseTime(row.CreatedAt),
	}, nil
}

// Avatar builds a goose avatar state for a player, reading the mood set by the
// scenario engine (avatar.state events) or defaulting to idle.
func Avatar(ctx context.Context, st *store.Store, p storegen.Player) api.GooseAvatar {
	mood := api.AvatarMoodIdle
	since := parseTime(p.JoinedAt)
	if kv, err := st.Q.GetKV(ctx, "avatar:"+p.ID); err == nil {
		var st struct {
			Mood  string `json:"mood"`
			Since string `json:"since"`
		}
		if jsonx.Unmarshal(kv.Value, &st) == nil && st.Mood != "" {
			mood = api.AvatarMood(st.Mood)
			if t := parseTime(st.Since); !t.IsZero() {
				since = t
			}
		}
	}
	av := api.GooseAvatar{
		PlayerId: p.ID, DisplayName: p.DisplayName, Mood: mood, Since: since,
		FlockId: p.FlockID,
	}
	role := api.RoleId(p.Role)
	av.Role = &role
	if p.Appearance != "" {
		av.Appearance = &p.Appearance
	}
	return av
}

// SetAvatarMood records an avatar mood transition and emits avatar.state.
func SetAvatarMood(ctx context.Context, st *store.Store, bus *events.Bus, playerID, mood string) {
	now := time.Now().UTC()
	_ = st.Q.SetKV(ctx, storegen.SetKVParams{
		Key:       "avatar:" + playerID,
		Value:     jsonx.ToString(map[string]string{"mood": mood, "since": now.Format(time.RFC3339)}),
		UpdatedAt: now.Format(time.RFC3339),
	})
	if bus != nil {
		if p, err := st.Q.GetPlayer(ctx, playerID); err == nil {
			_, _ = bus.Publish(ctx, events.Input{
				Type: "avatar.state", Actor: playerID,
				Payload: api.AvatarStatePayload{Goose: Avatar(ctx, st, p)},
			})
		}
	}
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
