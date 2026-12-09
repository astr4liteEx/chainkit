package cli

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/record"
)

// shells are the shells completion scripts exist for.
var shells = []string{"bash", "zsh", "fish", "powershell"}

// CompletionCommand prints cobra's completion script. Tab completion asks
// the tool itself through cobra's hidden __complete command, so commands,
// flags, IDs and extensions are completed from what exists at the time.
func (tr *Tree) CompletionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "completion bash|zsh|fish|powershell",
		Short: "Print the shell completion script",
		Annotations: map[string]string{
			OutputAnnotation: "text",
			RolesAnnotation:  record.RoleSource,
		},
		Args:      cobra.ExactArgs(1),
		ValidArgs: shells,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !slices.Contains(shells, args[0]) {
				return Usagef("no completion for %q: %s", args[0], strings.Join(shells, ", "))
			}
			out := cmd.OutOrStdout()
			root := cmd.Root()
			switch args[0] {
			case "bash":
				return root.GenBashCompletionV2(out, true)
			case "zsh":
				return root.GenZshCompletion(out)
			case "fish":
				return root.GenFishCompletion(out, true)
			}
			return root.GenPowerShellCompletionWithDesc(out)
		},
	}
}
