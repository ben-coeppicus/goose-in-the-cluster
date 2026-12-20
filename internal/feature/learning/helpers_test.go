package learning

import (
	"context"
	"testing"
	"time"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/ids"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/store/storegen"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/testutil"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

func newSvc(t *testing.T) (*Service, *store.Store, context.Context) {
	t.Helper()
	st := testutil.NewStore(t)
	bus := testutil.NewBus(st)
	cs := content.New(st)
	ctx := context.Background()
	if _, err := st.Q.CreateContentSource(ctx, storegen.CreateContentSourceParams{
		ID: content.OfficialSourceID, RepoUrl: "embedded:official", Kind: "official", State: "synced",
	}); err != nil {
		t.Fatalf("create source: %v", err)
	}
	b := &pkgcontent.Bundle{
		Modules: []module.Module{{
			Slug: "m", Title: "M", LengthBand: "short",
			Frames: []string{"coop"}, Difficulty: "gentle", Hardening: "relaxed",
			ClusterPaths: []string{"byo"}, ScoringWeights: module.ScoringWeights{Correctness: 1},
			Beats:      []module.Beat{{ID: "b", Title: "B", Kind: "scripted", Trigger: module.Trigger{On: "phase", Phase: "brief"}}},
			Objectives: []module.Objective{{ID: "o", Title: "O", Verb: "fix", Verification: "monitoring", Weight: 1}},
			Quizzes: []module.Quiz{{
				Phase: "post",
				Questions: []module.Question{
					{ID: "q1", Question: "What watches the cluster?", CorrectOptionID: "a", Concept: "observability",
						Options: []module.Option{{ID: "a", Label: "Monitoring"}, {ID: "b", Label: "Luck"}}},
					{ID: "q2", Question: "What connects pods?", CorrectOptionID: "b", Concept: "networking",
						Options: []module.Option{{ID: "a", Label: "String"}, {ID: "b", Label: "Networking"}}},
				},
			}},
		}},
		Badges: []pkgcontent.Badge{
			{ID: "badge-obs", Title: "Observer", Concept: "observability", Domain: "workloads"},
			{ID: "badge-net", Title: "Networker", Concept: "networking", Domain: "networking"},
		},
	}
	if err := cs.LoadBundle(ctx, content.OfficialSourceID, b); err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	return New(st, bus, cs), st, ctx
}

func seedFlock(t *testing.T, st *store.Store, ctx context.Context, name string) storegen.Flock {
	t.Helper()
	f, err := st.Q.CreateFlock(ctx, storegen.CreateFlockParams{
		ID: ids.New(), Name: name, HomeNamespaces: "[]", CreatedAt: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("flock: %v", err)
	}
	return f
}

func seedPlayer(t *testing.T, st *store.Store, ctx context.Context, name, flockID string) storegen.Player {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339)
	var fp *string
	if flockID != "" {
		fp = &flockID
	}
	p, err := st.Q.CreatePlayer(ctx, storegen.CreatePlayerParams{
		ID: ids.New(), DisplayName: name, Role: "sre", FlockID: fp, Language: "en", JoinedAt: now, LastSeenAt: now,
	})
	if err != nil {
		t.Fatalf("player: %v", err)
	}
	return p
}

func seedRun(t *testing.T, st *store.Store, ctx context.Context, flockID string) storegen.Run {
	t.Helper()
	r, err := st.Q.CreateRun(ctx, storegen.CreateRunParams{
		ID: ids.New(), FlockID: flockID, ModuleSlug: "m", ModuleTitle: "M",
		Frame: "coop", Phase: "adventure", StartedAt: time.Now().UTC().Format(time.RFC3339),
		Settings: "{}", Chaos: "{}", DirectorState: "{}", NarratorMood: "calm",
		Modifiers: "{}", ChaosPacks: "[]", StoryCursor: "{}",
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	return r
}
