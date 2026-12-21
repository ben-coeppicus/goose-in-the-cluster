// Command division-traffic (installed as `traffic`) is GaggleCorp's scheduled division traffic.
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
	args := append([]string{"--profile=gagglecorp"}, os.Args[1:]...)
	os.Exit(traffic.Run(ctx, args, os.Stdout))
}
