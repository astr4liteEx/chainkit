package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/record"
)

// VersionCommand prints the tool's version and the current version of each
// record kind its built-ins may newly produce, as one version record.
func (tr *Tree) VersionCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version and record schema versions",
		Annotations: map[string]string{
			OutputAnnotation: "records",
			RolesAnnotation:  record.RoleSource,
		},
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := record.Emit(cmd.OutOrStdout(), tr.advertisement()); err != nil {
				return err
			}
			return nil
		},
	}
}

// writeVersion is the --version form: the same record on stdout.
func (tr *Tree) writeVersion(w io.Writer) error {
	return record.Emit(w, tr.advertisement())
}
