// Command ota-updater (installed as `ota`) is Featherworks' firmware rollout Job.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/otaupdater"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(otaupdater.Run(ctx, os.Args[1:], os.Stdout))
}
