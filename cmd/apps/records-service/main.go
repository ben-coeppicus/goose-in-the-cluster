// Command records-service is an example app of "The Audit" (St. Gander's Medical Center).
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/records"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("records-service", records.Version)
	records.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
