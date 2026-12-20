package story

import (
	"context"
	"strconv"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// InjectedRefPrefix starts the stable, authored-style ref of a host-injected
// beat ("injected-1", "injected-2", ...), so snapshots can name it.
const InjectedRefPrefix = "injected-"

// IsInjectedRef reports whether a beat ref belongs to a host-injected beat.
func IsInjectedRef(ref string) bool { return strings.HasPrefix(ref, InjectedRefPrefix) }

// InjectedOrd is the sort position of injected beats, after the authored spine.
const InjectedOrd = 999

// InjectBeat improvises a narrator beat (host plays the goose, FR-47). The beat
// gets a run-scoped id and a stable ref (injected-N) like an authored beat.
func (d *Director) InjectBeat(ctx context.Context, runID string, req api.ManualBeatRequest) error {
	beats, err := d.st.Q.ListBeatsByRun(ctx, runID)
	if err != nil {
		return apperr.Wrap(err)
	}
	n := 1
	for _, b := range beats {
		if IsInjectedRef(b.Ref) {
			n++
		}
	}
	ref := InjectedRefPrefix + strconv.Itoa(n)
	id := ref + "~" + runID[max(0, len(runID)-8):]
	if _, err := d.st.Q.CreateBeat(ctx, storegen.CreateBeatParams{
		ID: id, RunID: runID, Ord: InjectedOrd, Title: req.Title, Kind: "reactive",
		Body: req.Body, Choices: "[]",
	}); err != nil {
		return apperr.Wrap(err)
	}
	if err := d.st.Q.SetBeatRef(ctx, storegen.SetBeatRefParams{Ref: ref, ID: id}); err != nil {
		return apperr.Wrap(err)
	}
	speaker := "honkbert"
	if req.Speaker != nil {
		speaker = string(*req.Speaker)
	}
	mb := module.Beat{ID: ref, Title: req.Title, Body: req.Body, Speaker: speaker}
	return d.RevealBeat(ctx, runID, id, mb)
}
