// Command nightly-tidy (installed as `tidy`) is the 2am CronJob of "The Night Outage".
package main

import (
	"context"
	"fmt"
	"os"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/apps/tidy"
)

func main() {
	cfg, err := rest.InClusterConfig()
	if err != nil {
		_, _ = fmt.Fprintf(os.Stdout, `{"level":"ERROR","app":"nightly-tidy","msg":"not running in a cluster","err":%q}`+"\n", err.Error())
		os.Exit(1)
	}
	cs, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stdout, `{"level":"ERROR","app":"nightly-tidy","msg":"cannot build client","err":%q}`+"\n", err.Error())
		os.Exit(1)
	}
	os.Exit(tidy.Run(context.Background(), os.Args[1:], cs, os.Stdout))
}
