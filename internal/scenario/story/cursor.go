package story

import (
	"context"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
)

// Whisper is a role-scoped narrator whisper already released to a role (FR-69).
// Released whispers live in the story cursor so a player's briefing shows
// exactly what the guide has told their role so far — no more, no less.
type Whisper struct {
	ID   string    `json:"id"`
	Text string    `json:"text"`
	Tone string    `json:"tone"`
	At   time.Time `json:"at"`
}

// Cursor is the director's private bookkeeping (runs.story_cursor): which
// whispers were released, which misinformation incidents were surfaced or
// debunked, and whether the story has shifted to its finale (FR-21).
type Cursor struct {
	Whispers  map[string][]Whisper `json:"whispers,omitempty"` // roleId -> released
	Surfaced  []string             `json:"surfaced,omitempty"` // misinformation alert ids narrated
	Debunked  []string             `json:"debunked,omitempty"` // alert ids the guide corrected
	Finale    bool                 `json:"finale,omitempty"`
	Aftermath bool                 `json:"aftermath,omitempty"`
}

// ParseCursor decodes a runs.story_cursor value; bad data yields an empty cursor.
func ParseCursor(raw string) Cursor {
	var c Cursor
	_ = jsonx.Unmarshal(raw, &c)
	if c.Whispers == nil {
		c.Whispers = map[string][]Whisper{}
	}
	return c
}

func has(list []string, id string) bool {
	for _, v := range list {
		if v == id {
			return true
		}
	}
	return false
}

func (d *Director) loadCursor(ctx context.Context, runID string) (Cursor, error) {
	run, err := d.st.Q.GetRun(ctx, runID)
	if err != nil {
		return Cursor{}, apperr.NotFound("run-not-found", "no such run")
	}
	return ParseCursor(run.StoryCursor), nil
}

func (d *Director) saveCursor(ctx context.Context, runID string, c Cursor) error {
	return apperr.Wrap(d.st.Q.SetRunStoryCursor(ctx, storegen.SetRunStoryCursorParams{
		StoryCursor: jsonx.ToString(c), ID: runID,
	}))
}
