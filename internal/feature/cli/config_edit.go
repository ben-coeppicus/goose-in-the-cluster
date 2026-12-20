package cli

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

const editTemplate = "# goose config — see `goose config list` for all keys.\n# Example:\n# log:\n#   level: info\n"

// editorCommand resolves $VISUAL then $EDITOR into argv.
func editorCommand() ([]string, error) {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if v := strings.Fields(os.Getenv(env)); len(v) > 0 {
			return v, nil
		}
	}
	return nil, errors.New("no editor configured: set $VISUAL or $EDITOR (e.g. EDITOR=vi), or use `goose config set`")
}

func newConfigEditCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "edit",
		Short: "Open the config file in $VISUAL/$EDITOR and validate it afterwards",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			argv, err := editorCommand()
			if err != nil {
				return err
			}
			path, err := config.Path(cmd.Flags())
			if err != nil {
				return err
			}
			current, err := os.ReadFile(path)
			if errors.Is(err, os.ErrNotExist) {
				current = []byte(editTemplate)
			} else if err != nil {
				return fmt.Errorf("read %s: %w", path, err)
			}
			tmpDir, err := os.MkdirTemp("", "goose-config-")
			if err != nil {
				return err
			}
			defer func() { _ = os.RemoveAll(tmpDir) }()
			tmp := filepath.Join(tmpDir, "config.yaml")
			if err := os.WriteFile(tmp, current, 0o600); err != nil {
				return err
			}
			ed := exec.CommandContext(cmd.Context(), argv[0], append(argv[1:], tmp)...)
			ed.Stdin, ed.Stdout, ed.Stderr = cmd.InOrStdin(), cmd.OutOrStdout(), cmd.ErrOrStderr()
			if err := ed.Run(); err != nil {
				return fmt.Errorf("editor %q failed (config unchanged): %w", argv[0], err)
			}
			edited, err := os.ReadFile(tmp)
			if err != nil {
				return err
			}
			if string(edited) == string(current) {
				cliui.Muted(cmd.OutOrStdout(), "No changes.")
				return nil
			}
			if err := config.WriteRaw(cmd.Flags(), edited); err != nil {
				return fmt.Errorf("%w\nyour config was left unchanged; rerun `goose config edit` to fix it", err)
			}
			cliui.Success(cmd.OutOrStdout(), "Saved %s", path)
			warnUnknown(cmd)
			return nil
		},
	}
}
