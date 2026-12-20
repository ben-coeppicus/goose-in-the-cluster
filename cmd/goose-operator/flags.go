package main

import "github.com/spf13/pflag"

// newFlags declares the operator's command-line flags.
func newFlags() *pflag.FlagSet {
	flags := pflag.NewFlagSet("goose-operator", pflag.ContinueOnError)
	flags.String("config", "", "config file (default ~/.config/goose/config.yaml)")
	flags.String("log-level", "", "log level: debug, info, warn, error (default info)")
	flags.String("log-format", "", "log format: json, text, logfmt (default json)")
	flags.String("server-addr", "", "address the API + web server binds to (default :8080)")
	flags.String("db-path", "", "SQLite database path (default /var/lib/goose/goose.db)")
	flags.String("host-key", "", "host key (or GOOSE_HOST_KEY); generated when empty")
	flags.String("metrics-bind-address", ":8082", "address the controller metrics endpoint binds to")
	flags.String("health-probe-bind-address", ":8081", "address the health probe endpoint binds to")
	return flags
}
