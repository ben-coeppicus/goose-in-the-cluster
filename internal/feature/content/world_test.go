package content

import (
	"net/url"
	"os"
	"regexp"
	"strings"
	"testing"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
	pkgcontent "github.com/ben-coeppicus/goose-in-the-cluster/pkg/content"
)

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

// The org chart is part of the world: every app a company stages names its
// owner, and the owner is somebody in that company's cast.
func TestStagedAppsNameAnOwnerFromTheCast(t *testing.T) {
	b := loadOfficial(t)
	cast := map[string]map[string]bool{}
	for _, c := range b.Companies {
		cast[c.Slug] = map[string]bool{}
		for _, m := range c.Cast {
			cast[c.Slug][m.ID] = true
		}
	}
	// the apps each company owns, by the module that stages them
	apps := map[string][]string{
		"the-night-outage":    {"storefront", "checkout", "payments", "cart", "search"},
		"fleet-fever":         {"telemetry-ingest", "fleet-registry", "factory-dashboard"},
		"the-audit":           {"records-service", "scheduling", "billing", "patient-portal"},
		"gagglecorp-capstone": {"retail-core", "logistics-api", "media-stream", "finance-ledger"},
	}
	for _, m := range b.Modules {
		want, ok := apps[m.Slug]
		if !ok {
			continue
		}
		for _, name := range want {
			found := false
			for _, mf := range m.Staging.Manifests {
				if mf.Name != name || (mf.Kind != "Deployment" && mf.Kind != "StatefulSet") {
					continue
				}
				found = true
				tpl, _ := mf.Spec["template"].(map[string]any)
				meta, _ := tpl["metadata"].(map[string]any)
				labels, _ := meta["labels"].(map[string]any)
				owner, _ := labels["owner"].(string)
				if owner == "" {
					t.Errorf("%s/%s has no owner label", m.Slug, name)
				} else if !cast[m.CompanySlug][owner] {
					t.Errorf("%s/%s is owned by %q, who is not in %s's cast", m.Slug, name, owner, m.CompanySlug)
				}
			}
			if !found {
				t.Errorf("%s does not stage %s", m.Slug, name)
			}
		}
	}
}

// A dependency URL that names a Service nobody stages fails silently at run
// time (502 forever), so every staged GOOSE_DEPS / GOOSE_LOG_SHIPPER target
// must be a Service the same module stages, in that namespace.
func TestStagedDependencyURLsNameStagedServices(t *testing.T) {
	b := loadOfficial(t)
	for _, m := range b.Modules {
		services := map[string]bool{}
		for _, mf := range m.Staging.Manifests {
			if mf.Kind == "Service" {
				services[mf.Namespace+"/"+mf.Name] = true
			}
		}
		check := func(who, raw string) {
			u, err := url.Parse(strings.TrimSpace(raw))
			if err != nil || u.Hostname() == "" {
				t.Errorf("%s/%s: %q is not a URL", m.Slug, who, raw)
				return
			}
			parts := strings.Split(u.Hostname(), ".")
			if len(parts) < 3 || parts[2] != "svc" {
				t.Errorf("%s/%s: %q is not <service>.<namespace>.svc[...]", m.Slug, who, raw)
				return
			}
			if !services[parts[1]+"/"+parts[0]] {
				t.Errorf("%s/%s points at Service %s/%s, which the module does not stage", m.Slug, who, parts[1], parts[0])
			}
		}
		for _, mf := range m.Staging.Manifests {
			if mf.Kind != "Deployment" && mf.Kind != "StatefulSet" && mf.Kind != "DaemonSet" {
				continue
			}
			tpl, _ := mf.Spec["template"].(map[string]any)
			pod, _ := tpl["spec"].(map[string]any)
			cs, _ := pod["containers"].([]any)
			for _, c := range cs {
				env, _ := c.(map[string]any)["env"].([]any)
				for _, e := range env {
					ev, _ := e.(map[string]any)
					val, _ := ev["value"].(string)
					switch ev["name"] {
					case "GOOSE_LOG_SHIPPER":
						check(mf.Name, val)
					case "GOOSE_DEPS":
						for _, pair := range strings.Split(val, ",") {
							if _, raw, ok := strings.Cut(pair, "="); ok {
								check(mf.Name, raw)
							}
						}
					}
				}
			}
		}
	}
}
