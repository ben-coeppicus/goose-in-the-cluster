// Command patient-portal is a St. Gander's Medical Center example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/portal"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("patient-portal", portal.Version)
	portal.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
