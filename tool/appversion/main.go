// Command appversion prints one field of an app's apps.yaml entry, for the
// Taskfile and CI: appversion [--file apps.yaml] --field version|base|bin|base_image <app>, --list, or --matrix.
package main

import (
	"encoding/json"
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
	field := fs.String("field", "version", "version|base|bin|base_image")
	list := fs.Bool("list", false, "print every app name")
	matrix := fs.Bool("matrix", false, "print a GitHub Actions build matrix as JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *matrix {
		apps, err := appkit.LoadRegistry(*file)
		if err != nil {
			return err
		}
		type entry struct {
			Name      string `json:"name"`
			Version   string `json:"version"`
			BaseImage string `json:"base_image"`
			Bin       string `json:"bin"`
		}
		var m struct {
			Include []entry `json:"include"`
		}
		for _, a := range apps {
			e := entry{Name: a.Name, Version: a.Version, BaseImage: appkit.BaseImage(a.Base), Bin: "app"}
			if a.Base == "shell" {
				e.Bin = a.BinName()
			}
			m.Include = append(m.Include, e)
		}
		return json.NewEncoder(out).Encode(m)
	}
	if *list {
		apps, err := appkit.LoadRegistry(*file)
		if err != nil {
			return err
		}
		for _, a := range apps {
			_, _ = fmt.Fprintln(out, a.Name)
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
			_, _ = fmt.Fprintln(out, a.Version)
		case "base":
			_, _ = fmt.Fprintln(out, a.Base)
		case "bin":
			_, _ = fmt.Fprintln(out, a.BinName())
		case "base_image":
			_, _ = fmt.Fprintln(out, appkit.BaseImage(a.Base))
		default:
			return fmt.Errorf("unknown field %q", *field)
		}
		return nil
	}
	return fmt.Errorf("unknown app %q", fs.Arg(0))
}
