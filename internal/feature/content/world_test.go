package content

import (
	"os"
	"regexp"
	"strings"
	"testing"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

// pendingNamespaces are play-area namespaces whose company has not been wired
// yet; each company task removes its namespace here.
var pendingNamespaces = map[string]bool{}

// pendingCompanies mirrors pendingNamespaces for problem-catalog sizing.
var pendingCompanies = map[string]bool{}

func loadOfficial(t *testing.T) *pkgcontent.Bundle {
	t.Helper()
	b, err := pkgcontent.LoadFS(contentfs.Official, contentfs.Root)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// An incident that targets nothing no module stages would fail at run time
// when the goose draws it, so every target must exist somewhere.
func TestEveryIncidentTargetsStagedResource(t *testing.T) {
	b := loadOfficial(t)
	staged := map[string]bool{}
	for _, m := range b.Modules {
		for _, mf := range m.Staging.Manifests {
			staged[mf.Kind+"/"+mf.Namespace+"/"+mf.Name] = true
		}
	}
	needs := map[string]string{
		"scaleDown": "Deployment", "deletePod": "Deployment", "falseLog": "Deployment", "dnsTrouble": "Deployment",
		"badConfig": "ConfigMap", "leakSecret": "Secret", "overpermissiveRBAC": "Role",
	}
	for _, p := range b.ChaosPacks {
		for _, in := range p.Incidents {
			ns, name := in.Effect.Params["namespace"], in.Effect.Params["name"]
			if pendingNamespaces[ns] {
				continue
			}
			kind, ok := needs[in.Effect.Kind]
			if !ok {
				t.Errorf("%s/%s: effect kind %q unknown to this test", p.Slug, in.ID, in.Effect.Kind)
				continue
			}
			if !staged[kind+"/"+ns+"/"+name] {
				t.Errorf("%s/%s targets %s %s/%s, which no module stages", p.Slug, in.ID, kind, ns, name)
			}
		}
	}
}

func TestCompanyCatalogsSized(t *testing.T) {
	for _, c := range loadOfficial(t).Companies {
		if pendingCompanies[c.Slug] {
			continue
		}
		if n := len(c.ProblemCatalog); n < 8 || n > 12 {
			t.Errorf("%s has %d catalog problems, want 8-12", c.Slug, n)
		}
	}
}

// Every staged image must be an apps.yaml entry (the operator image aside).
func TestImagesHaveAppsYamlEntry(t *testing.T) {
	apps, err := appkit.LoadRegistry("../../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"goose-operator": true}
	for _, a := range apps {
		known[a.Name] = true
	}
	re := regexp.MustCompile(`ghcr\.io/ben-coeppicus/([a-z0-9-]+):`)
	for _, f := range []string{"modules"} {
		entries, _ := os.ReadDir("../../../content/official/" + f)
		for _, e := range entries {
			b, _ := os.ReadFile("../../../content/official/" + f + "/" + e.Name())
			for _, m := range re.FindAllStringSubmatch(string(b), -1) {
				if !known[m[1]] {
					t.Errorf("%s references image %s, which apps.yaml does not list", e.Name(), strings.TrimSpace(m[1]))
				}
			}
		}
	}
}

// consumers returns the staged Deployments in ns that envFrom the named ConfigMap.
func consumers(b *pkgcontent.Bundle, ns, cm string) []map[string]any {
	var out []map[string]any
	for _, m := range b.Modules {
		for _, mf := range m.Staging.Manifests {
			if mf.Kind != "Deployment" || mf.Namespace != ns {
				continue
			}
			tpl, _ := mf.Spec["template"].(map[string]any)
			pod, _ := tpl["spec"].(map[string]any)
			cs, _ := pod["containers"].([]any)
			for _, c := range cs {
				cm0, _ := c.(map[string]any)
				ef, _ := cm0["envFrom"].([]any)
				for _, e := range ef {
					ref, _ := e.(map[string]any)["configMapRef"].(map[string]any)
					if ref["name"] == cm {
						out = append(out, mf.Spec)
					}
				}
			}
		}
	}
	return out
}

// A badConfig incident only does something when a Deployment reads the
// ConfigMap it poisons.
func TestBadConfigTargetsAreReadByAStagedDeployment(t *testing.T) {
	b := loadOfficial(t)
	for _, p := range b.ChaosPacks {
		for _, in := range p.Incidents {
			if in.Effect.Kind != "badConfig" {
				continue
			}
			if len(consumers(b, in.Effect.Params["namespace"], in.Effect.Params["name"])) == 0 {
				t.Errorf("%s/%s poisons ConfigMap %s/%s, which no staged Deployment envFroms", p.Slug, in.ID, in.Effect.Params["namespace"], in.Effect.Params["name"])
			}
		}
	}
}

// These incidents promise an outage. A rolling update keeps the old pods
// serving behind a poisoned new one (maxUnavailable rounds to 0 at 1-3
// replicas), so the workload must be staged with Recreate for the promise to hold.
func TestOutageIncidentsTargetRecreateDeployments(t *testing.T) {
	b := loadOfficial(t)
	promised := map[string]bool{"search-poison": true, "dashboard-poison": true, "retail-config-poison": true, "media-config-poison": true, "tamper-portal-config": true}
	seen := 0
	for _, p := range b.ChaosPacks {
		for _, in := range p.Incidents {
			if !promised[in.ID] {
				continue
			}
			seen++
			for _, spec := range consumers(b, in.Effect.Params["namespace"], in.Effect.Params["name"]) {
				st, _ := spec["strategy"].(map[string]any)
				if st["type"] != "Recreate" {
					t.Errorf("%s targets %s/%s, which is not staged with strategy Recreate (a poisoned rollout would stall behind the old pods)", in.ID, in.Effect.Params["namespace"], in.Effect.Params["name"])
				}
			}
		}
	}
	if seen != len(promised) {
		t.Fatalf("found %d of %d promised incidents", seen, len(promised))
	}
}

// finance-ledger and logistics-api keep per-pod state (a ledger file, a
// shipment counter). Behind a Service with several replicas that state splits:
// balances and shipment ids would depend on which pod answered.
func TestPerPodStateAppsAreStagedAsASinglePod(t *testing.T) {
	b := loadOfficial(t)
	for _, m := range b.Modules {
		for _, mf := range m.Staging.Manifests {
			if mf.Kind != "Deployment" && mf.Kind != "StatefulSet" {
				continue
			}
			if mf.Name != "finance-ledger" && mf.Name != "logistics-api" {
				continue
			}
			if r, _ := mf.Spec["replicas"].(int); r != 1 {
				t.Errorf("%s/%s %s is staged with replicas %v: its state is per pod, so it must be a single pod", m.Slug, mf.Name, mf.Kind, mf.Spec["replicas"])
			}
		}
	}
}
