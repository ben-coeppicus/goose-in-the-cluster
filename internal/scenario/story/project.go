package story

import (
	"context"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ptr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// projectBeat projects a stored beat row to the API Beat, decoding choices.
func (d *Director) projectBeat(ctx context.Context, beatID string) api.Beat {
	row, err := d.st.Q.GetBeat(ctx, beatID)
	if err != nil {
		return api.Beat{Id: beatID}
	}
	b := api.Beat{Id: row.ID, Title: row.Title, Kind: api.BeatKind(row.Kind), Body: row.Body}
	if row.RevealedAt != nil {
		t := timex.Parse(*row.RevealedAt)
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
				}{Id: o.ID, Label: o.Label, Description: ptr.OrNil(o.Description)})
			}
			apiChoices = append(apiChoices, ac)
		}
		b.Choices = &apiChoices
	}
	return b
}
