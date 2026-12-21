package tui

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// probeTimeout bounds every discovery probe; tests shorten it.
var probeTimeout = 4 * time.Second

// bounded runs fn and returns its result, or the timeout error if it does not
// finish in time. fn keeps running in the background when it ignores ctx, but
// the caller is never held up by it.
func bounded[T any](ctx context.Context, fn func(context.Context) T) (T, error) {
	ctx, cancel := context.WithTimeout(ctx, probeTimeout)
	defer cancel()
	ch := make(chan T, 1)
	go func() { ch <- fn(ctx) }()
	select {
	case v := <-ch:
		return v, nil
	case <-ctx.Done():
		var zero T
		return zero, fmt.Errorf("no answer within %s", probeTimeout)
	}
}

// Discover gathers everything the launcher shows. It never fails: a probe that
// errors or times out is recorded in Snapshot.Probes and discovery goes on.
func Discover(ctx context.Context, b Backend) Snapshot {
	s := Snapshot{Probes: map[string]error{}}
	var mu sync.Mutex
	note := func(name string, err error) {
		if err != nil {
			mu.Lock()
			s.Probes[name] = err
			mu.Unlock()
		}
	}

	type docResult struct {
		checks []Check
		ran    bool
	}
	type sessResult struct {
		items []SessionInfo
		err   error
	}
	type modResult struct {
		items []ModuleInfo
		err   error
	}

	var wg sync.WaitGroup
	run := func(f func()) { wg.Add(1); go func() { defer wg.Done(); f() }() }

	var embedded []ModuleInfo
	run(func() {
		c, err := bounded(ctx, func(context.Context) ConfigInfo { return b.Config() })
		note("config", err)
		if err == nil && c.Err != nil {
			note("config", c.Err)
		}
		mu.Lock()
		s.Config = c
		mu.Unlock()
	})
	run(func() {
		d, err := bounded(ctx, func(c context.Context) docResult {
			chk, ran := b.Doctor(c)
			return docResult{chk, ran}
		})
		note("doctor", err)
		mu.Lock()
		s.Checks, s.ChecksRan = d.checks, d.ran
		mu.Unlock()
	})
	run(func() {
		t, err := bounded(ctx, func(context.Context) []string { return b.ProviderTokens() })
		note("tokens", err)
		mu.Lock()
		s.Tokens = t
		mu.Unlock()
	})
	run(func() {
		u, err := bounded(ctx, func(c context.Context) bool { return b.DaemonUp(c) })
		note("daemon", err)
		mu.Lock()
		s.DaemonUp = u
		mu.Unlock()
	})
	run(func() {
		m, err := bounded(ctx, func(c context.Context) modResult {
			items, err := b.Modules(c, "")
			return modResult{items, err}
		})
		if err == nil {
			err = m.err
		}
		note("modules", err)
		embedded = m.items
	})
	var sessions []SessionInfo
	run(func() {
		r, err := bounded(ctx, func(c context.Context) sessResult {
			items, err := b.Sessions(c)
			return sessResult{items, err}
		})
		if err == nil {
			err = r.err
		}
		note("sessions", err)
		sessions = r.items
	})
	wg.Wait()

	s.Sessions = sessions
	s.Modules = embedded
	if live := firstLive(sessions); live != "" {
		m, err := bounded(ctx, func(c context.Context) modResult {
			items, err := b.Modules(c, live)
			return modResult{items, err}
		})
		if err == nil {
			err = m.err
		}
		note("operator-modules", err)
		s.Modules = mergeModules(embedded, m.items)
	}
	return s
}

// firstLive returns the first session that has not ended and answers.
func firstLive(ss []SessionInfo) string {
	for _, x := range ss {
		if !x.Ended && x.Reachable {
			return x.ID
		}
	}
	return ""
}

// mergeModules keeps embedded order and lets the operator's entry replace the
// embedded one with the same slug; operator-only modules are appended.
func mergeModules(embedded, operator []ModuleInfo) []ModuleInfo {
	by := make(map[string]ModuleInfo, len(operator))
	for _, m := range operator {
		by[m.Slug] = m
	}
	out := make([]ModuleInfo, 0, len(embedded)+len(operator))
	seen := map[string]bool{}
	for _, m := range embedded {
		if o, ok := by[m.Slug]; ok {
			m = o
		}
		out = append(out, m)
		seen[m.Slug] = true
	}
	for _, m := range operator {
		if !seen[m.Slug] {
			out = append(out, m)
		}
	}
	return out
}
