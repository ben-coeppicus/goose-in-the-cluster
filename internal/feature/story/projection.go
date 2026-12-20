// Package story owns the player-facing story surface: the current beat and
// narration, declarations that steer the story (FR-17, never scoring — FR-31),
// free hints with recorded usage (FR-51), table talk, and the hidden-saboteur
// accusation vote. The scripted spine and adaptive narrator live in the story
// director; this service projects and records player interaction with it.
package story

import (
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// beat projects a beat row to the API Beat, decoding its choices document.
func beat(row storegen.Beat) api.Beat {
	b := api.Beat{Id: row.ID, Title: row.Title, Kind: api.BeatKind(row.Kind), Body: row.Body}
	if row.RevealedAt != nil {
		t := parseTime(*row.RevealedAt)
		b.RevealedAt = &t
	}
	var choices []module.Choice
	if jsonx.Unmarshal(row.Choices, &choices) == nil && len(choices) > 0 {
		apiChoices := make([]api.Choice, 0, len(choices))
		for _, c := range choices {
			ac := api.Choice{Id: c.ID, Prompt: c.Prompt}
			for _, o := range c.Options {
				ac.Options = append(ac.Options, struct {
					Description *string `json:"description,omitempty"`
					Id          string  `json:"id"`
					Label       string  `json:"label"`
				}{Id: o.ID, Label: o.Label, Description: strPtr(o.Description)})
			}
			apiChoices = append(apiChoices, ac)
		}
		b.Choices = &apiChoices
	}
	return b
}

// narratorLine projects a narrator line row.
func narratorLine(r storegen.NarratorLine) api.NarratorLine {
	return api.NarratorLine{
		Id: r.ID, Speaker: api.NarratorLineSpeaker(r.Speaker), Text: r.Text,
		Tone: api.NarratorTone(r.Tone), At: parseTime(r.At), CharacterId: r.CharacterID,
	}
}

// declaration projects a declaration row, decoding evidence and any response.
func declaration(r storegen.Declaration) api.Declaration {
	d := api.Declaration{
		Id: r.ID, RunId: r.RunID, PlayerId: r.PlayerID, Kind: api.DeclarationKind(r.Kind),
		Text: r.Text, Status: api.DeclarationStatus(r.Status), At: parseTime(r.At),
		TargetPlayerId: r.TargetPlayerID, ChoiceId: r.ChoiceID,
	}
	if ev := jsonx.Strings(r.Evidence); len(ev) > 0 {
		d.Evidence = &ev
	}
	if r.Response != nil {
		var line api.NarratorLine
		if jsonx.Unmarshal(*r.Response, &line) == nil {
			d.Response = &line
		}
	}
	return d
}

// hint projects a hint row.
func hint(r storegen.Hint) api.Hint {
	return api.Hint{
		Id: r.ID, Level: int(r.Level), ObjectiveId: r.ObjectiveID,
		Text: r.Text, At: parseTime(r.At),
	}
}

// message projects a message row; tombstoned messages keep the fact but lose
// their text (host moderation).
func message(r storegen.Message) api.Message {
	m := api.Message{
		Id: r.ID, RunId: r.RunID, PlayerId: r.PlayerID, DisplayName: r.DisplayName,
		Channel: api.MessageChannel(r.Channel), Text: r.Text, At: parseTime(r.At),
	}
	if r.Deleted != 0 {
		deleted := true
		m.Deleted = &deleted
		m.Text = ""
	}
	return m
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t, _ = time.Parse(time.RFC3339, s)
	}
	return t.UTC()
}
