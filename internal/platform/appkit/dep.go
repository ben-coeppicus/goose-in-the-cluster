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
		d.deps[name] = &Dep{Name: name, BaseURL: base, app: a, client: &http.Client{Timeout: depTimeout}, reqs: reqs, secs: secs.WithLabelValues(name)}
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
	if d.sabotaged() {
		d.reqs.WithLabelValues(d.Name, "0").Inc()
		d.app.Log.Error("dep error", "dep", d.Name, "err", ErrDepSabotaged.Error())
		return 0, nil, ErrDepSabotaged
	}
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
		code, resp, err = d.once(ctx, method, path, body, in)
		d.secs.Observe(time.Since(start).Seconds())
		d.reqs.WithLabelValues(d.Name, strconv.Itoa(code)).Inc()
		if err == nil && code < 500 {
			return code, resp, nil
		}
	}
	if err != nil {
		d.app.Log.Error("dep unreachable", "dep", d.Name, "path", path, "err", err.Error())
	} else {
		d.app.Log.Error("dep error", "dep", d.Name, "path", path, "status", code)
	}
	return code, resp, err
}

func (d *Dep) once(ctx context.Context, method, path string, body []byte, in *http.Request) (int, []byte, error) {
	req, err := http.NewRequestWithContext(context.WithoutCancel(ctx), method, d.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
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

// EnvDeps builds the dependencies named by $GOOSE_DEPS.
func (a *App) EnvDeps() (*Deps, error) { return a.Deps(os.Getenv("GOOSE_DEPS")) }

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
