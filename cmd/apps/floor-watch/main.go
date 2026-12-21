// Command floor-watch (installed as `traffic`) is Featherworks' scheduled factory-floor traffic.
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
	args := append([]string{"--profile=featherworks"}, os.Args[1:]...)
	os.Exit(traffic.Run(ctx, args, os.Stdout))
}
