package daemon

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// The daemon serves the embedded goose-player site at / (a placeholder page
// until `task embed` bundles the built web app).
func TestDaemonServesPlayerSite(t *testing.T) {
	e := newEnv(t)
	resp, err := http.Get(e.hs.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK || !strings.Contains(strings.ToLower(string(body)), "<html") {
		t.Fatalf("status %d body %.80q", resp.StatusCode, body)
	}
}
