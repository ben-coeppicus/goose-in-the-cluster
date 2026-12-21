package content

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	contentfs "github.com/ben-coeppicus/goose-in-the-cluster/content"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

var imageRef = regexp.MustCompile(`ghcr\.io/[A-Za-z0-9._/-]+:[A-Za-z0-9._-]+`)

// pendingStaging lists apps built and published before any module stages them.
// Each content task removes its apps from this set when it stages them.
var pendingStaging = map[string]bool{"scheduling": true, "patient-portal": true, "billing": true, "clinic-traffic": true}

// Every example-app image the modules reference lives under the project's
// ghcr namespace, and the apps we build are pinned at the versions in apps.yaml.
func TestAllImageRefsUseRegistryPrefixAndPinnedVersions(t *testing.T) {
	apps, err := appkit.LoadRegistry("../../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	version := map[string]string{}
	for _, a := range apps {
		version[a.Name] = a.Version
	}
	seen := map[string]bool{}
	err = fs.WalkDir(contentfs.Official, contentfs.Root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".yaml") {
			return err
		}
		b, err := fs.ReadFile(contentfs.Official, p)
		if err != nil {
			return err
		}
		for _, ref := range imageRef.FindAllString(string(b), -1) {
			if !strings.HasPrefix(ref, "ghcr.io/ben-coeppicus/") {
				t.Errorf("%s: %s is outside ghcr.io/ben-coeppicus/", p, ref)
			}
			name, ver, _ := strings.Cut(strings.TrimPrefix(ref, "ghcr.io/ben-coeppicus/"), ":")
			seen[name] = true
			if want, ok := version[name]; ok && want != ver {
				t.Errorf("%s: %s pinned at %s, apps.yaml says %s", p, name, ver, want)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range version {
		if !seen[name] && !pendingStaging[name] {
			t.Errorf("apps.yaml lists %s but no module references it", name)
		}
	}
}
