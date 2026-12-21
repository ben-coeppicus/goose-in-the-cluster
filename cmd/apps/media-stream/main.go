// Command media-stream is a GaggleCorp example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/mediastream"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("media-stream", mediastream.Version)
	mediastream.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
