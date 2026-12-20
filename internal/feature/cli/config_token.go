package cli

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
)

// providerNames lists registered providers, sorted.
func providerNames() []string {
	names := engine.Providers()
	sort.Strings(names)
	return names
}

// lookupProvider resolves a provider name with an actionable error.
func lookupProvider(name string) (engine.Provider, error) {
	p, ok := engine.Lookup(name)
	if !ok {
		return nil, fmt.Errorf("unknown provider %q (have %s)", name, strings.Join(providerNames(), ", "))
	}
	return p, nil
}

// openKeychain opens the OS keychain (or its headless fallback).
func openKeychain() (*keychain.Keychain, error) {
	dataDir, err := config.DataDir()
	if err != nil {
		return nil, err
	}
	return keychain.New(dataDir), nil
}

// newConfigSetTokenCommand stores a provider API token in the OS keychain
// (FR-89). The token is read from stdin so it never lands in shell history.
func newConfigSetTokenCommand() *cobra.Command {
	var noValidate bool
	cmd := &cobra.Command{
		Use:   "set-token PROVIDER",
		Short: "Validate and store a provider API token in the OS keychain (read from stdin)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := args[0]
			p, err := lookupProvider(provider)
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			token := strings.TrimSpace(string(data))
			if token == "" {
				showGuidance(cmd, p)
				return fmt.Errorf("no token provided on stdin (e.g. `echo $TOKEN | goose config set-token %s`)", provider)
			}
			if !noValidate {
				checked, err := engine.ValidateToken(cmd.Context(), p, token)
				switch {
				case errors.Is(err, engine.ErrTokenRejected):
					showGuidance(cmd, p)
					return fmt.Errorf("%s token not stored: %w", provider, err)
				case err != nil:
					return fmt.Errorf("could not verify the %s token (not stored): %w; retry, or use --no-validate to store it unchecked", provider, err)
				case checked:
					cliui.Success(out, "%s accepted the token.", provider)
				}
			}
			kc, err := openKeychain()
			if err != nil {
				return err
			}
			if err := kc.Set(provisionfeat.TokenKey(provider), token); err != nil {
				return err
			}
			cliui.Success(out, "Stored %s token in the keychain.", provider)
			return nil
		},
		ValidArgsFunction: completeProviders,
	}
	cmd.Flags().BoolVar(&noValidate, "no-validate", false, "store the token without checking it with the provider")
	return cmd
}

// showGuidance prints the provider's token setup help to stderr.
func showGuidance(cmd *cobra.Command, p engine.Provider) {
	if g := engine.Guidance(p); g != "" {
		cliui.Muted(cmd.ErrOrStderr(), "How to get a %s token: %s", p.Name(), g)
	}
}
