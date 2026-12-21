//go:build e2e_cluster

package cluster

import (
	"bytes"
	"context"
	"errors"
	neturl "net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// proxy calls a Service inside the cluster through the API server's service
// proxy, so the test needs no port-forward. It returns the upstream status.
func proxy(t *testing.T, ns, svc, method, path, body string) (int, string) {
	t.Helper()
	kctx := os.Getenv("GOOSE_E2E_CONTEXT")
	if kctx == "" {
		kctx = "kind-goose-e2e"
	}
	cfg, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(clientcmd.NewDefaultClientConfigLoadingRules(), &clientcmd.ConfigOverrides{CurrentContext: kctx}).ClientConfig()
	if err != nil {
		t.Fatal(err)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		t.Fatal(err)
	}
	// Suffix escapes "?", so the query travels as parameters instead.
	p, rawQuery, _ := strings.Cut(path, "?")
	req := cs.CoreV1().RESTClient().Verb(method).Namespace(ns).Resource("services").Name(svc + ":80").SubResource("proxy").Suffix(p)
	if q, err := neturl.ParseQuery(rawQuery); err == nil {
		for k, vs := range q {
			for _, v := range vs {
				req = req.Param(k, v)
			}
		}
	}
	if body != "" {
		req = req.Body(bytes.NewReader([]byte(body))).SetHeader("Content-Type", "application/json")
	}
	var code int
	raw, err := req.Do(context.Background()).StatusCode(&code).Raw()
	if err != nil && code == 0 {
		// client-go hides the status of errors it does not map (a plain-text
		// 502 from the app, say); the APIStatus still carries it.
		var st apierrors.APIStatus
		if errors.As(err, &st) && st.Status().Code != 0 {
			return int(st.Status().Code), err.Error()
		}
		return 0, err.Error()
	}
	return code, string(raw)
}

func (g *game) ready(ns, name string, want int32) func() string {
	return func() string {
		var d appsv1.Deployment
		if err := g.k.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, &d); err != nil {
			return err.Error()
		}
		if d.Status.ReadyReplicas < want {
			return name + " not ready"
		}
		return ""
	}
}

func (g *game) scale(ns, name string, n int32) {
	g.t.Helper()
	var d appsv1.Deployment
	if err := g.k.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, &d); err != nil {
		g.t.Fatal(err)
	}
	d.Spec.Replicas = &n
	if err := g.k.Update(context.Background(), &d); err != nil {
		g.t.Fatal(err)
	}
}

// Honkart's call graph is real: killing payments or search shows up as
// failures at the front door while every front-door pod stays Ready.
func TestHonkartCascade(t *testing.T) {
	g := start(t, "the-night-outage", "honkart", "honkart-jobs")
	ctx := context.Background()
	for name, n := range map[string]int32{"storefront": 2, "cart": 1, "search": 1, "payments": 1} {
		eventually(t, 3*time.Minute, name+" ready", g.ready("honkart", name, n))
	}
	g.scale("honkart", "checkout", 1)
	eventually(t, 3*time.Minute, "checkout ready", g.ready("honkart", "checkout", 1))

	order := `{"sku":"honk-horn","qty":1}`
	eventually(t, time.Minute, "an order through the whole graph", func() string {
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/checkout", order); code != 201 {
			return "storefront->checkout->payments gave " + body
		}
		return ""
	})

	// An order built from a cart: checkout reads the cart, then charges its total.
	eventually(t, time.Minute, "an order built from a cart", func() string {
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/cart/e2e-co/items", order); code != 201 {
			return "add to cart: " + strconv.Itoa(code) + " " + body
		}
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/checkout", `{"cart":"e2e-co"}`); code != 201 || !strings.Contains(body, `"cart":"e2e-co"`) {
			return "checkout from cart: " + strconv.Itoa(code) + " " + body
		}
		return ""
	})

	// Payments goes dark: the symptom is at the front, the cause two hops away.
	if err := g.o.Chaos.FireManual(ctx, g.runID, "payments-down", ""); err != nil {
		t.Fatalf("fire payments-down: %v", err)
	}
	eventually(t, 2*time.Minute, "orders to bounce with 502", func() string {
		if code, _ := proxy(t, "honkart", "storefront", "POST", "/api/checkout", order); code != 502 {
			return "status " + strconv.Itoa(code)
		}
		return ""
	})
	eventually(t, time.Minute, "storefront and checkout stay Ready", func() string {
		if r := g.ready("honkart", "storefront", 2)(); r != "" {
			return r
		}
		return g.ready("honkart", "checkout", 1)()
	})
	g.scale("honkart", "payments", 1)
	eventually(t, 3*time.Minute, "orders to recover", func() string {
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/checkout", order); code != 201 {
			return body
		}
		return ""
	})

	// Search is poisoned: cart can no longer validate a line.
	if err := g.o.Chaos.FireManual(ctx, g.runID, "search-poison", ""); err != nil {
		t.Fatalf("fire search-poison: %v", err)
	}
	eventually(t, 3*time.Minute, "cart adds to bounce with 502", func() string {
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/cart/e2e/items", order); code != 502 {
			return "cart answers " + strconv.Itoa(code) + " " + body
		}
		return ""
	})
	var cm corev1.ConfigMap
	if err := g.k.Get(ctx, client.ObjectKey{Namespace: "honkart", Name: "search"}, &cm); err != nil {
		t.Fatal(err)
	}
	delete(cm.Data, "GOOSE_SABOTAGE")
	if err := g.k.Update(ctx, &cm); err != nil {
		t.Fatal(err)
	}
	var pods corev1.PodList
	_ = g.k.List(ctx, &pods, client.InNamespace("honkart"), client.MatchingLabels{"app": "search"})
	for i := range pods.Items {
		_ = g.k.Delete(ctx, &pods.Items[i])
	}
	eventually(t, 3*time.Minute, "cart adds to recover", func() string {
		if code, body := proxy(t, "honkart", "storefront", "POST", "/api/cart/e2e/items", order); code != 201 {
			return body
		}
		return ""
	})
}
