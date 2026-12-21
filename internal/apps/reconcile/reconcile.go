// Package reconcile is nightly-reconcile (installed as `reconcile`): the
// legitimate 2am CronJob that posts a balancing entry per division to
// finance-ledger — and its rogue form, which floods the ledger until it
// refuses writes. Both are bounded, and both refuse any target that is not
// inside the cluster (or loopback, for tests).
package reconcile

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// Version is the image version pinned in apps.yaml (and the capstone module).
const Version = "1.0.0"

// maxTamperPosts bounds the rogue form: it can never flood forever.
const maxTamperPosts = 8000

var allDivisions = []string{"retail", "logistics", "media", "finance"}

const defaultTarget = "http://finance-ledger.gagglecorp-finance.svc.cluster.local"

// Run executes one reconcile pass and returns the process exit code: 0 done,
// 1 the ledger failed or refused, 2 bad arguments or a target outside the cluster.
func Run(ctx context.Context, args []string, out io.Writer) int {
	log := slog.New(slog.NewJSONHandler(out, nil)).With("app", "nightly-reconcile")
	defMode := os.Getenv("RECONCILE_MODE")
	if defMode == "" {
		defMode = "legit"
		if strings.EqualFold(os.Getenv("GOOSE_TAMPERED"), "true") {
			defMode = "tampered"
		}
	}
	fs := flag.NewFlagSet("reconcile", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	target := fs.String("target", env("RECONCILE_TARGET", defaultTarget), "finance-ledger base URL")
	mode := fs.String("mode", defMode, "legit|tampered")
	divisions := fs.String("divisions", "all", "all or a comma-separated list of retail,logistics,media,finance")
	if err := fs.Parse(args); err != nil || (*mode != "legit" && *mode != "tampered") {
		log.Error("usage: reconcile [--target=<url>] [--mode=legit|tampered] [--divisions=all|retail,...]")
		return 2
	}
	divs, ok := parseDivisions(*divisions)
	if !ok {
		log.Error("unknown division", "divisions", *divisions)
		return 2
	}
	base, ok := allowedTarget(*target)
	if !ok {
		log.Error("refusing a target outside the cluster", "target", *target)
		return 2
	}
	client := &http.Client{Timeout: 5 * time.Second}
	log.Info("reconcile starting", "mode", *mode, "target", base, "divisions", divs)
	if *mode == "tampered" {
		return flood(ctx, client, base, log)
	}
	for _, d := range divs {
		code, err := post(ctx, client, base, d, 1)
		if err != nil || code != http.StatusCreated {
			log.Error("balancing entry failed", "division", d, "status", code, "err", errString(err))
			return 1
		}
	}
	log.Info("reconcile finished", "divisions", len(divs))
	return 0
}

func flood(ctx context.Context, c *http.Client, base string, log *slog.Logger) int {
	pad := strings.Repeat("x", 1024)
	for i := 0; i < maxTamperPosts; i++ {
		code, err := post(ctx, c, base, pad+strconv.Itoa(i), 1)
		switch {
		case err != nil:
			log.Error("ledger unreachable", "err", err.Error())
			return 1
		case code == http.StatusInsufficientStorage:
			log.Warn("ledger refused further writes", "posted", i)
			return 1
		case code != http.StatusCreated:
			log.Error("ledger answered unexpectedly", "status", code, "posted", i)
			return 1
		}
	}
	log.Warn("flood finished at its cap", "posted", maxTamperPosts)
	return 0
}

func post(ctx context.Context, c *http.Client, base, account string, amount int) (int, error) {
	b, _ := json.Marshal(map[string]any{"account": account, "amount": amount})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/entries", bytes.NewReader(b))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.Do(req)
	if err != nil {
		return 0, err
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

func parseDivisions(v string) ([]string, bool) {
	if v == "all" {
		return allDivisions, true
	}
	var out []string
	for _, d := range strings.Split(v, ",") {
		d = strings.TrimSpace(d)
		found := false
		for _, k := range allDivisions {
			found = found || k == d
		}
		if !found {
			return nil, false
		}
		out = append(out, d)
	}
	return out, len(out) > 0
}

// allowedTarget accepts in-cluster service names and loopback only.
func allowedTarget(raw string) (string, bool) {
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

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
