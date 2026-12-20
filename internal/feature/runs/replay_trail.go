package runs

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/apperr"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/timex"
)

// trailPage is how many events SyncTrail reads per query.
const trailPage = 500

// trailCursors remembers, per run, the last event scanned so a sync does not
// rescan telemetry noise; after a restart the cursor is rebuilt from the trail.
var trailCursors sync.Map

// trailLabels maps the event types that belong on the replay audit trail to a
// human action. High-churn telemetry (vitals, score updates, avatar state) is
// deliberately left off: the trail is the story of what happened (FR-32).
var trailLabels = map[string]string{
	"chaos.incident":     "The goose struck",
	"chaos.tier":         "Chaos escalated",
	"objective.verified": "Objective verified by monitoring",
	"run.phase":          "Run phase changed",
	"goose.defeated":     "The goose was defeated",
	"declaration.new":    "Player declared an action",
	"honk.called":        "A honk called for aid",
	"honk.answered":      "A honk was answered",
	"ability.activated":  "A role ability was used",
	"player.role":        "A player changed role",
	"story.beat":         "A story beat landed",
	"vote.update":        "The table voted",
	"debrief.ready":      "The debrief was prepared",
}

// trailDetail pulls the most descriptive payload fields into the action text
// and a resource reference, so the trail reads on its own at debrief.
func trailDetail(payload map[string]any) (detail, resource string) {
	str := func(k string) string { s, _ := payload[k].(string); return s }
	switch {
	case str("title") != "":
		detail = str("title")
	case str("objectiveId") != "":
		detail, resource = str("objectiveId"), "objective/"+str("objectiveId")
	case str("phase") != "":
		detail = str("phase")
	case payload["tier"] != nil:
		detail = fmt.Sprintf("tier %v", payload["tier"])
	}
	if r := str("targetRef"); r != "" {
		resource = r
	}
	return detail, resource
}

// trailEntryFor turns a logged event into a trail entry draft; ok is false for
// events that do not belong on the trail.
func trailEntryFor(ev storegen.Event) (action, resource string, ok bool) {
	label, ok := trailLabels[ev.Type]
	if !ok {
		return "", "", false
	}
	var payload map[string]any
	_ = json.Unmarshal([]byte(ev.Payload), &payload)
	detail, resource := trailDetail(payload)
	if detail != "" {
		label += ": " + detail
	}
	return label, resource, true
}

// minULIDAt is the smallest ULID for a millisecond, used as an exclusive event
// cursor so the trail resumes after a restart without duplicating entries.
func minULIDAt(t time.Time) string {
	var id ulid.ULID
	_ = id.SetTime(ulid.Timestamp(t))
	return id.String()
}

// SyncTrail appends trail entries for run events not yet on the trail. It is
// idempotent and resumes from the last entry, so every run leaves a
// reconstructable replay audit trail (FR-32). Player-originated events carry
// their actor; goose and system events are attributed to no player.
func (s *Service) SyncTrail(ctx context.Context, runID string) (int, error) {
	run, err := s.st.Q.GetRun(ctx, runID)
	if err != nil {
		return 0, apperr.NotFound("run-not-found", "no such run")
	}
	seq, err := s.st.Q.NextTrailSeq(ctx, runID)
	if err != nil {
		return 0, apperr.Wrap(err)
	}
	cursor := ""
	if v, ok := trailCursors.Load(runID); ok {
		cursor = v.(string)
	} else if seq > 1 {
		if last, lerr := s.st.Q.GetTrailEntry(ctx, storegen.GetTrailEntryParams{RunID: runID, Seq: seq - 1}); lerr == nil {
			cursor = minULIDAt(timex.Parse(last.Time).Add(time.Millisecond))
		}
	}
	added := 0
	for {
		rows, err := s.st.Q.ListEventsByRunAfter(ctx, storegen.ListEventsByRunAfterParams{RunID: &runID, ID: cursor, Limit: trailPage})
		if err != nil {
			return added, apperr.Wrap(err)
		}
		for _, ev := range rows {
			action, resource, ok := trailEntryFor(ev)
			cursor = ev.ID
			if !ok {
				continue
			}
			var player *string
			if ids.Valid(ev.Actor) {
				a := ev.Actor
				player = &a
			}
			flock := run.FlockID
			if _, cerr := s.st.Q.CreateTrailEntry(ctx, storegen.CreateTrailEntryParams{
				RunID: runID, Seq: seq, Time: ev.Time, ActorPlayerID: player, ActorFlockID: &flock,
				Action: action, ResourceRef: resource, Attribution: "visible",
			}); cerr != nil {
				return added, apperr.Wrap(cerr)
			}
			seq++
			added++
			trailCursors.Store(runID, cursor) // a failed later insert never duplicates this one
		}
		trailCursors.Store(runID, cursor)
		if len(rows) < trailPage {
			return added, nil
		}
	}
}
