package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/cliui"
	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// settingView is the machine-readable form of one setting.
type settingView struct {
	Key         string   `json:"key" yaml:"key"`
	Value       string   `json:"value" yaml:"value"`
	Source      string   `json:"source" yaml:"source"`
	Origin      string   `json:"origin,omitempty" yaml:"origin,omitempty"`
	Description string   `json:"description" yaml:"description"`
	Type        string   `json:"type" yaml:"type"`
	Default     string   `json:"default" yaml:"default"`
	Values      []string `json:"values,omitempty" yaml:"values,omitempty"`
}

func viewOf(e config.Entry, reveal bool) settingView {
	return settingView{
		Key: e.Spec.Key, Value: e.DisplayValue(reveal), Source: string(e.Source), Origin: e.Origin,
		Description: e.Spec.Description, Type: string(e.Spec.Type), Default: e.Spec.Default, Values: e.Spec.Enum,
	}
}

func newConfigListCommand() *cobra.Command {
	var output string
	var reveal bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all settings with value, source and description",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			entries, err := config.Entries(cmd.Flags())
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			switch output {
			case "table":
				rows := make([][]string, 0, len(entries))
				for _, e := range entries {
					rows = append(rows, []string{e.Spec.Key, quoteEmpty(e.DisplayValue(reveal)), string(e.Source), e.Spec.Description})
				}
				cliui.Table(out, []string{"KEY", "VALUE", "SOURCE", "DESCRIPTION"}, rows)
				warnUnknown(cmd)
				return nil
			case "json", "yaml":
				views := make([]settingView, len(entries))
				for i, e := range entries {
					views[i] = viewOf(e, reveal)
				}
				return encodeView(out, output, views)
			}
			return fmt.Errorf("unknown --output %q (use table, json or yaml)", output)
		},
	}
	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format: table, json or yaml")
	cmd.Flags().BoolVar(&reveal, "reveal", false, "print secret values in clear")
	_ = cmd.RegisterFlagCompletionFunc("output", cobra.FixedCompletions([]string{"table", "json", "yaml"}, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

// encodeView writes v as indented JSON or YAML.
func encodeView(w io.Writer, format string, v any) error {
	var data []byte
	var err error
	if format == "json" {
		data, err = json.MarshalIndent(v, "", "  ")
		data = append(data, '\n')
	} else {
		data, err = yaml.Marshal(v)
	}
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func newConfigDescribeCommand() *cobra.Command {
	return &cobra.Command{
		Use:               "describe KEY",
		Short:             "Explain a setting: description, type, allowed values, default, flag and env var",
		Args:              cobra.ExactArgs(1),
		ValidArgsFunction: completeConfigKeys(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			e, err := config.EntryFor(cmd.Flags(), args[0])
			if err != nil {
				return err
			}
			out, s := cmd.OutOrStdout(), e.Spec
			cliui.Title(out, s.Key)
			cliui.KV(out, "Description", s.Description)
			cliui.KV(out, "Type", string(s.Type))
			if len(s.Enum) > 0 {
				cliui.KV(out, "Allowed", strings.Join(s.Enum, ", "))
			}
			cliui.KV(out, "Default", quoteEmpty(s.Default))
			cliui.KV(out, "Current", fmt.Sprintf("%s (%s)", quoteEmpty(e.DisplayValue(false)), sourceLabel(e)))
			cliui.KV(out, "Env var", config.EnvVar(s.Key))
			if s.Flag != "" {
				cliui.KV(out, "Flag", "--"+s.Flag)
			}
			return nil
		},
	}
}
