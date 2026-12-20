package trail

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

// AuditPath is where the operator accepts Kubernetes audit webhook batches.
const AuditPath = "/internal/audit"

// auditBatch is the audit.k8s.io/v1 EventList the API server's audit webhook
// backend posts.
type auditBatch struct {
	Items []struct {
		Stage string `json:"stage"`
		Verb  string `json:"verb"`
		User  struct {
			Username string `json:"username"`
		} `json:"user"`
		ObjectRef struct {
			Resource  string `json:"resource"`
			Namespace string `json:"namespace"`
			Name      string `json:"name"`
		} `json:"objectRef"`
	} `json:"items"`
}

// AuditHandler accepts the cluster's audit webhook and turns player writes into
// trail entries (FR-28). Clusters configure the API server's audit webhook to
// point here; the bearer token keeps strangers from forging attribution. Only
// completed requests count, so one action is one entry.
func (t *Trail) AuditHandler(token string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if token == "" || subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var batch auditBatch
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<20)).Decode(&batch); err != nil {
			http.Error(w, "bad audit batch", http.StatusBadRequest)
			return
		}
		for _, it := range batch.Items {
			if it.Stage != "" && it.Stage != "ResponseComplete" {
				continue
			}
			_, _, _ = t.Ingest(r.Context(), AuditRecord{
				User: it.User.Username, Verb: it.Verb, Namespace: it.ObjectRef.Namespace,
				Resource: it.ObjectRef.Resource, Name: it.ObjectRef.Name,
			})
		}
		w.WriteHeader(http.StatusOK)
	})
}
