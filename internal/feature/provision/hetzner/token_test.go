package hetzner

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
)

func TestValidateToken(t *testing.T) {
	var gotAuth string
	status := http.StatusOK
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.WriteHeader(status)
	}))
	defer srv.Close()
	old := apiBase
	apiBase = srv.URL
	defer func() { apiBase = old }()

	if err := (Provider{}).ValidateToken(context.Background(), "abc"); err != nil || gotAuth != "Bearer abc" {
		t.Fatalf("ok case: %v auth=%q", err, gotAuth)
	}
	for _, code := range []int{401, 403} {
		status = code
		if err := (Provider{}).ValidateToken(context.Background(), "abc"); !errors.Is(err, engine.ErrTokenRejected) {
			t.Errorf("status %d: err = %v", code, err)
		}
	}
	status = 500
	if err := (Provider{}).ValidateToken(context.Background(), "abc"); err == nil || errors.Is(err, engine.ErrTokenRejected) {
		t.Errorf("500: err = %v (want non-rejection error)", err)
	}
	if engine.Guidance(Provider{}) == "" {
		t.Error("no guidance")
	}
}
