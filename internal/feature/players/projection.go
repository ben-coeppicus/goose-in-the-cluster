// Package players owns the player roster, held seats (FR-77), private
// progression (FR-69/84) and role management. Projection helpers here are pure
// and shared by other features (auth, dashboards) that render players.
package players

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// Summary projects a player row to the public summary.
func Summary(p storegen.Player) api.PlayerSummary {
	s := api.PlayerSummary{
		Id:          p.ID,
		DisplayName: p.DisplayName,
		Connection:  api.ConnectionState(p.Connection),
		SeatHeld:    p.SeatHeld != 0,
	}
	role := api.RoleId(p.Role)
	s.Role = &role
	if p.FlockID != nil {
		s.FlockId = p.FlockID
	}
	if p.Appearance != "" {
		s.Appearance = &p.Appearance
	}
	muted := p.Muted != 0
	s.Muted = &muted
	return s
}

// ToPlayer projects a player row to the full public Player, with badges.
func ToPlayer(p storegen.Player, badges []api.BadgeAward) api.Player {
	out := api.Player{
		Id:           p.ID,
		DisplayName:  p.DisplayName,
		Connection:   api.ConnectionState(p.Connection),
		SeatHeld:     p.SeatHeld != 0,
		GooseRank:    api.GooseRank(p.GooseRank),
		CareerPoints: int(p.CareerPoints),
		IsHost:       p.IsHost != 0,
		JoinedAt:     parseTime(p.JoinedAt),
		LastSeenAt:   parseTime(p.LastSeenAt),
	}
	role := api.RoleId(p.Role)
	out.Role = &role
	if p.FlockID != nil {
		out.FlockId = p.FlockID
	}
	if p.Appearance != "" {
		out.Appearance = &p.Appearance
	}
	muted := p.Muted != 0
	out.Muted = &muted
	if len(badges) > 0 {
		out.Badges = &badges
	}
	return out
}

// Career projects the career columns to the API Career.
func Career(p storegen.Player) api.Career {
	c := api.Career{
		Points:     int(p.CareerPoints),
		Rank:       api.GooseRank(p.GooseRank),
		Reputation: float32(p.Reputation),
		Unlocks:    jsonx.Strings(p.Unlocks),
	}
	if p.MentorSessions > 0 || p.LearnerSessions > 0 {
		c.Mentoring = &struct {
			LearnerSessions int `json:"learnerSessions"`
			MentorSessions  int `json:"mentorSessions"`
		}{
			LearnerSessions: int(p.LearnerSessions),
			MentorSessions:  int(p.MentorSessions),
		}
	}
	return c
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
