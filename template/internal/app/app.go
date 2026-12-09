// Package app holds the __TOOL__ command table and the in-process entry
// point its tests call (style.md S11.3 and S12.1).
package app

import (
	"context"
	"io"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/cli"
)

// Version is replaced by release.sh from the tag; a development build says
// dev (style.md S13.2).
const Version = "dev"

// NewTool describes the tool once. cli generates --describe, help --json,
// version, completion and extension dispatch from this tree (style.md
// S2.31), so a command's metadata cannot drift from its flags.
func NewTool() *cli.Tool {
	return &cli.Tool{
		Name:    "__TOOL__",
		Summary: "Read and write records",
		Version: Version,
		// Add every kind this tool owns. cli advertises command, version and
		// problem already; forwarded records are not new output (protocol
		// P1.5, "Version advertisements and compatibility").
		SchemaVersions: map[string]int{},
		Commands: []*cobra.Command{
			filterCommand(),
		},
	}
}

// Run is the whole program apart from reading os.Args and the streams, so a
// test can call it with in-memory input (style.md S11.4).
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return cli.Run(ctx, NewTool(), args, stdin, stdout, stderr)
}
