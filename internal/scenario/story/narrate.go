package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/events"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	pkgevents "github.com/ben-coeppicus/goose-in-the-cluster/pkg/events"
)

// audience scopes who may see a narrator line (FR-69). The zero value is
// public; a RoleID scopes to one role; a PlayerID to one player.
type audience struct {
	RoleID   string
	PlayerID string
}

func (a audience) visibility() string {
	switch {
	case a.PlayerID != "":
		return pkgevents.VisibilityPlayer
	case a.RoleID != "":
		return pkgevents.VisibilityRole
	default:
		return pkgevents.VisibilityPublic
	}
}

// narrate emits a story.narrator event for the audience. Only public lines are
// persisted into the shared narration log; private whispers travel solely on
// the visibility-filtered event stream so they can never leak through
// StoryState.
func (d *Director) narrate(ctx context.Context, runID, speaker, text, tone string, to audience, persist bool) (api.NarratorLine, error) {
	now := time.Now().UTC()
	line := api.NarratorLine{
		Id: ids.New(), Speaker: api.NarratorLineSpeaker(speaker), Text: text,
		Tone: api.NarratorTone(tone), At: now,
	}
	if persist && to.visibility() == pkgevents.VisibilityPublic {
		if _, err := d.st.Q.CreateNarratorLine(ctx, storegen.CreateNarratorLineParams{
			ID: line.Id, RunID: runID, Speaker: speaker, Text: text, Tone: tone,
			At: now.Format(time.RFC3339),
		}); err != nil {
			return api.NarratorLine{}, apperr.Wrap(err)
		}
	}
	_, _ = d.bus.Publish(ctx, events.Input{
		Type: pkgevents.StoryNarrator, RunID: runID, Actor: "system",
		Visibility: to.visibility(), RoleID: to.RoleID, PlayerID: to.PlayerID,
		Payload: api.NarratorPayload{Line: line},
	})
	return line, nil
}
