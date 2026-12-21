// Command scheduling is a St. Gander's Medical Center example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/scheduling"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("scheduling", scheduling.Version)
	scheduling.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
