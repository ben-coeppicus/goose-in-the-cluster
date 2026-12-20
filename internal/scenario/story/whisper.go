package story

import (
	"context"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// WhisperPlayer sends Honkbert's private whisper to a single player (FR-69).
// The text must come from authored content or real state — the guide never
// lies (FR-65). Whispers are never written to the public narration log.
func (d *Director) WhisperPlayer(ctx context.Context, runID, playerID, text string) error {
	_, err := d.narrate(ctx, runID, "honkbert", text, toneFor(d.currentMood(ctx, runID)), audience{PlayerID: playerID}, false)
	return err
}

// WhisperRole sends a whisper to everyone holding a role.
func (d *Director) WhisperRole(ctx context.Context, runID, roleID, text string) error {
	_, err := d.narrate(ctx, runID, "honkbert", text, toneFor(d.currentMood(ctx, runID)), audience{RoleID: roleID}, false)
	return err
}

// releaseWhispers drips each role's authored whispers as the story unfolds:
// the n-th whisper is released once n beats have been revealed. Released
// whispers are recorded in the cursor (shown in the role's briefing) and sent
// on the role-visibility event channel.
func (d *Director) releaseWhispers(ctx context.Context, run *runView, m module.Module, revealed int) error {
	if revealed == 0 || len(m.Briefings) == 0 {
		return nil
	}
	cur := run.cursor
	mood := api.NarratorMood(run.row.NarratorMood)
	dir := DirectnessFor(mood, m.DifficultyKnobs.InformationScarcity)
	changed := false
	for _, b := range m.Briefings {
		sent := len(cur.Whispers[b.RoleID])
		for i := sent; i < len(b.Whispers) && i < revealed; i++ {
			text := Voice(b.Whispers[i], dir, run.row.ID+b.RoleID)
			line, err := d.narrate(ctx, run.row.ID, "honkbert", text, toneFor(mood), audience{RoleID: b.RoleID}, false)
			if err != nil {
				return err
			}
			cur.Whispers[b.RoleID] = append(cur.Whispers[b.RoleID], Whisper{
				ID: line.Id, Text: text, Tone: string(line.Tone), At: line.At,
			})
			changed = true
		}
	}
	if !changed {
		return nil
	}
	return d.saveCursor(ctx, run.row.ID, cur)
}
