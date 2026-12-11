package cli

import (
	"io"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/extension"
	"github.com/astr4liteEx/chainkit/record"
	"github.com/astr4liteEx/chainkit/term"
)

// HelpCommand lists the built-in entries and the extensions on PATH, or
// shows one command's help. --json lists command records; --all also lists
// extensions a built-in hides or this tool cannot run.
func (tr *Tree) HelpCommand() *cobra.Command {
	var all bool
	c := &cobra.Command{
		Use:   "help [command [action]]",
		Short: "List the built-in commands and extensions, or show one command's help",
		Annotations: map[string]string{
			OutputAnnotation: "records",
			RolesAnnotation:  record.RoleSource,
		},
		ValidArgsFunction: func(_ *cobra.Command, args []string, _ string) ([]string, cobra.ShellCompDirective) {
			return commandNames(tr.Root, args), cobra.ShellCompDirectiveNoFileComp
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return tr.helpFor(cmd, args)
			}
			if !jsonOutput(cmd) {
				return cmd.Root().Help()
			}
			out := cmd.OutOrStdout()
			for _, entry := range tr.builtins {
				if err := emitCommandTree(out, entry); err != nil {
					return err
				}
			}
			for _, r := range tr.extRecords {
				if (r.Incompatible || r.Shadowed) && !all {
					continue
				}
				if err := record.Emit(out, r); err != nil {
					return err
				}
			}
			return nil
		},
	}
	c.Flags().BoolVar(&all, "all", false, "List extensions this tool can't run as they ask, or a built-in hides too")
	return c
}

// emitCommandTree writes one command record per built-in entry, including
// the actions below a noun, so help --json names every entry the tree runs.
func emitCommandTree(out io.Writer, c *cobra.Command) error {
	if c.Hidden {
		return nil
	}
	if err := record.Emit(out, DescribeCommand(c)); err != nil {
		return err
	}
	for _, sub := range c.Commands() {
		if err := emitCommandTree(out, sub); err != nil {
			return err
		}
	}
	return nil
}

// helpFor shows a built-in's help from cobra, or an extension's from its
// description, both drawn with the root's help function.
func (tr *Tree) helpFor(cmd *cobra.Command, args []string) error {
	root := cmd.Root()
	target, _, err := root.Find(args)
	if err == nil && target != nil && target != root {
		if target.Annotations[extensionAnnotation] == "" {
			target.SetOut(cmd.OutOrStdout())
			return target.Help()
		}
	}
	name := args[0]
	for _, r := range tr.extRecords {
		if r.Name == name {
			return tr.extensionHelp(root, cmd.OutOrStdout(), r)
		}
	}
	return Usagef("no command %q: not built in, and no %s-%s on PATH", strings.Join(args, " "), tr.Tool.Name, name)
}

// extensionHelp draws an extension's help the way fang draws a built-in's,
// from its description: the tool knows its summary and usage, not its flags.
func (tr *Tree) extensionHelp(root *cobra.Command, out io.Writer, r record.Command) error {
	long := term.CleanBlock(r.Summary)
	var about []string
	if r.Input != "" {
		about = append(about, "input: "+term.CleanLine(r.Input))
	}
	if r.Output != "" {
		about = append(about, "output: "+term.CleanLine(r.Output))
	}
	if len(r.Roles) > 0 {
		about = append(about, "roles: "+term.CleanLine(strings.Join(r.Roles, ", ")))
	}
	if r.Path != "" {
		about = append(about, "extension: "+term.CleanLine(r.Path))
	}
	long += "\n\n" + strings.Join(about, "\n") + "\n\n" + extension.Trust
	use := term.CleanLine(r.Usage)
	if use == "" {
		use = tr.Tool.Name + " " + r.Name + " [args]"
	}
	c := &cobra.Command{Use: tr.Tool.Name + " " + r.Name, Short: term.CleanLine(r.Summary), Long: long, Example: use, Run: func(*cobra.Command, []string) {}}
	c.SetOut(out)
	root.HelpFunc()(c, nil)
	return nil
}

// commandNames lists the words that may follow a command path, so help
// completes a noun's actions as well as the top level.
func commandNames(root *cobra.Command, path []string) []string {
	target := root
	for _, word := range path {
		var next *cobra.Command
		for _, sub := range target.Commands() {
			if !sub.Hidden && sub.Name() == word {
				next = sub
				break
			}
		}
		if next == nil {
			return nil
		}
		target = next
	}
	var out []string
	for _, sub := range target.Commands() {
		if !sub.Hidden {
			out = append(out, sub.Name())
		}
	}
	slices.Sort(out)
	return out
}

// jsonOutput reports whether --json was given.
func jsonOutput(c *cobra.Command) bool {
	json, err := c.Root().PersistentFlags().GetBool("json")
	return err == nil && json
}
