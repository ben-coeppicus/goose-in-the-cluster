//go:build e2e_cluster

package cluster

import (
	"context"
	"strconv"
	"testing"
	"time"
)

// St. Gander's call graph is real: the portal books through scheduling, which
// checks records, so locking the records out fails bookings at the front while
// every front-door pod stays Ready. (NetworkPolicy enforcement depends on the
// cluster's CNI, so this test does not rely on it.)
func TestStGandersCascade(t *testing.T) {
	g := start(t, "the-audit", "stganders", "stganders-records")
	ctx := context.Background()
	for name, n := range map[string]int32{"records-service": 2, "privacy-audit": 1, "scheduling": 1, "billing": 1, "patient-portal": 1} {
		eventually(t, 3*time.Minute, name+" ready", g.ready("stganders", name, n))
	}
	book := func(slot string) (int, string) {
		return proxy(t, "stganders", "patient-portal", "POST", "/api/book", `{"patient":"p-0003","slot":"`+slot+`"}`)
	}
	eventually(t, time.Minute, "a booking through the whole graph", func() string {
		if code, body := book("open-" + strconv.FormatInt(time.Now().UnixNano(), 10)); code != 201 {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})
	if code, body := proxy(t, "stganders", "patient-portal", "GET", "/api/record/p-0003", ""); code != 200 {
		t.Fatalf("record read: %d %s", code, body)
	}

	// The goose locks the records out: the symptom is at the portal, the cause two hops away.
	if err := g.o.Chaos.FireManual(ctx, g.runID, "records-lockout", ""); err != nil {
		t.Fatalf("fire records-lockout: %v", err)
	}
	eventually(t, 2*time.Minute, "bookings to fail with 502", func() string {
		if code, _ := book("lock-" + strconv.FormatInt(time.Now().UnixNano(), 10)); code != 502 {
			return "status " + strconv.Itoa(code)
		}
		return ""
	})
	eventually(t, time.Minute, "portal and scheduling to stay Ready", func() string {
		if r := g.ready("stganders", "patient-portal", 1)(); r != "" {
			return r
		}
		return g.ready("stganders", "scheduling", 1)()
	})

	g.scale("stganders", "records-service", 2)
	eventually(t, 3*time.Minute, "bookings to recover", func() string {
		if code, body := book("fixed-" + strconv.FormatInt(time.Now().UnixNano(), 10)); code != 201 {
			return strconv.Itoa(code) + " " + body
		}
		return ""
	})
}
