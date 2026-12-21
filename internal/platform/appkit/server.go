// Package appkit is the shared kit for the example apps the launch modules
// deploy: an HTTP server with health and metrics, structured logging, and the
// sabotage flag the chaos engine flips (see Fault).
package appkit

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// App is one example-app process: mux, readiness, metrics and logger.
type App struct {
	Name    string
	Version string
	Log     *slog.Logger
	// Fault, when set, makes /healthz fail while sabotage is active.
	Fault *Fault

	ctx      context.Context
	cancel   context.CancelFunc
	mux      *http.ServeMux
	reg      *prometheus.Registry
	ready    atomic.Bool
	checks   []func(context.Context) error
	sabLogMu sync.Mutex
	sabLoud  bool
}

// New builds an App with /healthz and /metrics registered. It is not ready
// until SetReady(true).
func New(name, version string) *App {
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{ctx: ctx, cancel: cancel, Name: name, Version: version, Log: NewLogger(name), mux: http.NewServeMux(), reg: prometheus.NewRegistry()}
	info := prometheus.NewGauge(prometheus.GaugeOpts{
		Name:        "goose_app_info",
		Help:        "Static app identity.",
		ConstLabels: prometheus.Labels{"app": name, "version": version},
	})
	info.Set(1)
	a.reg.MustRegister(info)
	a.mux.HandleFunc("GET /healthz", a.healthz)
	a.mux.Handle("GET /metrics", promhttp.HandlerFor(a.reg, promhttp.HandlerOpts{}))
	return a
}

// Context ends when Run returns; background loops should stop with it.
func (a *App) Context() context.Context { return a.ctx }

// Mux returns the mux apps register their routes on.
func (a *App) Mux() *http.ServeMux { return a.mux }

// Registry returns the metrics registry for app-specific collectors.
func (a *App) Registry() *prometheus.Registry { return a.reg }

// SetReady flips readiness reported by /healthz.
func (a *App) SetReady(v bool) { a.ready.Store(v) }

func (a *App) addReadyCheck(f func(context.Context) error) { a.checks = append(a.checks, f) }

func (a *App) healthz(w http.ResponseWriter, r *http.Request) {
	if a.Fault != nil && a.Fault.Active() {
		a.sabLogMu.Lock()
		first := !a.sabLoud
		a.sabLoud = true
		a.sabLogMu.Unlock()
		if first {
			a.Log.Error("GOOSE_SABOTAGE set in config; refusing traffic", "key", "GOOSE_SABOTAGE")
		}
		http.Error(w, "sabotaged: GOOSE_SABOTAGE set in config", http.StatusServiceUnavailable)
		return
	}
	if !a.ready.Load() {
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	for _, check := range a.checks {
		if err := check(r.Context()); err != nil {
			http.Error(w, "not ready: "+err.Error(), http.StatusServiceUnavailable)
			return
		}
	}
	_, _ = fmt.Fprintln(w, "ok")
}

// Run serves until ctx is cancelled, then shuts down gracefully. It returns
// nil on a clean shutdown.
func (a *App) Run(ctx context.Context, addr string) error {
	defer a.cancel()
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: a.mux, ReadHeaderTimeout: 5 * time.Second}
	if a.Fault != nil && a.Fault.Active() {
		a.Log.Error("GOOSE_SABOTAGE set in config; this app will refuse traffic", "key", SabotageKey)
	}
	a.Log.Info("listening", "addr", ln.Addr().String(), "version", a.Version)
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return err
	}
	if err := <-errc; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// Main is the shared process entrypoint: it serves on :8080 (or $LISTEN_ADDR) until SIGTERM/SIGINT, watching the sabotage
// flag meanwhile, and returns the process exit code.
func (a *App) Main() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	if a.Fault != nil {
		go a.Fault.Watch(ctx)
	}
	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if err := a.Run(ctx, addr); err != nil {
		a.Log.Error("server failed", "err", err.Error())
		return 1
	}
	return 0
}
