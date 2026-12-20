package learning

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// projectMentorship renders a mentorship row to the API projection.
func projectMentorship(m storegen.Mentorship) api.Mentorship {
	out := api.Mentorship{
		Id: m.ID, MentorId: m.MentorID, LearnerId: m.LearnerID,
		State: api.MentorshipState(m.State), At: parseTime(m.At),
		ObjectiveId: m.ObjectiveID,
	}
	cross := m.CrossFlock != 0
	out.CrossFlock = &cross
	handoffs := int(m.Handoffs)
	out.Handoffs = &handoffs
	return out
}

// projectFeedback renders a feedback row to the API projection.
func projectFeedback(f storegen.Feedback) api.Feedback {
	out := api.Feedback{
		Id: f.ID, RunId: f.RunID, AuthorId: f.AuthorID, Text: f.Text, At: parseTime(f.At),
		PlayerId: f.PlayerID, FlockId: f.FlockID,
	}
	if f.Rating != nil {
		r := int(*f.Rating)
		out.Rating = &r
	}
	return out
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

func clamp100(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
