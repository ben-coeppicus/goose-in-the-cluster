package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision/engine"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
)

// newConfigSetTokenCommand stores a provider API token in the OS keychain
// (FR-89). The token is read from stdin so it never lands in shell history.
func newConfigSetTokenCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "set-token PROVIDER",
		Short: "Store a provider API token in the OS keychain (read from stdin)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			provider := args[0]
			if _, ok := engine.Lookup(provider); !ok {
				return fmt.Errorf("unknown provider %q (have %s)", provider, strings.Join(engine.Providers(), ", "))
			}
			data, err := io.ReadAll(cmd.InOrStdin())
			if err != nil {
				return err
			}
			token := strings.TrimSpace(string(data))
			if token == "" {
				return fmt.Errorf("no token provided on stdin (e.g. `echo $TOKEN | goose config set-token %s`)", provider)
			}
			dataDir, err := config.DataDir()
			if err != nil {
				return err
			}
			if err := keychain.New(dataDir).Set(provisionfeat.TokenKey(provider), token); err != nil {
				return err
			}
			cliui.Success(cmd.OutOrStdout(), "Stored %s token in the keychain.", provider)
			return nil
		},
	}
}
