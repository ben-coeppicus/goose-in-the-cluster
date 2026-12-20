package opclient

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestBearerAndErrorMapping(t *testing.T) {
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(401)
			fmt.Fprint(w, `{"code":"unauthorized","message":"nope"}`)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"token":"n","principal":"player"}`)
	}))
	defer hs.Close()

	bad, _ := NewClient(hs.URL, StaticToken("x"))
	_, err := bad.Refresh(context.Background())
	if !IsUnauthorized(err) {
		t.Fatalf("want 401 mapped, got %v", err)
	}
	if e := err.(*Error); e.Code != "unauthorized" || e.Message != "nope" {
		t.Fatalf("envelope not mapped: %+v", e)
	}
	good, _ := NewClient(hs.URL, StaticToken("tok"))
	tr, err := good.Refresh(context.Background())
	if err != nil || tr.Token != "n" {
		t.Fatalf("refresh: %v %+v", err, tr)
	}
	dead, _ := NewClient("http://127.0.0.1:1", nil)
	if _, err := dead.Join(context.Background(), api.JoinRequest{Code: "x"}); !IsTransport(err) {
		t.Fatalf("want transport error, got %v", err)
	}
}

func TestSubscribeResumesWithLastEventID(t *testing.T) {
	var mu sync.Mutex
	var seen []string
	conn := 0
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		conn++
		n := conn
		seen = append(seen, r.Header.Get("Last-Event-ID"))
		mu.Unlock()
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		if n == 1 {
			fmt.Fprint(w, ": hi\n\nid: 01\nevent: story.beat\ndata: {\"a\":1}\n\nid: 02\nevent: x\ndata: {}\n\n")
			return // drop the connection
		}
		fmt.Fprint(w, "id: 03\nevent: session.ended\ndata: {\"b\":2}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
	}))
	defer hs.Close()

	c, _ := NewClient(hs.URL, StaticToken("t"))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var got []Message
	var states []ConnState
	done := make(chan error, 1)
	go func() {
		done <- c.SubscribeEvents(ctx, "00", func(m Message) {
			mu.Lock()
			got = append(got, m)
			n := len(got)
			mu.Unlock()
			if n == 3 {
				cancel()
			}
		}, WithBackoff(5*time.Millisecond, 20*time.Millisecond), WithStateHook(func(s ConnState) {
			mu.Lock()
			states = append(states, s)
			mu.Unlock()
		}))
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout")
	}
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 3 || got[0].Event != "story.beat" || string(got[0].Data) != `{"a":1}` || got[2].ID != "03" {
		t.Fatalf("messages: %+v", got)
	}
	if seen[0] != "00" || seen[1] != "02" {
		t.Fatalf("Last-Event-ID resume wrong: %v", seen)
	}
	if len(states) < 3 || states[1] != StateReconnecting {
		t.Fatalf("states: %v", states)
	}
}

func TestSubscribeTerminalOn401(t *testing.T) {
	hs := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(401)
		fmt.Fprint(w, `{"code":"unauthorized","message":"expired"}`)
	}))
	defer hs.Close()
	c, _ := NewClient(hs.URL, StaticToken("t"))
	err := c.SubscribeEvents(context.Background(), "", func(Message) {})
	if !IsUnauthorized(err) {
		t.Fatalf("want terminal 401, got %v", err)
	}
}
