// Command checkout is Honkart's checkout service.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/checkout"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("checkout", checkout.Version)
	checkout.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
