//go:build e2e_cluster

package cluster

import (
	"context"
	"strconv"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// GaggleCorp's divisions are one connected system: retail ships through
// logistics and books in the ledger, so losing logistics bounces orders at the
// front while retail-core stays Ready. The ledger is a StatefulSet on a real
// volume and its objective verifies from live state.
func TestGaggleCorpCascade(t *testing.T) {
	g := start(t, "gagglecorp-capstone", "gagglecorp", "gagglecorp-retail", "gagglecorp-logistics", "gagglecorp-media", "gagglecorp-finance")
	ctx := context.Background()
	for _, d := range []struct {
		ns, name string
		n        int32
	}{{"gagglecorp-retail", "retail-core", 3}, {"gagglecorp-logistics", "logistics-api", 1}, {"gagglecorp-media", "media-stream", 2}} {
		eventually(t, 4*time.Minute, d.name+" ready", g.ready(d.ns, d.name, d.n))
	}
	eventually(t, 5*time.Minute, "finance-ledger ready on its volume", func() string {
		var sts appsv1.StatefulSet
		if err := g.k.Get(ctx, client.ObjectKey{Namespace: "gagglecorp-finance", Name: "finance-ledger"}, &sts); err != nil {
			return err.Error()
		}
		if sts.Status.ReadyReplicas < 1 {
			return "ledger not ready yet"
		}
		return ""
	})

	order := `{"sku":"honk-horn","qty":1}`
	eventually(t, time.Minute, "an order through retail, logistics and the ledger", func() string {
		if code, body := proxy(t, "gagglecorp-retail", "retail-core", "POST", "/orders", order); code != 201 {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})
	g.verify(2*time.Minute, "day1-baseline", "day4-stabilize")

	if err := g.o.Chaos.FireManual(ctx, g.runID, "logistics-down", ""); err != nil {
		t.Fatalf("fire logistics-down: %v", err)
	}
	eventually(t, 2*time.Minute, "orders to bounce with 502", func() string {
		if code, body := proxy(t, "gagglecorp-retail", "retail-core", "POST", "/orders", order); code != 502 {
			return "status " + strconv.Itoa(code) + " " + body
		}
		return ""
	})
	eventually(t, time.Minute, "retail-core to stay Ready", g.ready("gagglecorp-retail", "retail-core", 3))
	// The cascade is visible in the shipped logs: retail-core names the dependency
	// that failed, and the log-shipper (one pod per node) has it. Keep failing
	// orders so every shipper pod the service proxy picks gets lines.
	eventually(t, 3*time.Minute, "retail-core's errors to reach the log-shipper", func() string {
		_, _ = proxy(t, "gagglecorp-retail", "retail-core", "POST", "/orders", order)
		code, body := proxy(t, "gagglecorp", "log-shipper", "GET", "/logs?app=retail-core", "")
		if code != 200 || !strings.Contains(body, "logistics-api") {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})

	g.scale("gagglecorp-logistics", "logistics-api", 1)
	eventually(t, 3*time.Minute, "orders to recover", func() string {
		if code, body := proxy(t, "gagglecorp-retail", "retail-core", "POST", "/orders", order); code != 201 {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})
}
