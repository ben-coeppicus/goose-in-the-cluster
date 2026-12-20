// Command fleet-registry is a Featherworks example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/fleet"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("fleet-registry", fleet.Version)
	fleet.Mount(app)
	os.Exit(app.Main())
}
