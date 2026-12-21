// Command logistics-api is a GaggleCorp example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/logistics"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("logistics-api", logistics.Version)
	logistics.Mount(app)
	os.Exit(app.Main())
}
