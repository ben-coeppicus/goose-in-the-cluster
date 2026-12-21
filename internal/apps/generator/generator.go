// Package generator is telemetry-generator (installed as `generate`): the
// scheduled device-telemetry source of "Fleet Fever". --rate=flood is the
// surge that overwhelms telemetry-ingest's 64Mi; it is always bounded in rate
// and in run time.
package generator

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

// MaxDuration is the longest a run may last (the CronJob fires every 5 minutes).
const MaxDuration = 290 * time.Second

// Plan returns batches per second and readings per batch for a named rate.
func Plan(rate string) (batchesPerSec, batchSize int, err error) {
	switch rate {
	case "low":
		return 1, 10, nil
	case "normal":
		return 5, 20, nil
	case "flood":
		return 500, 100, nil
	}
	return 0, 0, fmt.Errorf("unknown --rate %q (expected low, normal or flood)", rate)
}

// Batch renders one ingest request body with n readings.
func Batch(n int) string {
	var b strings.Builder
	b.WriteString(`{"deviceId":"dev-0007","readings":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `{"t":%d,"v":%d.37,"unit":"celsius","status":"ok"}`, 1735000000000+i, 20+i%5)
	}
	b.WriteString(`]}`)
	return b.String()
}

// Run posts batches to the target until --duration elapses or ctx ends.
// Failed posts (ingest down mid-flood) are expected and never fail the job;
// only bad arguments return non-zero (2).
func Run(ctx context.Context, args []string, out io.Writer) int {
	log := slog.New(slog.NewJSONHandler(out, nil)).With("app", "telemetry-generator")
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	rate := fs.String("rate", "normal", "low|normal|flood")
	target := fs.String("target", "", "service name in this namespace")
	url := fs.String("url", "", "full base URL (overrides --target)")
	dur := fs.Duration("duration", 120*time.Second, "how long to run (max 290s)")
	if err := fs.Parse(args); err != nil {
		log.Error("bad arguments", "err", err.Error())
		return 2
	}
	bps, size, err := Plan(*rate)
	if err != nil {
		log.Error(err.Error())
		return 2
	}
	if *dur <= 0 || *dur > MaxDuration {
		log.Error("--duration out of range", "max", MaxDuration.String())
		return 2
	}
	base := *url
	if base == "" {
		if *target == "" {
			log.Error("need --target=<service> or --url")
			return 2
		}
		base = "http://" + *target
	}
	ctx, cancel := context.WithTimeout(ctx, *dur)
	defer cancel()
	log.Info("generating", "rate", *rate, "batchesPerSec", bps, "batchSize", size, "duration", dur.String(), "target", base)

	payload := []byte(Batch(size))
	client := &http.Client{Timeout: 2 * time.Second}
	tokens := make(chan struct{}, 64)
	var sent, failed atomic.Int64
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range tokens {
				req, _ := http.NewRequestWithContext(ctx, http.MethodPost, base+"/ingest", bytes.NewReader(payload))
				req.Header.Set("Content-Type", "application/json")
				resp, err := client.Do(req)
				if err != nil || resp.StatusCode >= 300 {
					failed.Add(1)
				} else {
					sent.Add(1)
				}
				if resp != nil {
					_, _ = io.Copy(io.Discard, resp.Body)
					_ = resp.Body.Close()
				}
			}
		}()
	}
	tick := time.NewTicker(time.Second / time.Duration(bps))
	defer tick.Stop()
	tokens <- struct{}{} // first batch immediately, not after one tick
loop:
	for {
		select {
		case <-ctx.Done():
			break loop
		case <-tick.C:
			select {
			case tokens <- struct{}{}:
			default: // workers saturated: drop rather than queue unboundedly
			}
		}
	}
	close(tokens)
	wg.Wait()
	log.Info("generator finished", "sent", sent.Load(), "failed", failed.Load())
	return 0
}
