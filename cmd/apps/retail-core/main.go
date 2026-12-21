// Command retail-core is a GaggleCorp example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/retailcore"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("retail-core", retailcore.Version)
	retailcore.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
