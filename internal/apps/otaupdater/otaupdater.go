// Package otaupdater is ota-updater (installed as `ota`): Featherworks'
// firmware rollout Job. It patches one bounded batch of out-of-date devices in
// fleet-registry per run and exits 1, naming the device, on the first failure.
package otaupdater

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

// MaxBatch caps how many devices one run may touch.
const MaxBatch = 50

type device struct {
	ID       string `json:"id"`
	Firmware string `json:"firmware"`
}

// Run executes one rollout pass and returns the process exit code: 0 done,
// 1 a device or the registry failed, 2 bad arguments.
func Run(ctx context.Context, args []string, out io.Writer) int {
	log := slog.New(slog.NewJSONHandler(out, nil)).With("app", "ota-updater")
	fs := flag.NewFlagSet("ota", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	registry := fs.String("registry", "", "fleet-registry base URL")
	firmware := fs.String("firmware", "", "firmware version to roll out")
	batch := fs.Int("batch", 10, "devices to update in this run (1-50)")
	if err := fs.Parse(args); err != nil || *registry == "" || *firmware == "" || *batch < 1 || *batch > MaxBatch {
		log.Error("usage: ota --registry=<url> --firmware=<version> [--batch=1..50]")
		return 2
	}
	base := strings.TrimRight(*registry, "/")
	client := &http.Client{Timeout: 5 * time.Second}

	resp, err := get(ctx, client, base+"/devices")
	if err != nil {
		log.Error("cannot list devices", "registry", base, "err", err.Error())
		return 1
	}
	var devs []device
	if err := json.Unmarshal(resp, &devs); err != nil {
		log.Error("registry returned garbage", "err", err.Error())
		return 1
	}
	log.Info("rollout starting", "firmware", *firmware, "batch", *batch, "devices", len(devs))
	updated := 0
	for _, d := range devs {
		if updated == *batch {
			break
		}
		if d.Firmware == *firmware {
			continue
		}
		body, _ := json.Marshal(map[string]string{"firmware": *firmware})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPatch, base+"/devices/"+url.PathEscape(d.ID), bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		r, err := client.Do(req)
		if err == nil {
			_, _ = io.Copy(io.Discard, r.Body)
			_ = r.Body.Close()
			if r.StatusCode >= 300 {
				err = fmt.Errorf("registry answered %s", r.Status)
			}
		}
		if err != nil {
			log.Error("firmware update failed", "device", d.ID, "firmware", *firmware, "err", err.Error())
			return 1
		}
		updated++
	}
	log.Info("rollout finished", "updated", updated)
	return 0
}

func get(ctx context.Context, c *http.Client, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	r, err := c.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = r.Body.Close() }()
	if r.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("registry answered %s", r.Status)
	}
	return io.ReadAll(io.LimitReader(r.Body, 1<<22))
}
