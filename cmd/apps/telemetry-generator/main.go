// Command telemetry-generator (installed as `generate`) is Featherworks' scheduled telemetry source.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/generator"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(generator.Run(ctx, os.Args[1:], os.Stdout))
}
