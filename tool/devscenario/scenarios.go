package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Scenario names a known game situation for the UI.
type Scenario string

const (
	Lobby     Scenario = "lobby"
	MidRun    Scenario = "mid-run"
	Incident  Scenario = "incident"
	Gathering Scenario = "gathering"
	Debrief   Scenario = "debrief"
)

// Scenarios lists every scenario, in the order the docs present them.
func Scenarios() []Scenario { return []Scenario{Lobby, MidRun, Incident, Gathering, Debrief} }

const (
	// playerPrefix marks every player the tool creates (never a real player's name).
	playerPrefix = "dev-"
	module       = "first-day-on-the-job"
	// incidentID is a harmless workload-mischief incident the module's chaos
	// pack always carries (content/official/chaos/workload-mischief.yaml).
	incidentID = "delete-a-pod"
)

type idItem struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	ActiveRunID string `json:"activeRunId"`
}

// idList decodes both list shapes the operator uses: {"items":[...]} and a
// bare array.
type idList struct{ Items []idItem }

func (l *idList) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '[' {
		return json.Unmarshal(b, &l.Items)
	}
	var w struct {
		Items []idItem `json:"items"`
	}
	if err := json.Unmarshal(b, &w); err != nil {
		return err
	}
	l.Items = w.Items
	return nil
}

// SessionCode returns the session's join code (read as host).
func SessionCode(ctx context.Context, c *Client) (string, error) {
	var s struct {
		JoinCode string `json:"joinCode"`
	}
	if _, err := c.hostDo(ctx, "GET", "/session", nil, &s); err != nil {
		return "", err
	}
	if s.JoinCode == "" {
		return "", fmt.Errorf("the session reports no join code")
	}
	return s.JoinCode, nil
}

// Token mints a long-lived, read-only view token for the stage.
func Token(ctx context.Context, c *Client) (string, error) {
	var tr struct {
		Token string `json:"token"`
	}
	exp := time.Now().UTC().AddDate(1, 0, 0)
	body := map[string]any{"principal": "view", "label": "dev stage", "expiresAt": exp}
	if _, err := c.hostDo(ctx, "POST", "/auth/tokens", body, &tr); err != nil {
		return "", err
	}
	return tr.Token, nil
}

// Seed puts the game into scenario s. The operator must be clean (see
// requireCleanSlate).
func Seed(ctx context.Context, c *Client, s Scenario) error {
	known := false
	for _, k := range Scenarios() {
		known = known || k == s
	}
	if !known {
		names := make([]string, 0, len(Scenarios()))
		for _, k := range Scenarios() {
			names = append(names, string(k))
		}
		return fmt.Errorf("unknown scenario %q (valid: %s)", s, strings.Join(names, ", "))
	}
	if err := requireCleanSlate(ctx, c); err != nil {
		return err
	}
	// Consent is forced before play (FR-52); dev never reports metrics.
	if _, err := c.hostDo(ctx, "PUT", "/metrics/consent", map[string]string{"choice": "no"}, nil); err != nil {
		return err
	}
	code, err := SessionCode(ctx, c)
	if err != nil {
		return err
	}
	switch s {
	case Lobby:
		var ids []string
		if ids, err = joinPlayers(ctx, c, code, 3); err == nil {
			_, err = createFlock(ctx, c, "Dev flock", ids)
		}
	case MidRun:
		_, err = midRun(ctx, c, code, 6)
	case Incident:
		var runID string
		if runID, err = midRun(ctx, c, code, 6); err == nil {
			err = fireIncident(ctx, c, runID)
		}
	case Gathering:
		err = gathering(ctx, c, code, 32, 4)
	case Debrief:
		var runID string
		if runID, err = midRun(ctx, c, code, 6); err == nil {
			_, err = c.hostDo(ctx, "POST", "/runs/"+runID+"/advance", map[string]any{"toPhase": "debrief"}, nil)
		}
	}
	return err
}

// requireCleanSlate refuses to seed over an earlier scenario. Runs, run seats
// and scores are permanent history in the operator (a played-in player cannot be
// deleted, and ending a run ends the session), so a scenario is always seeded
// into a freshly reset operator — `task dev:scenario` does the reset.
func requireCleanSlate(ctx context.Context, c *Client) error {
	var runs, flocks idList
	if _, err := c.hostDo(ctx, "GET", "/runs", nil, &runs); err != nil {
		return err
	}
	if _, err := c.hostDo(ctx, "GET", "/flocks", nil, &flocks); err != nil {
		return err
	}
	if len(runs.Items) > 0 || len(flocks.Items) > 0 {
		return fmt.Errorf("the operator already has %d run(s) and %d flock(s): scenarios are seeded into a clean operator — use `task dev:scenario NAME=...` (or `task dev:reset`)", len(runs.Items), len(flocks.Items))
	}
	return nil
}

// joinPlayers seats n dev- players through the public join endpoint and
// returns their ids.
func joinPlayers(ctx context.Context, c *Client, code string, n int) ([]string, error) {
	ids := make([]string, 0, n)
	for i := 1; i <= n; i++ {
		var tr struct {
			Token  string `json:"token"`
			Player struct {
				ID string `json:"id"`
			} `json:"player"`
		}
		name := fmt.Sprintf("%s%02d", playerPrefix, i)
		if _, err := c.do(ctx, "POST", "/auth/join", "", map[string]string{"code": code, "displayName": name}, &tr); err != nil {
			return nil, err
		}
		ids = append(ids, tr.Player.ID)
	}
	return ids, nil
}

func createFlock(ctx context.Context, c *Client, name string, playerIDs []string) (string, error) {
	var f struct {
		ID string `json:"id"`
	}
	if _, err := c.hostDo(ctx, "POST", "/flocks", map[string]any{"name": name, "playerIds": playerIDs}, &f); err != nil {
		return "", err
	}
	return f.ID, nil
}

func startRun(ctx context.Context, c *Client, flockID string) (string, error) {
	var r struct {
		ID string `json:"id"`
	}
	if _, err := c.hostDo(ctx, "POST", "/runs", map[string]any{"moduleSlug": module, "flockId": flockID}, &r); err != nil {
		return "", err
	}
	return r.ID, nil
}

// midRun seats n players in one flock and starts the cold-open run.
func midRun(ctx context.Context, c *Client, code string, n int) (string, error) {
	ids, err := joinPlayers(ctx, c, code, n)
	if err != nil {
		return "", err
	}
	flock, err := createFlock(ctx, c, "Dev flock", ids)
	if err != nil {
		return "", err
	}
	return startRun(ctx, c, flock)
}

func fireIncident(ctx context.Context, c *Client, runID string) error {
	_, err := c.hostDo(ctx, "POST", "/runs/"+runID+"/chaos/incidents", map[string]string{"incidentId": incidentID}, nil)
	return err
}

// gathering seats n players across `flocks` flocks and runs the module for the
// first flock only (every run stages the same namespaces, so one is what a
// small cluster holds).
func gathering(ctx context.Context, c *Client, code string, n, flocks int) error {
	ids, err := joinPlayers(ctx, c, code, n)
	if err != nil {
		return err
	}
	per := (n + flocks - 1) / flocks
	for i := 0; i < flocks; i++ {
		lo, hi := i*per, (i+1)*per
		if hi > len(ids) {
			hi = len(ids)
		}
		flock, err := createFlock(ctx, c, fmt.Sprintf("Flock %d", i+1), ids[lo:hi])
		if err != nil {
			return err
		}
		if i == 0 {
			if _, err := startRun(ctx, c, flock); err != nil {
				return err
			}
		}
	}
	return nil
}
