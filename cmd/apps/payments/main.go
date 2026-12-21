// Command payments is a Honkart example app.
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/payments"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	app := appkit.New("payments", payments.Version)
	payments.Mount(app)
	os.Exit(app.Main())
}
