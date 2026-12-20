// Package tidy is nightly-tidy: the 2am CronJob of "The Night Outage". In
// aggressive mode it really does tidy by taking things away — it deletes the
// target's pods through the in-cluster API. Staging gives it no RBAC, so the
// default outcome is an honest Forbidden in the job's logs; the rogue form is
// the one with permissions (or a chaos-driven outage that matches its schedule).
package tidy

import (
	"context"
	"flag"
	"io"
	"log/slog"
	"os"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.2.0"

// Run executes one tidy pass and returns the process exit code.
func Run(ctx context.Context, args []string, cs kubernetes.Interface, out io.Writer) int {
	log := slog.New(slog.NewJSONHandler(out, nil)).With("app", "nightly-tidy")
	fs := flag.NewFlagSet("tidy", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	target := fs.String("target", env("TIDY_TARGET", ""), "app label of the workload to tidy")
	mode := fs.String("mode", env("TIDY_MODE", "gentle"), "gentle|aggressive")
	if err := fs.Parse(args); err != nil || *target == "" {
		log.Error("usage: tidy --target=<app> [--mode=gentle|aggressive]")
		return 2
	}
	ns := env("TIDY_NAMESPACE", "honkart")
	log.Info("tidy starting", "target", *target, "mode", *mode, "namespace", ns)
	if *mode != "aggressive" {
		log.Info("gentle mode: nothing removed")
		return 0
	}
	sel := "app=" + *target
	pods, err := cs.CoreV1().Pods(ns).List(ctx, metav1.ListOptions{LabelSelector: sel})
	if err != nil {
		log.Error("cannot list pods (forbidden or unreachable)", "err", err.Error(), "selector", sel)
		return 1
	}
	for _, p := range pods.Items {
		if err := cs.CoreV1().Pods(ns).Delete(ctx, p.Name, metav1.DeleteOptions{}); err != nil {
			log.Error("cannot delete pod (forbidden or unreachable)", "pod", p.Name, "err", err.Error())
			return 1
		}
		log.Warn("tidied away pod", "pod", p.Name)
	}
	log.Info("tidy finished", "removed", len(pods.Items))
	return 0
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
