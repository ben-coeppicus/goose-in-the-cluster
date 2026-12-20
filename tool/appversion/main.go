// Command appversion prints one field of an app's apps.yaml entry, for the
// Taskfile and CI: appversion [--file apps.yaml] --field version|base|bin <app>, or --list.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/appkit"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "appversion:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("appversion", flag.ContinueOnError)
	file := fs.String("file", "apps.yaml", "path to apps.yaml")
	field := fs.String("field", "version", "version|base|bin")
	list := fs.Bool("list", false, "print every app name")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *list {
		apps, err := appkit.LoadRegistry(*file)
		if err != nil {
			return err
		}
		for _, a := range apps {
			fmt.Fprintln(out, a.Name)
		}
		return nil
	}
	if fs.NArg() != 1 {
		return fmt.Errorf("usage: appversion [--file f] [--field name] <app>")
	}
	apps, err := appkit.LoadRegistry(*file)
	if err != nil {
		return err
	}
	for _, a := range apps {
		if a.Name != fs.Arg(0) {
			continue
		}
		switch *field {
		case "version":
			fmt.Fprintln(out, a.Version)
		case "base":
			fmt.Fprintln(out, a.Base)
		case "bin":
			fmt.Fprintln(out, a.BinName())
		default:
			return fmt.Errorf("unknown field %q", *field)
		}
		return nil
	}
	return fmt.Errorf("unknown app %q", fs.Arg(0))
}
