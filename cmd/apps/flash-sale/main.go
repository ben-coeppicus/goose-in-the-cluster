// Command flash-sale (installed as `traffic`) is Honkart's scheduled flash-sale traffic generator.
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
	args := append([]string{"--profile=honkart-flash"}, os.Args[1:]...)
	os.Exit(traffic.Run(ctx, args, os.Stdout))
}
