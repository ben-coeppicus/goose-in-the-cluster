package apps_test

import (
	"testing"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/billing"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/cart"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/checkout"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/factorydash"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/fleet"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/generator"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/hello"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/ingest"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/ledger"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/logistics"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/logshipper"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/mediastream"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/otaupdater"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/payments"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/portal"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/privacyaudit"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/reconcile"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/records"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/retailcore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/scheduling"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/search"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/storefront"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/tidy"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/traffic"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Each app compiles its version in as a constant; apps.yaml is the registry the
// images are published from. They must not drift apart.
func TestAppVersionConstantsMatchTheRegistry(t *testing.T) {
	reg, err := appkit.LoadRegistry("../../apps.yaml")
	if err != nil {
		t.Fatal(err)
	}
	compiled := map[string]string{
		"hello-goose": hello.Version, "checkout": checkout.Version, "storefront": storefront.Version,
		"nightly-tidy": tidy.Version, "fleet-registry": fleet.Version, "telemetry-ingest": ingest.Version,
		"telemetry-generator": generator.Version, "records-service": records.Version, "privacy-audit": privacyaudit.Version,
		"cart": cart.Version, "search": search.Version, "payments": payments.Version,
		"flash-sale":     traffic.Version,
		"floor-watch":    traffic.Version,
		"clinic-traffic": traffic.Version, "log-shipper": logshipper.Version, "nightly-reconcile": reconcile.Version, "division-traffic": traffic.Version, "retail-core": retailcore.Version, "logistics-api": logistics.Version, "finance-ledger": ledger.Version, "media-stream": mediastream.Version, "scheduling": scheduling.Version, "patient-portal": portal.Version, "billing": billing.Version,
		"factory-dashboard": factorydash.Version, "ota-updater": otaupdater.Version,
	}
	for _, a := range reg {
		got, ok := compiled[a.Name]
		if !ok {
			t.Errorf("apps.yaml lists %s but this test does not know its package", a.Name)
			continue
		}
		if got != a.Version {
			t.Errorf("%s: compiled version %s, apps.yaml says %s", a.Name, got, a.Version)
		}
		delete(compiled, a.Name)
	}
	for name := range compiled {
		t.Errorf("%s has a package but is not in apps.yaml", name)
	}
}
