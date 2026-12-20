package apiserver

import (
	"net/http/httptest"
	"testing"
)

func TestRedirectURLHonorsOnlyLoopbackRedirectURI(t *testing.T) {
	cases := map[string]string{
		"/x?redirect_uri=http://127.0.0.1:5555/oidc/callback": "http://127.0.0.1:5555/oidc/callback",
		"/x?redirect_uri=http://localhost:1/cb":               "http://localhost:1/cb",
		"/x?redirect_uri=https://evil.example/cb":             "http://op.test/api/v1/auth/oidc/callback",
		"/x?redirect_uri=http://evil.example/cb":              "http://op.test/api/v1/auth/oidc/callback",
		"/x?redirect_uri=http://127.0.0.1@evil.example/cb":    "http://op.test/api/v1/auth/oidc/callback",
		"/x": "http://op.test/api/v1/auth/oidc/callback",
	}
	for target, want := range cases {
		r := httptest.NewRequest("GET", target, nil)
		r.Host = "op.test"
		if got := redirectURL(r); got != want {
			t.Errorf("%s: got %q want %q", target, got, want)
		}
	}
}
