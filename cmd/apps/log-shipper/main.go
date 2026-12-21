// Command log-shipper is GaggleCorp's per-cluster log shipper.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/logshipper"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("log-shipper", logshipper.Version)
	logshipper.Mount(app, os.Getenv("SINK_URL"))
	os.Exit(app.Main())
}
