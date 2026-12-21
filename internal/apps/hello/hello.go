// Package hello is hello-goose, the crash-looping onboarding app of
// "First Day on the Job". It takes one startup argument, --greet=<value>;
// a wrong value makes it exit with a plain-spoken last log line, which is the
// clue the intern reads in `kubectl logs --previous`.
package hello

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

// Version is the image version pinned in apps.yaml.
const Version = "1.0.0"

var validGreets = []string{"world", "goose"}

// Handler returns the app's HTTP handler for a validated greeting.
func Handler(greet string) (http.Handler, error) {
	if !valid(greet) {
		return nil, badGreet(greet)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintf(w, "Hello, %s!\n", greet)
	})
	return mux, nil
}

// Run parses args, and serves on :8080 until ctx is cancelled. It returns the
// process exit code: 0 on clean shutdown, 2 on a bad or missing --greet.
func Run(ctx context.Context, args []string, out io.Writer) int {
	greet, ok := parseGreet(args)
	if !ok {
		_, _ = fmt.Fprintln(out, "fatal: missing startup argument --greet=<value> (expected one of: world, goose)")
		return 2
	}
	h, err := Handler(greet)
	if err != nil {
		_, _ = fmt.Fprintln(out, "fatal:", err)
		return 2
	}
	app := appkit.New("hello-goose", Version)
	app.Mux().Handle("GET /{$}", h)
	app.SetReady(true)
	if err := app.Run(ctx, ":8080"); err != nil {
		_, _ = fmt.Fprintln(out, "fatal:", err)
		return 1
	}
	return 0
}

func parseGreet(args []string) (string, bool) {
	for _, a := range args {
		if v, found := strings.CutPrefix(a, "--greet="); found {
			return v, true
		}
	}
	return "", false
}

func valid(g string) bool {
	for _, v := range validGreets {
		if g == v {
			return true
		}
	}
	return false
}

func badGreet(g string) error {
	return fmt.Errorf("unknown --greet value %q (expected one of: %s)", g, strings.Join(validGreets, ", "))
}
