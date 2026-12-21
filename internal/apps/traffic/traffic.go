// Package traffic is the scheduled call-graph load generator behind the
// per-company generator images (flash-sale, …). A profile is one scripted
// visit through a company's front door; the rate says how many visits start
// per second. Runs are always bounded in rate and in time, and a dead target
// is expected game state, never a job failure.
package traffic

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml for every generator built on this package.
const Version = "1.0.0"

// MaxDuration is the longest a run may last (CronJobs fire every 5 minutes).
const MaxDuration = 290 * time.Second

// Plan returns visits started per second for a named rate.
func Plan(rate string) (perSec int, err error) {
	switch rate {
	case "low":
		return 1, nil
	case "normal":
		return 5, nil
	case "flood":
		return 200, nil
	}
	return 0, fmt.Errorf("unknown --rate %q (expected low, normal or flood)", rate)
}

// visit is one scripted pass through a company's front door. n is a
// process-unique visit number profiles use to vary ids. It returns an error
// when any step fails; the runner counts it and moves on.
type visit func(ctx context.Context, c *http.Client, base string, n int64) error

var profiles = map[string]visit{
	"honkart-flash": honkartFlash,
	"featherworks":  featherworksFloor,
	"st-ganders":    stGanders,
	"gagglecorp":    gagglecorpOrders,
}

func names() string {
	var out []string
	for n := range profiles {
		out = append(out, n)
	}
	sort.Strings(out)
	return strings.Join(out, ", ")
}

func honkartFlash(ctx context.Context, c *http.Client, base string, n int64) error {
	skus := []string{"goose-egg", "honk-horn", "feather-duster"}
	sku := skus[int(n)%len(skus)]
	cart := "flash-" + strconv.FormatInt(n, 10)
	if err := call(ctx, c, http.MethodGet, base+"/api/search?q="+sku, nil); err != nil {
		return err
	}
	if err := call(ctx, c, http.MethodPost, base+"/api/cart/"+cart+"/items", fmt.Appendf(nil, `{"sku":%q,"qty":1}`, sku)); err != nil {
		return err
	}
	return call(ctx, c, http.MethodPost, base+"/api/checkout", fmt.Appendf(nil, `{"sku":%q,"qty":1}`, sku))
}

// featherworksFloor is a supervisor refreshing the factory-floor dashboard.
func featherworksFloor(ctx context.Context, c *http.Client, base string, _ int64) error {
	return call(ctx, c, http.MethodGet, base+"/api/floor", nil)
}

// stGanders reads a patient record through the portal, then books a slot.
func stGanders(ctx context.Context, c *http.Client, base string, n int64) error {
	patient := fmt.Sprintf("p-%04d", 1+int(n)%20)
	if err := call(ctx, c, http.MethodGet, base+"/api/record/"+patient, nil); err != nil {
		return err
	}
	slot := "slot-" + strconv.FormatInt(n, 10)
	return call(ctx, c, http.MethodPost, base+"/api/book", fmt.Appendf(nil, `{"patient":%q,"slot":%q}`, patient, slot))
}

// gagglecorpOrders places a retail order, which ships through logistics and books in the ledger.
func gagglecorpOrders(ctx context.Context, c *http.Client, base string, n int64) error {
	skus := []string{"goose-egg", "honk-horn", "feather-duster"}
	return call(ctx, c, http.MethodPost, base+"/orders", fmt.Appendf(nil, `{"sku":%q,"qty":1}`, skus[int(n)%len(skus)]))
}

func call(ctx context.Context, c *http.Client, method, url string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("%s %s: %s", method, url, resp.Status)
	}
	return nil
}

// bareName is a service name in this namespace (no dots).
var bareName = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// clusterBase resolves --url / --target to a base URL, refusing anything that
// is not loopback or an in-cluster name.
func clusterBase(url, target string) (string, bool) {
	if url != "" {
		return appkit.ClusterURL(url)
	}
	if bareName.MatchString(target) {
		return "http://" + target, true
	}
	return "", false
}

// Run drives the chosen profile against the target until --duration elapses
// or ctx ends. Only bad arguments return non-zero (2).
func Run(ctx context.Context, args []string, out io.Writer) int {
	log := slog.New(slog.NewJSONHandler(out, nil)).With("app", "traffic")
	fs := flag.NewFlagSet("traffic", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	profile := fs.String("profile", "", "which scripted visit to run: "+names())
	rate := fs.String("rate", "normal", "low|normal|flood")
	target := fs.String("target", "", "service name in this namespace")
	url := fs.String("url", "", "full base URL (overrides --target)")
	dur := fs.Duration("duration", 120*time.Second, "how long to run (max 290s)")
	if err := fs.Parse(args); err != nil {
		log.Error("bad arguments", "err", err.Error())
		return 2
	}
	run, ok := profiles[*profile]
	if !ok {
		log.Error("unknown --profile", "profile", *profile, "known", names())
		return 2
	}
	perSec, err := Plan(*rate)
	if err != nil {
		log.Error(err.Error())
		return 2
	}
	if *dur <= 0 || *dur > MaxDuration {
		log.Error("--duration out of range", "max", MaxDuration.String())
		return 2
	}
	base, ok := clusterBase(*url, *target)
	if !ok {
		log.Error("need --target=<service> or --url, and it must be inside the cluster", "url", *url, "target", *target)
		return 2
	}
	ctx, cancel := context.WithTimeout(ctx, *dur)
	defer cancel()
	log.Info("generating", "profile", *profile, "rate", *rate, "visitsPerSec", perSec, "duration", dur.String(), "target", base)

	client := &http.Client{Timeout: 2 * time.Second}
	tokens := make(chan int64, 64)
	var sent, failed, next atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for n := range tokens {
				if err := run(ctx, client, base, n); err != nil {
					failed.Add(1)
				} else {
					sent.Add(1)
				}
			}
		}()
	}
	tick := time.NewTicker(time.Second / time.Duration(perSec))
	defer tick.Stop()
	tokens <- next.Add(1) // first visit immediately, not after one tick
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-tick.C:
			select {
			case tokens <- next.Add(1):
			default: // workers saturated: drop rather than queue unboundedly
			}
		}
	}
	close(tokens)
	wg.Wait()
	log.Info("traffic finished", "ok", sent.Load(), "failed", failed.Load())
	return 0
}
