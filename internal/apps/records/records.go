// Package records is records-service: St. Gander's patient records API
// (fictional patients, in memory). It reads DB_USER/DB_PASSWORD from its
// Secret, never logs the password, warns when the password looks guessable or
// shared, and reports every access to privacy-audit on a best-effort basis.
package records

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "2.2.0"

type patient struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Condition string `json:"condition"`
}

type event struct {
	Actor    string    `json:"actor"`
	Action   string    `json:"action"`
	Resource string    `json:"resource"`
	At       time.Time `json:"at"`
}

type service struct {
	mu       sync.Mutex
	patients map[string]patient
	order    []string
	audit    chan event
}

// Mount registers the patient routes, seeds twenty patients, warns about a
// weak DB_PASSWORD and starts the best-effort audit reporter.
func Mount(app *appkit.App, deps *appkit.Deps) {
	s := &service{patients: map[string]patient{}, audit: make(chan event, 256)}
	conds := []string{"sprained wing", "molting", "honk fatigue", "beak chip", "pond fever"}
	for i := 1; i <= 20; i++ {
		s.add(patient{Name: fmt.Sprintf("Patient %02d", i), Condition: conds[i%len(conds)]})
	}
	if pw := os.Getenv("DB_PASSWORD"); weak(pw) {
		app.Log.Warn("DB_PASSWORD looks guessable or shared; rotate it", "key", "DB_PASSWORD", "user", os.Getenv("DB_USER"))
	}
	app.Fault = appkit.Sabotage("")
	reqs := prometheus.NewCounter(prometheus.CounterOpts{Name: "records_requests_total", Help: "Record requests."})
	app.Registry().MustRegister(reqs)
	url := os.Getenv("PRIVACY_AUDIT_URL")
	if dep, ok := deps.Get("privacy-audit"); ok {
		url = dep.BaseURL
	}
	if url != "" {
		go s.report(app, url)
	}
	handle := func(action string, h func(http.ResponseWriter, *http.Request)) func(http.ResponseWriter, *http.Request) {
		return func(w http.ResponseWriter, r *http.Request) {
			reqs.Inc()
			s.record(r, action)
			h(w, r)
		}
	}
	app.Mux().HandleFunc("GET /patients", handle("read", s.list))
	app.Mux().HandleFunc("GET /patients/{id}", handle("read", s.get))
	app.Mux().HandleFunc("POST /patients", handle("create", s.create))
	app.SetReady(true)
}

// weak reports passwords that are short or carry a company/scenario name —
// the "shared secret" the audit module's story is about.
func weak(pw string) bool {
	if pw == "" {
		return false
	}
	l := strings.ToLower(pw)
	for _, w := range []string{"honkart", "stganders", "featherworks", "password", "goose"} {
		if strings.Contains(l, w) {
			return true
		}
	}
	return len(pw) < 16
}

func (s *service) add(p patient) patient {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = fmt.Sprintf("p-%04d", len(s.order)+1)
	s.patients[p.ID] = p
	s.order = append(s.order, p.ID)
	return p
}

func (s *service) record(r *http.Request, action string) {
	actor := r.Header.Get("X-Actor")
	if actor == "" {
		actor, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	select {
	case s.audit <- event{Actor: actor, Action: action, Resource: r.URL.Path, At: time.Now().UTC()}:
	default: // reporter is behind or absent: never block a record request
	}
}

func (s *service) report(app *appkit.App, url string) {
	client := &http.Client{Timeout: time.Second}
	for {
		select {
		case <-app.Context().Done():
			return
		case ev := <-s.audit:
			b, _ := json.Marshal(ev)
			resp, err := client.Post(url+"/events", "application/json", bytes.NewReader(b))
			if err != nil {
				app.Log.Warn("audit delivery failed", "err", err.Error())
				continue
			}
			_ = resp.Body.Close()
		}
	}
}

func (s *service) list(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	out := make([]patient, 0, len(s.order))
	for _, id := range s.order {
		out = append(out, s.patients[id])
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, out)
}

func (s *service) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	p, ok := s.patients[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *service) create(w http.ResponseWriter, r *http.Request) {
	var p patient
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&p); err != nil || p.Name == "" {
		http.Error(w, "need {name, condition}", http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusCreated, s.add(p))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
