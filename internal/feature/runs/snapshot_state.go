package runs

import (
	"context"
	"encoding/json"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/scenario/story"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// snapshotStateType marks the synthetic trail entry that carries run state the
// api.RunSnapshot has no typed field for: the revealed-beat history and the
// run's replay modifiers. It rides inside the snapshot payload (trail) so the
// API contract is unchanged; older snapshots simply lack it.
const snapshotStateType = "run.snapshot.state"

// snapshotState is the payload of the synthetic snapshot-state trail entry.
type snapshotState struct {
	Modifiers     json.RawMessage `json:"modifiers,omitempty"`
	RevealedBeats []string        `json:"revealedBeats,omitempty"`
	// InjectedBeats are the host-improvised beats; they are not in the module,
	// so their content travels with the snapshot. Older snapshots lack it.
	InjectedBeats []injectedBeat `json:"injectedBeats,omitempty"`
	present       bool
}

// injectedBeat is one host-injected beat as carried by a snapshot.
type injectedBeat struct {
	Ref      string `json:"ref"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Revealed bool   `json:"revealed"`
}

// attachSnapshotState appends the state entry to the snapshot's trail.
func (s *Service) attachSnapshotState(ctx context.Context, snap *api.RunSnapshot) {
	row, err := s.st.Q.GetRun(ctx, snap.Run.Id)
	if err != nil {
		return
	}
	st := snapshotState{}
	if json.Valid([]byte(row.Modifiers)) {
		st.Modifiers = json.RawMessage(row.Modifiers)
	}
	if beats, berr := s.st.Q.ListBeatsByRun(ctx, snap.Run.Id); berr == nil {
		for _, b := range beats {
			switch {
			case story.IsInjectedRef(b.Ref):
				st.InjectedBeats = append(st.InjectedBeats, injectedBeat{
					Ref: b.Ref, Title: b.Title, Body: b.Body, Revealed: b.RevealedAt != nil,
				})
			case b.RevealedAt != nil && b.Ref != "":
				st.RevealedBeats = append(st.RevealedBeats, b.Ref)
			}
		}
	}
	var data map[string]any
	if raw, merr := json.Marshal(st); merr != nil || json.Unmarshal(raw, &data) != nil {
		return
	}
	items := []api.ReplayEntry{}
	if snap.Trail != nil {
		items = *snap.Trail
	}
	actor := "system"
	items = append(items, api.ReplayEntry{
		Seq: len(items), Type: api.EventType(snapshotStateType), Time: time.Now().UTC(), Actor: &actor, Data: &data,
	})
	snap.Trail = &items
}

// readSnapshotState extracts the state entry from a snapshot, if present.
func readSnapshotState(snap api.RunSnapshot) snapshotState {
	if snap.Trail == nil {
		return snapshotState{}
	}
	for _, e := range *snap.Trail {
		if string(e.Type) != snapshotStateType || e.Data == nil {
			continue
		}
		raw, err := json.Marshal(*e.Data)
		if err != nil {
			continue
		}
		var st snapshotState
		if json.Unmarshal(raw, &st) == nil {
			st.present = true
			return st
		}
	}
	return snapshotState{}
}

// modifiersOrDefault is the run's replay modifiers JSON ("{}" when unknown).
func (st snapshotState) modifiersOrDefault() string {
	if len(st.Modifiers) == 0 {
		return "{}"
	}
	return jsonx.ToString(st.Modifiers)
}

// revealedBeats is the ordered list of authored beat ids already shown. Snapshots that
// carry the history use it verbatim; older ones fall back to every spine beat
// up to and including the current one, in authored order.
func (st snapshotState) revealedBeats(m module.Module, src api.Run) []string {
	if st.present {
		return st.RevealedBeats
	}
	if src.CurrentBeatId == nil {
		return nil
	}
	var out []string
	for _, b := range m.Beats {
		out = append(out, b.ID)
		if b.ID == authoredID(*src.CurrentBeatId) {
			return out
		}
	}
	return []string{authoredID(*src.CurrentBeatId)}
}
