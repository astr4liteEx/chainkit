package app

import (
	"errors"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/cli"
	"github.com/astr4liteEx/chainkit/record"
)

// filterCommand is the template entry. Replace the pass-through in filter
// with the work this tool does. The metadata is what --describe, help --json
// and the conformance runner read (protocol P5).
func filterCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "filter",
		Short: "Pass records through unchanged",
		Long: `filter reads JSON Lines records from stdin and writes them back unchanged.

It is the skeleton for a filter: replace the pass-through with the kinds this
tool owns and forward everything else from the record's original bytes.`,
		Example: "__TOOL__ filter < records.jsonl",
		Args:    cobra.NoArgs,
		Annotations: map[string]string{
			cli.InputAnnotation:  "records",
			cli.OutputAnnotation: "records",
			cli.RolesAnnotation:  record.RoleFilter,
			cli.EmitsAnnotation:  record.KindProblem,
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return filter(cmd)
		},
	}
}

// filter keeps the promises a filter makes on every run: unknown kinds,
// objects without a kind and upstream problems pass through byte for byte
// (P2.7, P3.3); malformed input is reported on both streams after the good
// records and the command keeps reading (P1.6, P3.2).
func filter(cmd *cobra.Command) error {
	out := cli.NewOutput(cmd.OutOrStdout(), cmd.ErrOrStderr(), "__TOOL__")
	var pending []record.Problem
	for rec, err := range record.Records(cmd.InOrStdin()) {
		if err != nil {
			var line *record.LineError
			if errors.As(err, &line) {
				pending = append(pending, inputProblem(line.Line, line.Err))
				continue
			}
			// A read error ends the stream; report it after the output so far.
			pending = append(pending, inputProblem(0, err))
			break
		}
		if rec.Kind == record.KindProblem {
			// An upstream problem is passed on unchanged and is not this
			// command's own result: a filter exits by its own outcome (P3.3).
			if err := out.WriteRaw(rec.Raw); err != nil {
				return err
			}
			continue
		}
		// TODO: change the records of the kind this tool owns, with
		// record.SetMember so every unknown member survives (P1.4), and pass
		// other kinds through unchanged.
		if err := out.WriteRaw(rec.Raw); err != nil {
			return err
		}
	}
	for _, p := range pending {
		if err := out.Problem(p); err != nil {
			return err
		}
	}
	if out.Errors() > 0 {
		return cli.ErrProblems
	}
	return nil
}

// inputProblem is the P1.6 error for a line that is not a record.
func inputProblem(line int, err error) record.Problem {
	return record.Problem{
		Path:    "-",
		Line:    line,
		Rule:    "input",
		Level:   record.Error,
		Message: err.Error(),
	}
}
