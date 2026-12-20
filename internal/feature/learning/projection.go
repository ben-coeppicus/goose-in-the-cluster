package learning

import (
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

// projectMentorship renders a mentorship row to the API projection.
func projectMentorship(m storegen.Mentorship) api.Mentorship {
	out := api.Mentorship{
		Id: m.ID, MentorId: m.MentorID, LearnerId: m.LearnerID,
		State: api.MentorshipState(m.State), At: timex.Parse(m.At),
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
		Id: f.ID, RunId: f.RunID, AuthorId: f.AuthorID, Text: f.Text, At: timex.Parse(f.At),
		PlayerId: f.PlayerID, FlockId: f.FlockID,
	}
	if f.Rating != nil {
		r := int(*f.Rating)
		out.Rating = &r
	}
	return out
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
