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
var pendingNamespaces = map[string]bool{"featherworks": true, "stganders": true, "gagglecorp": true}

// pendingCompanies mirrors pendingNamespaces for problem-catalog sizing.
var pendingCompanies = map[string]bool{"featherworks": true, "st-ganders": true, "gagglecorp": true}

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
	// The GaggleCorp capstone pins images built in a later task; Tasks 12-13 remove these.
	for _, n := range []string{"retail-core", "logistics-api", "finance-ledger", "media-stream", "log-shipper", "nightly-reconcile"} {
		known[n] = true
	}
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
