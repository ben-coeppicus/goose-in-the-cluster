package abilities

import (
	"context"
	"fmt"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/jsonx"
	api "github.com/ben-coeppicus/goose-in-the-cluster/pkg/api"
	"github.com/ben-coeppicus/goose-in-the-cluster/pkg/module"
)

// focus is the workload a shortcut is about: where the loudest live incident
// points, else where the first open objective's check looks.
type focus struct {
	Namespace, Kind, Name string
	Why                   string
}

func (f focus) target() string {
	kind := strings.ToLower(f.Kind)
	if kind == "" {
		kind = "deployment"
	}
	return kind + "/" + f.Name
}

// focusOf resolves the shortcut's subject from the live game, falling back to
// placeholders the player fills in when the table has no signal yet.
func (s *Service) focusOf(ctx context.Context, a *actor) focus {
	ns := ""
	if all := s.namespaces(ctx, a); len(all) > 0 {
		ns = all[0]
	}
	f := focus{Namespace: ns, Kind: "Deployment", Name: "<name>", Why: "no live signal yet: fill in the workload you are looking at"}
	for _, al := range s.activeAlerts(ctx, a) {
		if al.TargetRef == nil {
			continue
		}
		parts := strings.Split(*al.TargetRef, "/")
		if len(parts) == 3 {
			return focus{Namespace: parts[0], Kind: parts[1], Name: parts[2], Why: "the goose is working on " + al.Title}
		}
	}
	for _, o := range s.openObjectives(ctx, a) {
		var c module.Check
		if jsonx.Unmarshal(o.CheckSpec, &c) == nil && c.Params["name"] != "" {
			if c.Params["namespace"] != "" {
				f.Namespace = c.Params["namespace"]
			}
			f.Name, f.Why = c.Params["name"], "an open objective checks "+c.Params["name"]
			return f
		}
	}
	return f
}

func shortcut(title string, build func(f focus) (steps, cmds []string)) effect {
	return func(ctx context.Context, s *Service, a *actor, res *api.AbilityResult) error {
		f := s.focusOf(ctx, a)
		steps, cmds := build(f)
		setHelper(res, title, append([]string{"Focus: " + f.target() + " in " + f.Namespace + " (" + f.Why + ")."}, steps...), cmds)
		return nil
	}
}

func kubectl(f focus, format string, args ...any) string {
	return fmt.Sprintf("kubectl -n %s "+format, append([]any{f.Namespace}, args...)...)
}

var (
	shortcutRollback = shortcut("Rollback Helper", func(f focus) ([]string, []string) {
		return []string{"Look at the rollout history.", "Roll back to the last good revision.", "Watch the rollout finish."},
			[]string{kubectl(f, "rollout history %s", f.target()), kubectl(f, "rollout undo %s", f.target()), kubectl(f, "rollout status %s", f.target())}
	})
	shortcutStarter = shortcut("Starter Helper", func(f focus) ([]string, []string) {
		return []string{"See what is running.", "Describe the thing that looks wrong.", "Read its logs."},
			[]string{kubectl(f, "get pods"), kubectl(f, "describe %s", f.target()), kubectl(f, "logs %s --tail=50", f.target())}
	})
	shortcutDNS = shortcut("DNS Check", func(f focus) ([]string, []string) {
		return []string{"Check the service has endpoints.", "Resolve it from inside the cluster."},
			[]string{kubectl(f, "get endpoints %s", f.Name), kubectl(f, "run dnscheck --rm -it --image=busybox --restart=Never -- nslookup %s", f.Name)}
	})
	shortcutSignal = shortcut("Signal Filter", func(f focus) ([]string, []string) {
		return []string{"Cut the noise: only warnings, newest last.", "Then follow the workload's own logs."},
			[]string{kubectl(f, "get events --field-selector type=Warning --sort-by=.lastTimestamp"), kubectl(f, "logs %s --since=10m", f.target())}
	})
	shortcutGitOps = shortcut("GitOps Helper", func(f focus) ([]string, []string) {
		return []string{"Compare what is live with what the repo says.", "Re-apply the declared state."},
			[]string{kubectl(f, "get %s -o yaml", f.target()), "kubectl diff -f <manifest.yaml>", "kubectl apply -f <manifest.yaml>"}
	})
	shortcutTriage = shortcut("Triage Helper", func(f focus) ([]string, []string) {
		return []string{"Find what is not healthy.", "Read the events.", "Check the restart story."},
			[]string{kubectl(f, "get pods"), kubectl(f, "get events --sort-by=.lastTimestamp"), kubectl(f, "describe %s", f.target())}
	})
)
