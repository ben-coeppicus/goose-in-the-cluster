// Command billing is a St. Gander's Medical Center example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/billing"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("billing", billing.Version)
	billing.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
