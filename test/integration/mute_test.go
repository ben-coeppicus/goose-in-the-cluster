package integration

import (
	"context"
	"encoding/json"
	"testing"
)

// TestMuteUnmuteHTTP exercises POST/DELETE /runs/{id}/mute through the API:
// host-only, 404 for unknown run/player, and the mute flag actually clears.
func TestMuteUnmuteHTTP(t *testing.T) {
	o := newOperator(t)
	ctx := context.Background()
	hostToken := o.token(t, "/api/v1/auth/host", map[string]string{"hostKey": "testhost"})
	if status, data := o.do(t, "PUT", "/api/v1/metrics/consent", hostToken, map[string]string{"choice": "yes"}); status != 200 {
		t.Fatalf("consent -> %d: %s", status, data)
	}
	playerToken := o.token(t, "/api/v1/auth/join", map[string]string{"code": "TESTJOIN", "displayName": "Tester"})
	_, meData := o.do(t, "GET", "/api/v1/players/me", playerToken, nil)
	var me struct {
		Id string `json:"id"`
	}
	_ = json.Unmarshal(meData, &me)

	status, data := o.do(t, "POST", "/api/v1/flocks", hostToken, map[string]any{"name": "F", "playerIds": []string{me.Id}})
	if status != 201 {
		t.Fatalf("create flock -> %d: %s", status, data)
	}
	var flock struct {
		Id string `json:"id"`
	}
	_ = json.Unmarshal(data, &flock)
	status, data = o.do(t, "POST", "/api/v1/runs", hostToken, map[string]any{"moduleSlug": "first-day-on-the-job", "flockId": flock.Id})
	if status != 201 {
		t.Fatalf("start run -> %d: %s", status, data)
	}
	var run struct {
		Id string `json:"id"`
	}
	_ = json.Unmarshal(data, &run)

	if status, _ := o.do(t, "POST", "/api/v1/runs/"+run.Id+"/mute", hostToken, map[string]any{"playerId": me.Id}); status != 204 {
		t.Fatalf("mute -> %d", status)
	}
	if p, _ := o.store.Q.GetPlayer(ctx, me.Id); p.Muted != 1 {
		t.Fatal("player should be muted")
	}

	path := "/api/v1/runs/" + run.Id + "/mute/" + me.Id
	if status, _ := o.do(t, "DELETE", path, playerToken, nil); status != 403 {
		t.Fatalf("player unmute -> %d, want 403", status)
	}
	if status, _ := o.do(t, "DELETE", "/api/v1/runs/NOPE/mute/"+me.Id, hostToken, nil); status != 404 {
		t.Fatalf("unknown run -> %d, want 404", status)
	}
	if status, _ := o.do(t, "DELETE", "/api/v1/runs/"+run.Id+"/mute/NOPE", hostToken, nil); status != 404 {
		t.Fatalf("unknown player -> %d, want 404", status)
	}
	if status, _ := o.do(t, "DELETE", path, hostToken, nil); status != 204 {
		t.Fatalf("host unmute -> %d, want 204", status)
	}
	p, _ := o.store.Q.GetPlayer(ctx, me.Id)
	if p.Muted != 0 || p.MuteUntil != nil {
		t.Fatalf("player still muted: %+v", p)
	}
}
