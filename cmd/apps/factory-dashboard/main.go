// Command factory-dashboard is Featherworks' manufacturing-floor dashboard.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/factorydash"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("factory-dashboard", factorydash.Version)
	factorydash.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
