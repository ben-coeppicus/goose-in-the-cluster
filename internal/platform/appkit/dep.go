package appkit

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// ErrDepSabotaged is returned by Dep.Do while the dependency's sabotage flag
// (env GOOSE_SABOTAGE_<NAME>) is on: the call fails without touching the wire.
var ErrDepSabotaged = errors.New("dependency sabotaged by config")

const (
	depTimeout  = 2 * time.Second
	maxDepBody  = 1 << 20
	traceHeader = "traceparent"
)

var traceRE = regexp.MustCompile(`^00-([0-9a-f]{32})-[0-9a-f]{16}-[0-9a-f]{2}$`)

// ParseDeps parses a GOOSE_DEPS spec of comma-separated name=url pairs. An
// empty spec is valid and yields no dependencies; anything malformed is an
// error so a typo never silently disables a dependency.
func ParseDeps(spec string) (map[string]string, error) {
	out := map[string]string{}
	if strings.TrimSpace(spec) == "" {
		return out, nil
	}
	for _, part := range strings.Split(spec, ",") {
		name, raw, ok := strings.Cut(strings.TrimSpace(part), "=")
		name, raw = strings.TrimSpace(name), strings.TrimSpace(raw)
		if !ok || name == "" || raw == "" {
			return nil, fmt.Errorf("GOOSE_DEPS: %q is not name=url", part)
		}
		if _, dup := out[name]; dup {
			return nil, fmt.Errorf("GOOSE_DEPS: duplicate dependency %q", name)
		}
		u, err := url.Parse(raw)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return nil, fmt.Errorf("GOOSE_DEPS: %q: %q is not an absolute http(s) URL", name, raw)
		}
		out[name] = strings.TrimRight(raw, "/")
	}
	return out, nil
}

// Deps are the named downstream services an app calls.
type Deps struct {
	deps map[string]*Dep
}

// Dep is one downstream service.
type Dep struct {
	Name, BaseURL string
	app           *App
	client        *http.Client
	reqs          *prometheus.CounterVec
	secs          prometheus.Observer
}

// Deps builds the dependency clients from a GOOSE_DEPS spec and registers
// their metrics on the app's registry.
func (a *App) Deps(spec string) (*Deps, error) {
	m, err := ParseDeps(spec)
	if err != nil {
		return nil, err
	}
	reqs := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "goose_dep_requests_total", Help: "Calls to dependencies by dep and status code (0 = no response)."}, []string{"dep", "code"})
	secs := prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "goose_dep_request_seconds", Help: "Dependency call latency."}, []string{"dep"})
	a.reg.MustRegister(reqs, secs)
	d := &Deps{deps: map[string]*Dep{}}
	for name, base := range m {
		d.deps[name] = &Dep{Name: name, BaseURL: base, app: a, client: &http.Client{}, reqs: reqs, secs: secs.WithLabelValues(name)}
	}
	return d, nil
}

// Get returns the named dependency. It is safe on a nil *Deps.
func (d *Deps) Get(name string) (*Dep, bool) {
	if d == nil {
		return nil, false
	}
	dep, ok := d.deps[name]
	return dep, ok
}

func (d *Dep) sabotaged() bool {
	key := "GOOSE_SABOTAGE_" + strings.ToUpper(strings.NewReplacer("-", "_", ".", "_").Replace(d.Name))
	return isTrue(os.Getenv(key))
}

// Do calls the dependency. in, when non-nil, is the inbound request whose
// trace context is propagated. GETs are retried once on a connection error or
// 5xx; other methods never are. A non-nil error means no usable response.
func (d *Dep) Do(ctx context.Context, method, path string, body []byte, in *http.Request) (int, []byte, error) {
	return d.DoWith(ctx, method, path, body, in, nil)
}

// DoWith is Do with extra request headers (an Idempotency-Key, say). The whole
// call, retry included, shares one 2s budget and ends when ctx does.
func (d *Dep) DoWith(ctx context.Context, method, path string, body []byte, in *http.Request, hdr http.Header) (int, []byte, error) {
	if d.sabotaged() {
		d.reqs.WithLabelValues(d.Name, "0").Inc()
		d.app.Log.Error("dep error", "dep", d.Name, "err", ErrDepSabotaged.Error())
		return 0, nil, ErrDepSabotaged
	}
	ctx, cancel := context.WithTimeout(ctx, depTimeout)
	defer cancel()
	attempts := 1
	if method == http.MethodGet {
		attempts = 2
	}
	var (
		code int
		resp []byte
		err  error
	)
	for i := 0; i < attempts; i++ {
		start := time.Now()
		code, resp, err = d.once(ctx, method, path, body, in, hdr)
		d.secs.Observe(time.Since(start).Seconds())
		d.reqs.WithLabelValues(d.Name, strconv.Itoa(code)).Inc()
		if err == nil && code < 500 {
			return code, resp, nil
		}
		if ctx.Err() != nil {
			break
		}
	}
	if err != nil {
		d.app.Log.Error("dep unreachable", "dep", d.Name, "path", path, "err", err.Error())
	} else {
		d.app.Log.Error("dep error", "dep", d.Name, "path", path, "status", code)
	}
	return code, resp, err
}

func (d *Dep) once(ctx context.Context, method, path string, body []byte, in *http.Request, hdr http.Header) (int, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, d.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header[http.CanonicalHeaderKey(k)] = v
	}
	req.Header.Set(traceHeader, nextTraceparent(in))
	r, err := d.client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer func() { _ = r.Body.Close() }()
	b, err := io.ReadAll(io.LimitReader(r.Body, maxDepBody))
	if err != nil {
		return 0, nil, err
	}
	return r.StatusCode, b, nil
}

// nextTraceparent keeps the inbound trace id (when valid) and mints a new span id.
func nextTraceparent(in *http.Request) string {
	trace := ""
	if in != nil {
		if m := traceRE.FindStringSubmatch(in.Header.Get(traceHeader)); m != nil {
			trace = m[1]
		}
	}
	if trace == "" {
		trace = randHex(16)
	}
	return "00-" + trace + "-" + randHex(8) + "-01"
}

func randHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// EnvDeps builds the dependencies named by $GOOSE_DEPS. Those also listed in
// $GOOSE_DEPS_REQUIRED (comma separated) are required: while one is
// unreachable, /healthz fails and the pod leaves rotation. Everything else
// degrades and never affects readiness.
func (a *App) EnvDeps() (*Deps, error) {
	d, err := a.Deps(os.Getenv("GOOSE_DEPS"))
	if err != nil {
		return nil, err
	}
	for _, name := range strings.Split(os.Getenv("GOOSE_DEPS_REQUIRED"), ",") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		dep, ok := d.Get(name)
		if !ok {
			return nil, fmt.Errorf("GOOSE_DEPS_REQUIRED: %q is not in GOOSE_DEPS", name)
		}
		a.requireDep(dep)
	}
	return d, nil
}

// MustDeps is EnvDeps for process entrypoints: a malformed $GOOSE_DEPS is
// logged and ends the process, so a typo never silently disables a dependency.
func (a *App) MustDeps() *Deps {
	d, err := a.EnvDeps()
	if err != nil {
		a.Log.Error("bad config", "err", err.Error())
		os.Exit(1)
	}
	return d
}

const probeTTL = 2 * time.Second

// requireDep makes dep's reachability part of readiness. The probe result is
// cached briefly so kubelet probes do not become a dependency flood.
func (a *App) requireDep(dep *Dep) {
	var (
		mu   sync.Mutex
		at   time.Time
		last error
	)
	a.addReadyCheck(func(ctx context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(at) < probeTTL {
			return last
		}
		last = dep.probe(ctx)
		at = time.Now()
		return last
	})
}

// probe asks the dependency's /healthz once, outside the call metrics.
func (d *Dep) probe(ctx context.Context) error {
	if d.sabotaged() {
		return fmt.Errorf("dependency %s: %w", d.Name, ErrDepSabotaged)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, d.BaseURL+"/healthz", nil)
	if err != nil {
		return err
	}
	r, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("dependency %s unreachable", d.Name)
	}
	_ = r.Body.Close()
	if r.StatusCode >= 300 {
		return fmt.Errorf("dependency %s unhealthy (%d)", d.Name, r.StatusCode)
	}
	return nil
}

// ClusterURL accepts an absolute http(s) URL whose host is loopback or an
// in-cluster service name (*.svc, *.svc.cluster.local), and returns it without
// a trailing slash. Generators and jobs that can generate load use it so a
// learner-editable manifest never aims them at the outside world.
func ClusterURL(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return "", false
	}
	h := u.Hostname()
	if h == "localhost" || h == "127.0.0.1" || strings.HasSuffix(h, ".svc.cluster.local") || strings.HasSuffix(h, ".svc") {
		return strings.TrimRight(raw, "/"), true
	}
	return "", false
}
