// goose is the player-side entry point to GOOSE — In the Cluster (FR-1).
package main

import (
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		os.Exit(1)
	}
}
