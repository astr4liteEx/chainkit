package cli

import (
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/record"
)

// Command annotations describe an entry. They are plain cobra annotations
// so a tool keeps its command together with what it does.
const (
	InputAnnotation  = "input"  // records or <format>[/<tool>]
	OutputAnnotation = "output" // records or <format>[/<tool>]
	RolesAnnotation  = "roles"  // comma-separated: source, filter, ...
	ReadsAnnotation  = "reads"  // comma-separated record kinds
	EmitsAnnotation  = "emits"  // comma-separated record kinds
)

// extensionAnnotation marks the cobra entry of a <tool>-<name> extension.
const extensionAnnotation = "chainkit.extension"

// DescribeRoot is the bare tool's --describe answer.
func DescribeRoot(t *Tool) record.Description {
	return record.Description{
		Summary: t.Summary,
		Usage:   t.Name + " <command> [flags] [args]",
		Version: t.Version,
	}
}

// DescribeCommand is a built-in entry's --describe answer: its command
// record, with the name, source and description the protocol requires.
func DescribeCommand(c *cobra.Command) record.Command {
	return record.Command{
		Name:   commandName(c),
		Source: record.SourceBuiltin,
		Description: record.Description{
			Summary: c.Short,
			Usage:   usage(c),
			Input:   c.Annotations[InputAnnotation],
			Output:  c.Annotations[OutputAnnotation],
			Roles:   list(c.Annotations[RolesAnnotation]),
			Reads:   list(c.Annotations[ReadsAnnotation]),
			Emits:   list(c.Annotations[EmitsAnnotation]),
		},
	}
}

// commandName is a command's path below the tool: "finding add".
func commandName(c *cobra.Command) string {
	root := c.Root()
	if c == root {
		return root.Name()
	}
	return strings.TrimSpace(strings.TrimPrefix(c.CommandPath(), root.Name()+" "))
}

// usage is the command's synopsis, as report writes it: its examples when it
// has them, else its use line; a noun joins its actions' forms.
func usage(c *cobra.Command) string {
	if c.HasSubCommands() {
		parts := []string{c.Root().Name() + " " + c.Name() + " <action>"}
		for _, sub := range c.Commands() {
			parts = append(parts, strings.Join(forms(sub), ", or "))
		}
		return strings.Join(parts, " | ")
	}
	return strings.Join(forms(c), ", or ")
}

func forms(c *cobra.Command) []string {
	if c.Example != "" {
		lines := strings.Split(c.Example, "\n")
		for i, line := range lines {
			lines[i] = strings.TrimSpace(line)
		}
		return lines
	}
	parent := commandName(c.Parent())
	parts := []string{c.Root().Name()}
	if parent != c.Root().Name() {
		parts = append(parts, parent)
	}
	parts = append(parts, c.Use)
	return []string{strings.TrimSpace(strings.Join(parts, " "))}
}

// list splits a comma-separated annotation. Empty members and duplicates
// are dropped, and order is kept.
func list(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part != "" && !slices.Contains(out, part) {
			out = append(out, part)
		}
	}
	return out
}
