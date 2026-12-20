package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	provisionfeat "github.com/ben-coeppicus/goose-in-the-cluster/internal/feature/provision"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/keychain"
)

func newConfigTokensCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tokens",
		Short: "Manage provider API tokens stored in the keychain",
	}
	cmd.AddCommand(newConfigTokensListCommand(), newConfigTokensDeleteCommand())
	return cmd
}

func newConfigTokensListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List providers and whether a token is stored (tokens are never shown)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			kc, err := openKeychain()
			if err != nil {
				return err
			}
			var rows [][]string
			for _, name := range providerNames() {
				state := "no"
				switch _, err := kc.Get(provisionfeat.TokenKey(name)); {
				case err == nil:
					state = "yes"
				case !errors.Is(err, keychain.ErrNotFound):
					return fmt.Errorf("read %s token state: %w", name, err)
				}
				rows = append(rows, []string{name, state})
			}
			cliui.Table(cmd.OutOrStdout(), []string{"PROVIDER", "TOKEN STORED"}, rows)
			return nil
		},
	}
}

func newConfigTokensDeleteCommand() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:               "delete PROVIDER",
		Short:             "Delete a stored provider token from the keychain",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeProviders,
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := lookupProvider(args[0]); err != nil {
				return err
			}
			kc, err := openKeychain()
			if err != nil {
				return err
			}
			key, out := provisionfeat.TokenKey(args[0]), cmd.OutOrStdout()
			if _, err := kc.Get(key); errors.Is(err, keychain.ErrNotFound) {
				cliui.Muted(out, "No %s token is stored.", args[0])
				return nil
			} else if err != nil {
				return err
			}
			if !yes {
				ok, err := cliui.Confirm(cmd.InOrStdin(), out, fmt.Sprintf("Delete the stored %s token?", args[0]))
				if err != nil {
					return err
				}
				if !ok {
					cliui.Muted(out, "Aborted; token kept.")
					return nil
				}
			}
			if err := kc.Delete(key); err != nil {
				return err
			}
			cliui.Success(out, "Deleted the %s token.", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, "do not ask for confirmation")
	return cmd
}
