// Command clinic-traffic (installed as `traffic`) is St. Gander's scheduled records and appointments traffic.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/traffic"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	// The profile is a default; an explicit --profile later in the args wins.
	args := append([]string{"--profile=st-ganders"}, os.Args[1:]...)
	os.Exit(traffic.Run(ctx, args, os.Stdout))
}
