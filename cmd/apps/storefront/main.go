// Command storefront is Honkart's frontend.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/storefront"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	url := os.Getenv("CHECKOUT_URL")
	if url == "" {
		url = "http://checkout.honkart.svc.cluster.local"
	}
	app := appkit.New("storefront", storefront.Version)
	storefront.Mount(app, url, app.MustDeps())
	os.Exit(app.Main())
}
