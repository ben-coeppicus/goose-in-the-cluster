// devscenario seeds known game situations into a running operator and mints the
// stage's view token, for the local dev environment (`task dev`). It speaks the
// real operator API as the host; nothing about it is special-cased server-side.
//
//	go run ./tool/devscenario --operator http://127.0.0.1:18080 --host-key devhost seed mid-run
//	go run ./tool/devscenario ... token --out .dev/view-token
//	go run ./tool/devscenario ... code
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "devscenario:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("devscenario", flag.ContinueOnError)
	operator := fs.String("operator", "http://127.0.0.1:18080", "operator base URL")
	hostKey := fs.String("host-key", "devhost", "operator host key")
	out := fs.String("out", "", "token: also write the token to this file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		names := []string{}
		for _, s := range Scenarios() {
			names = append(names, string(s))
		}
		return errors.New("usage: devscenario [flags] seed <" + strings.Join(names, "|") + "> | token | code")
	}
	// Flags may also follow the command (`token --out FILE`).
	if len(rest) > 1 {
		if err := fs.Parse(rest[1:]); err != nil {
			return err
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	c := &Client{Base: *operator, HostKey: *hostKey}

	switch rest[0] {
	case "seed":
		if fs.NArg() != 1 {
			return errors.New("seed needs a scenario name")
		}
		if err := Seed(ctx, c, Scenario(fs.Arg(0))); err != nil {
			return err
		}
		fmt.Println("seeded", fs.Arg(0))
	case "token":
		tok, err := Token(ctx, c)
		if err != nil {
			return err
		}
		if *out != "" {
			if err := os.WriteFile(*out, []byte(tok+"\n"), 0o600); err != nil {
				return err
			}
		}
		fmt.Println(tok)
	case "code":
		code, err := SessionCode(ctx, c)
		if err != nil {
			return err
		}
		fmt.Println(code)
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
	return nil
}
