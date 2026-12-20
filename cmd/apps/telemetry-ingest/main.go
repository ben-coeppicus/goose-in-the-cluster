// Command telemetry-ingest is a Featherworks example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/ingest"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("telemetry-ingest", ingest.Version)
	ingest.Mount(app)
	os.Exit(app.Main())
}
