package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func (e *env) send(t *testing.T, method, path string, body any, out any) int {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, e.hs.URL+path, bytes.NewReader(b))
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestProfileDefaultsAndPatch(t *testing.T) {
	e := newEnv(t)
	var p api.LocalProfile
	e.get(t, "/api/v1/local/profile", &p)
	if p.Career.Rank != api.InternGoose || *p.Language != "en" {
		t.Fatalf("default: %+v", p)
	}
	if code := e.send(t, "PATCH", "/api/v1/local/profile", map[string]any{"displayName": "Honk", "language": "de"}, &p); code != 200 {
		t.Fatalf("patch %d", code)
	}
	if *p.DisplayName != "Honk" || *p.Language != "de" || p.CreatedAt == nil {
		t.Fatalf("patched: %+v", p)
	}
	// PUT is the spec'd method and behaves identically.
	e.send(t, "PUT", "/api/v1/local/profile", map[string]any{"displayName": "Honk2"}, &p)
	if *p.DisplayName != "Honk2" || *p.Language != "de" {
		t.Fatalf("put: %+v", p)
	}
}

func TestMergeProgressionIsIdempotentAndKeepsBest(t *testing.T) {
	p := defaultProfile()
	in := api.ProgressionExport{
		Career:        api.Career{Points: 50, Rank: api.Gosling, Unlocks: []string{"a"}},
		Badges:        []api.BadgeAward{{BadgeId: "b1"}},
		PersonalBests: []api.PersonalBest{{ModuleSlug: "m", Score: 70}},
	}
	mergeProgression(&p, in)
	mergeProgression(&p, in)
	in2 := api.ProgressionExport{
		Career:        api.Career{Points: 10, Rank: api.InternGoose, Unlocks: []string{"b"}},
		PersonalBests: []api.PersonalBest{{ModuleSlug: "m", Score: 60}, {ModuleSlug: "n", Score: 5}},
	}
	mergeProgression(&p, in2)
	if p.Career.Points != 50 || p.Career.Rank != api.Gosling || len(p.Career.Unlocks) != 2 ||
		len(p.Badges) != 1 || len(p.PersonalBests) != 2 || p.PersonalBests[0].Score != 70 {
		t.Fatalf("merged: %+v", p)
	}
}

func TestPeriodicMergeSurvivesWithoutSessionEnd(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	if err := e.srv.sessions.mergeSession(context.Background(), e.srv.sessions.active.client); err != nil {
		t.Fatal(err)
	}
	p, _ := e.srv.sessions.loadProfile(context.Background())
	if p.Career.Points != 40 {
		t.Fatalf("points %d", p.Career.Points)
	}
}

func TestCampaignAndRunSnapshotsPersistInLocalStore(t *testing.T) {
	e := newEnv(t)
	body := map[string]any{"mergeCampaignState": map[string]any{
		"exportedAt": "2026-01-01T00:00:00Z",
		"state": map[string]any{"campaignSlug": "capstone", "currentChapterId": "d1", "plotThreads": []string{},
			"scars": []any{}, "standings": map[string]any{}}}}
	var p api.LocalProfile
	if code := e.send(t, "PATCH", "/api/v1/local/profile", body, &p); code != 200 {
		t.Fatalf("status %d", code)
	}
	e.send(t, "PATCH", "/api/v1/local/profile", body, &p) // same campaign replaces, not duplicates
	if p.CampaignStates == nil || len(*p.CampaignStates) != 1 {
		t.Fatalf("campaign states: %+v", p.CampaignStates)
	}
}

func TestExportExcludesTokensAndDeleteClearsEverything(t *testing.T) {
	e := newEnv(t)
	e.join(t)
	e.send(t, "PATCH", "/api/v1/local/profile", map[string]any{"displayName": "Honk"}, nil)
	var raw string
	if code := e.get(t, "/api/v1/local/profile/export", &raw); code != 200 {
		t.Fatalf("export %d", code)
	}
	if strings.Contains(raw, "tok-1") || strings.Contains(strings.ToLower(raw), "token") {
		t.Fatalf("export leaked secrets: %s", raw)
	}
	var exp api.LocalProfileExport
	_ = json.Unmarshal([]byte(raw), &exp)
	if len(exp.Sessions) != 1 || *exp.Profile.DisplayName != "Honk" {
		t.Fatalf("export: %+v", exp)
	}

	var res api.DataDeletionResult
	if code := e.send(t, "DELETE", "/api/v1/local/profile", nil, &res); code != 200 || !res.Deleted {
		t.Fatalf("delete %d %+v", code, res)
	}
	if _, err := e.kc.Get(tokenKey(testSession)); err != keychain.ErrNotFound {
		t.Fatal("token must be deleted")
	}
	var list api.LocalSessionList
	e.get(t, "/api/v1/local/sessions", &list)
	var p api.LocalProfile
	e.get(t, "/api/v1/local/profile", &p)
	if len(list.Items) != 0 || p.DisplayName != nil && *p.DisplayName != "" {
		t.Fatalf("not cleared: %+v %+v", list, p)
	}
}
