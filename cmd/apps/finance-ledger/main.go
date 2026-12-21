// Command finance-ledger is a GaggleCorp example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/ledger"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("finance-ledger", ledger.Version)
	dir := os.Getenv("DATA_DIR")
	if dir == "" {
		dir = ledger.DefaultDir
	}
	ledger.Mount(app, dir)
	os.Exit(app.Main())
}
