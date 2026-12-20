package content

import (
	"context"
	"testing"
	"testing/fstest"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

const fixtureModule = `kind: Module
slug: test-module
title: Test Module
description: A test adventure.
companySlug: test-co
lengthBand: short
frames: [coop]
minPlayers: 1
maxPlayers: 5
difficulty: gentle
hardening: relaxed
clusterPaths: [byo, provisioned]
recommendedRoles: [intern]
concepts: [pods]
scoringWeights:
  speed: 0.2
  correctness: 0.3
  cost: 0.1
  style: 0.1
  learning: 0.2
  teamwork: 0.1
difficultyKnobs:
  conceptTier: 1
  chaosIntensity: 20
  timePressure: 10
  informationScarcity: 10
  coordinationComplexity: 10
beats:
  - id: intro
    title: Welcome
    kind: scripted
    body: Hello goose.
    speaker: honkbert
    trigger: {on: phase, phase: brief}
objectives:
  - id: fix-pod
    title: Fix the pod
    verb: fix
    verification: monitoring
    weight: 1.0
    concepts: [pods]
    check: {kind: podRunning, params: {namespace: play, name: hello}}
staging:
  namespaces: [play]
chaos:
  budget: 50
  regenPerMinute: 5
`

const fixtureRole = `kind: Role
id: intern
title: Intern Goose
rbacTemplate: goose-intern
character: intern-goose
abilities:
  - id: ask-honkbert
    kind: favor
    name: Ask Honkbert
    uses: 3
`

const fixtureBadge = `kind: Badge
id: pods
title: Pods
concept: Pods
domain: workloads
`

const fixtureCompany = `kind: Company
slug: test-co
name: Test Co
industry: testing
domain: workloads
difficultyOrder: 1
fiction: A test company.
`

func fixtureFS() fstest.MapFS {
	return fstest.MapFS{
		"module.yaml":  &fstest.MapFile{Data: []byte(fixtureModule)},
		"role.yaml":    &fstest.MapFile{Data: []byte(fixtureRole)},
		"badge.yaml":   &fstest.MapFile{Data: []byte(fixtureBadge)},
		"company.yaml": &fstest.MapFile{Data: []byte(fixtureCompany)},
	}
}

func TestLoadOfficialAndCatalog(t *testing.T) {
	st := testutil.NewStore(t)
	svc := New(st)
	ctx := context.Background()
	if err := svc.LoadOfficial(ctx, fixtureFS()); err != nil {
		t.Fatalf("load official: %v", err)
	}

	mods, err := svc.Modules(ctx, func(m module.Module) bool { return m.UnlockGate == "" })
	if err != nil || len(mods) != 1 {
		t.Fatalf("modules: %v len=%d", err, len(mods))
	}
	if mods[0].Slug != "test-module" || !mods[0].Unlocked {
		t.Fatalf("bad summary: %+v", mods[0])
	}

	m, err := svc.GetModule(ctx, "test-module", true)
	if err != nil {
		t.Fatalf("get module: %v", err)
	}
	if len(m.Objectives) != 1 || len(m.Beats) != 1 {
		t.Fatalf("projection lost data: %+v", m)
	}

	im, err := svc.InternalModule(ctx, "test-module")
	if err != nil {
		t.Fatalf("internal module: %v", err)
	}
	if im.Objectives[0].Check.Kind != "podRunning" {
		t.Fatalf("check spec lost: %+v", im.Objectives[0].Check)
	}

	roles, err := svc.Roles(ctx)
	if err != nil || len(roles) != 1 || roles[0].Id != "intern" {
		t.Fatalf("roles: %v %+v", err, roles)
	}
	badges, err := svc.Badges(ctx)
	if err != nil || len(badges) != 1 {
		t.Fatalf("badges: %v len=%d", err, len(badges))
	}
	companies, err := svc.Companies(ctx)
	if err != nil || len(companies) != 1 {
		t.Fatalf("companies: %v len=%d", err, len(companies))
	}

	// Missing module is a clean not-found.
	if _, err := svc.InternalModule(ctx, "nope"); err == nil {
		t.Fatal("expected not-found for missing module")
	}
}
