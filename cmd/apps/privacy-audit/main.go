// Command privacy-audit is an example app of "The Audit" (St. Gander's Medical Center).
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/privacyaudit"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("privacy-audit", privacyaudit.Version)
	privacyaudit.Mount(app)
	os.Exit(app.Main())
}
