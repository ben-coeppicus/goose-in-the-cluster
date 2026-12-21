package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
)

func TestRunStartRequestMapsOptions(t *testing.T) {
	r := runStartRequest(RunStartOptions{
		Module: "first-day-on-the-job", Flock: "f1", Campaign: "gagglecorp", Chapter: "c1",
		Scoring: "classic", Skin: "night", Hardening: "hardened",
		ChaosPacks: []string{"workload-mischief"}, Solo: true,
	})
	if r.ModuleSlug != "first-day-on-the-job" || *r.FlockId != "f1" || *r.CampaignSlug != "gagglecorp" ||
		*r.ChapterId != "c1" || *r.ScoringVariant != "classic" || *r.Skin != "night" ||
		*r.Hardening != api.HardeningLevel("hardened") || !*r.Solo ||
		len(*r.ChaosPacks) != 1 || (*r.ChaosPacks)[0] != "workload-mischief" {
		t.Fatalf("unexpected request: %+v", r)
	}
	empty := runStartRequest(RunStartOptions{Module: "m"})
	if empty.FlockId != nil || empty.CampaignSlug != nil || empty.ChapterId != nil || empty.ScoringVariant != nil ||
		empty.Skin != nil || empty.Hardening != nil || empty.Solo != nil || empty.ChaosPacks != nil {
		t.Fatalf("empty options must leave every optional field nil: %+v", empty)
	}
}

func TestOptionsWithNeverPrompts(t *testing.T) {
	var f deployFlags
	cfg := &config.Config{Session: config.SessionConfig{Name: "n", Language: "en", RulesMode: "coop", AllowSpectators: true}}
	_, err := f.optionsWith(cfg, "v1", nil, func(string) bool { return false })
	if err == nil || !strings.Contains(err.Error(), "FR-52") {
		t.Fatalf("a missing metrics choice must fail with FR-52, got %v", err)
	}
	no := false
	o, err := f.optionsWith(cfg, "v1", &no, func(string) bool { return false })
	if err != nil || o.MetricsChoice == nil || *o.MetricsChoice || o.Version != "v1" || o.SessionName != "n" {
		t.Fatalf("got %+v, %v", o, err)
	}
}

func TestProvisionConfirmedSkipsPrompt(t *testing.T) {
	fp := &fakeProv{job: api.ProvisionJob{Id: "job1", State: api.JobStateSucceeded}}
	var out bytes.Buffer
	job, err := provisionConfirmed(context.Background(), &deps{prov: fp}, provisionFlags{provider: "hetzner", nodes: 3}, "tok", &out)
	if err != nil || job.Id != "job1" || fp.provision != 1 {
		t.Fatalf("job=%+v provision=%d err=%v", job, fp.provision, err)
	}
}
