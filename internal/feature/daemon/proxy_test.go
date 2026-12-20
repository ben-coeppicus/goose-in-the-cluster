package daemon

import (
	"bufio"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestProxyWithoutSessionIs503Envelope(t *testing.T) {
	e := newEnv(t)
	var body string
	if code := e.get(t, "/api/v1/echo", &body); code != 503 {
		t.Fatalf("status %d", code)
	}
	var env api.Error
	if err := json.Unmarshal([]byte(body), &env); err != nil || env.Code != "no-session" {
		t.Fatalf("envelope: %s", body)
	}
}

func TestProxyInjectsKeychainToken(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	var got string
	if code := e.get(t, "/api/v1/echo", &got); code != 200 || got != "Bearer tok-1" {
		t.Fatalf("code=%d auth=%q", code, got)
	}
	// A client-supplied Authorization header is never forwarded.
	req, _ := http.NewRequest("GET", e.hs.URL+"/api/v1/echo", nil)
	req.Header.Set("Authorization", "Bearer evil")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	buf := make([]byte, 64)
	n, _ := resp.Body.Read(buf)
	if string(buf[:n]) != "Bearer tok-1" {
		t.Fatalf("client auth leaked: %q", buf[:n])
	}
}

func TestProxyFollowsRefreshedToken(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	if _, err := e.srv.Sessions().RefreshToken(t.Context()); err != nil {
		t.Fatal(err)
	}
	var got string
	e.get(t, "/api/v1/echo", &got)
	if got != "Bearer tok-2" {
		t.Fatalf("auth=%q", got)
	}
}

func TestUnknownLocalPathNotProxied(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	if code := e.get(t, "/api/v1/local/echo", nil); code != 404 {
		t.Fatalf("status %d", code)
	}
}

func TestProxyStreamsSSEWithoutBuffering(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	resp, err := http.Get(e.hs.URL + "/api/v1/events")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	// The operator serves two /events streams (daemon live + this proxied
	// one); both receive frames from the shared channel, so send a few.
	go func() {
		for range 4 {
			e.op.events <- "id: 01C\nevent: story.beat\ndata: {\"x\":1}\n\n"
			time.Sleep(20 * time.Millisecond)
		}
	}()
	got := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			if sc.Text() == "event: story.beat" {
				got <- sc.Text()
				return
			}
		}
	}()
	select {
	case <-got:
	case <-time.After(3 * time.Second):
		t.Fatal("SSE frame was not streamed through the proxy")
	}
}
