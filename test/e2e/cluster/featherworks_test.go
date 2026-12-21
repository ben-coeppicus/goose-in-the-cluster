//go:build e2e_cluster

package cluster

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Featherworks' call graph is real: with fleet-registry gone the dashboard's
// floor view fails while the dashboard pod itself stays Ready.
func TestFeatherworksCascade(t *testing.T) {
	g := start(t, "fleet-fever", "featherworks")
	for name, n := range map[string]int32{"fleet-registry": 2, "factory-dashboard": 1} {
		eventually(t, 3*time.Minute, name+" ready", g.ready("featherworks", name, n))
	}
	eventually(t, time.Minute, "the floor view through the registry", func() string {
		code, body := proxy(t, "featherworks", "factory-dashboard", "GET", "/api/floor", "")
		if code != 200 || !strings.Contains(body, `"devices":50`) {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})

	if err := g.o.Chaos.FireManual(context.Background(), g.runID, "registry-down", ""); err != nil {
		t.Fatalf("fire registry-down: %v", err)
	}
	eventually(t, 2*time.Minute, "the floor view to fail with 502", func() string {
		if code, _ := proxy(t, "featherworks", "factory-dashboard", "GET", "/api/floor", ""); code != 502 {
			return "status " + strconv.Itoa(code)
		}
		return ""
	})
	eventually(t, time.Minute, "the dashboard to stay Ready", g.ready("featherworks", "factory-dashboard", 1))

	g.scale("featherworks", "fleet-registry", 2)
	eventually(t, 3*time.Minute, "the floor view to recover", func() string {
		if code, body := proxy(t, "featherworks", "factory-dashboard", "GET", "/api/floor", ""); code != 200 {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})
}
