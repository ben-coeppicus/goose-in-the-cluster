// Package ledger is GaggleCorp's finance-ledger: an append-only, fsynced
// ledger file on the pod's volume. It is the last thing to fail in the grand
// incident — until the volume fills or the file cannot be written.
package ledger

import (
	"bufio"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "1.9.0"

// DefaultDir is where the capstone mounts the ledger's volume.
const DefaultDir = "/var/lib/ledger"

// defaultMaxBytes caps the ledger file; past it writes get 507 and reads keep working.
const defaultMaxBytes = 5 << 20

type entry struct {
	Account string `json:"account"`
	Amount  int    `json:"amount"`
}

// Service is the ledger: balances rebuilt from the file at start.
type Service struct {
	mu       sync.Mutex
	balances map[string]int
	f        *os.File // nil when the volume is not writable: entries stay in memory
	size     int64
	maxBytes int64
}

// Mount opens (or creates) <dir>/ledger.log, replays it, and registers the
// routes. An unwritable dir falls back to memory with a logged warning.
func Mount(app *appkit.App, dir string) *Service {
	s := &Service{balances: map[string]int{}, maxBytes: defaultMaxBytes}
	if err := s.open(dir); err != nil {
		app.Log.Warn("ledger volume is not writable; keeping entries in memory", "dir", dir, "err", err.Error())
	}
	app.Fault = appkit.Sabotage("")
	posted := prometheus.NewCounter(prometheus.CounterOpts{Name: "ledger_entries_total", Help: "Ledger entries accepted."})
	app.Registry().MustRegister(posted)
	app.Mux().HandleFunc("POST /entries", func(w http.ResponseWriter, r *http.Request) {
		if app.Fault.Active() {
			http.Error(w, "ledger unavailable: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
			return
		}
		var e entry
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&e); err != nil || e.Account == "" || e.Amount == 0 {
			http.Error(w, "need {account, amount != 0}", http.StatusBadRequest)
			return
		}
		switch err := s.append(e); err {
		case nil:
			posted.Inc()
			w.WriteHeader(http.StatusCreated)
		case errFull:
			app.Log.Error("ledger is full; refusing writes", "maxBytes", s.maxBytes)
			http.Error(w, "ledger is full", http.StatusInsufficientStorage)
		default:
			app.Log.Error("ledger write failed", "err", err.Error())
			http.Error(w, "ledger write failed", http.StatusInternalServerError)
		}
	})
	app.Mux().HandleFunc("GET /balance/{account}", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		b := s.balances[r.PathValue("account")]
		s.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"account": r.PathValue("account"), "balance": b})
	})
	app.SetReady(true)
	return s
}

func (s *Service) open(dir string) error {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(dir, "ledger.log"), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o640)
	if err != nil {
		return err
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var e entry
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Account != "" {
			s.balances[e.Account] += e.Amount
		}
		s.size += int64(len(sc.Bytes())) + 1
	}
	s.f = f
	return nil
}

type fullError struct{}

func (fullError) Error() string { return "ledger full" }

var errFull error = fullError{}

func (s *Service) append(e entry) error {
	line, _ := json.Marshal(e)
	line = append(line, '\n')
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.size+int64(len(line)) > s.maxBytes {
		return errFull
	}
	if s.f != nil {
		if _, err := s.f.Write(line); err != nil {
			return err
		}
		if err := s.f.Sync(); err != nil {
			return err
		}
	}
	s.size += int64(len(line))
	s.balances[e.Account] += e.Amount
	return nil
}
