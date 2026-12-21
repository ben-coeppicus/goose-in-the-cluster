// Command cart is a Honkart example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/cart"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("cart", cart.Version)
	cart.Mount(app, app.MustDeps())
	os.Exit(app.Main())
}
