package cli

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/ben-coeppicus/goose-in-the-cluster/internal/platform/config"
)

// completeConfigKeys completes setting keys (with descriptions) for the
// positional argument at index pos.
func completeConfigKeys(pos int) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != pos {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		var out []string
		for _, s := range config.Specs() {
			if strings.HasPrefix(s.Key, toComplete) {
				out = append(out, s.Key+"\t"+s.Description)
			}
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	}
}

// completeConfigSet completes the key, then the key's enum or bool values.
func completeConfigSet(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) == 0 {
		return completeConfigKeys(0)(cmd, args, toComplete)
	}
	if len(args) > 1 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	spec, ok := config.Lookup(args[0])
	if !ok {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var values []string
	switch spec.Type {
	case config.TypeEnum:
		values = spec.Enum
	case config.TypeBool:
		values = []string{"true", "false"}
	case config.TypePath:
		return nil, cobra.ShellCompDirectiveDefault // file completion
	}
	var out []string
	for _, v := range values {
		if strings.HasPrefix(v, toComplete) {
			out = append(out, v)
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}

// completeProviders completes registered provider names.
func completeProviders(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
	if len(args) > 0 {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}
	var out []string
	for _, p := range providerNames() {
		if strings.HasPrefix(p, toComplete) {
			out = append(out, p)
		}
	}
	return out, cobra.ShellCompDirectiveNoFileComp
}
