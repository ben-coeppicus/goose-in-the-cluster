package trail

import (
	"context"
	"strings"
)

// UserPrefix is the Kubernetes username prefix of a player's client
// certificate (kept in step with access.UserPrefix).
const UserPrefix = "goose-"

// AuditRecord is the part of a Kubernetes audit event the trail needs.
type AuditRecord struct {
	User      string // certificate CN, e.g. goose-<playerId>
	Verb      string // get/list/watch/create/update/patch/delete
	Namespace string
	Resource  string // plural resource, e.g. deployments
	Name      string
}

// mutating audit verbs, in past tense for the trail line.
var verbWords = map[string]string{
	"create": "created", "update": "updated", "patch": "patched", "delete": "deleted",
	"deletecollection": "deleted",
}

// Ingest turns a cluster audit record into a trail entry. Reads and acts by
// non-player identities (the operator, the goose) are ignored; ok reports
// whether an entry was recorded.
func (t *Trail) Ingest(ctx context.Context, rec AuditRecord) (Recorded, bool, error) {
	word, mutating := verbWords[rec.Verb]
	if !mutating || !strings.HasPrefix(rec.User, UserPrefix) {
		return Recorded{}, false, nil
	}
	return t.Record(ctx, Action{
		PlayerID: strings.TrimPrefix(rec.User, UserPrefix), Verb: word,
		Namespace: rec.Namespace, Kind: rec.Resource, Name: rec.Name,
		Destructive: strings.HasPrefix(rec.Verb, "delete"),
	})
}
