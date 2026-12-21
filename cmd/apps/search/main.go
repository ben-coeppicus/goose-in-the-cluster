// Command search is a Honkart example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/search"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("search", search.Version)
	search.Mount(app)
	os.Exit(app.Main())
}
