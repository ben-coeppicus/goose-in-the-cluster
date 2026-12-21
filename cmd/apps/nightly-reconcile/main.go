// Command nightly-reconcile (installed as `reconcile`) is GaggleCorp's 2am ledger CronJob.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/reconcile"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(reconcile.Run(ctx, os.Args[1:], os.Stdout))
}
