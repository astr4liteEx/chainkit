package cli

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/extension"
	"github.com/astr4liteEx/chainkit/record"
	"github.com/astr4liteEx/chainkit/term"
)

// discoverExtensions finds, describes and lists the <tool>-<name>
// executables on PATH. A built-in of the same name is never shadowed.
func (tr *Tree) discoverExtensions() error {
	tr.path = tr.Tool.Path
	if tr.path == "" {
		tr.path = os.Getenv("PATH")
	}
	tr.env = os.Environ()
	if tr.Tool.Env != nil {
		tr.env = tr.Tool.Env()
	}
	self := tr.Tool.Self
	if self == "" {
		if p, err := os.Executable(); err == nil {
			self = p
		}
	}
	if self != "" {
		env, err := extension.Env(tr.env, tr.Tool.Name, self)
		if err != nil {
			return err
		}
		tr.env = env
	}
	exts, err := extension.Discover(tr.Tool.Name, tr.path)
	if err != nil {
		return err
	}
	tr.extensions = exts
	answers := (extension.Describer{Env: tr.env, Timeout: tr.Tool.DescribeTimeout}).Describe(exts)
	tr.answers = answers
	advertisement, err := json.Marshal(tr.advertisement())
	if err != nil {
		return fmt.Errorf("version advertisement: %w", err)
	}
	for _, ext := range exts {
		answer := answers[ext.Name]
		r := record.Command{
			Name:     ext.Name,
			Source:   record.SourceExtension,
			Path:     ext.Path,
			Shadowed: tr.findBuiltin(ext.Name) != nil,
		}
		if answer.Err != nil {
			r.Summary = fmt.Sprintf("The %s-%s extension", tr.Tool.Name, ext.Name)
		} else {
			r.Description = answer.Description
			r.Incompatible = extension.CheckCompatibility(answer.Description.Requires, jsontext.Value(advertisement)) != nil
		}
		tr.extRecords = append(tr.extRecords, r)
		if r.Incompatible {
			tr.incompat[ext.Name] = true
		}
		if r.Shadowed {
			continue
		}
		c := &cobra.Command{
			Use:                ext.Name,
			Short:              term.CleanLine(r.Summary),
			DisableFlagParsing: true,
			Annotations:        map[string]string{extensionAnnotation: ext.Path},
			ValidArgsFunction:  extensionCompletion(ext),
			RunE: func(cc *cobra.Command, args []string) error {
				code := tr.dispatch(ext.Name, args, cc.InOrStdin(), cc.OutOrStdout(), cc.ErrOrStderr())
				if code != ExitOK {
					return Exit(code, nil)
				}
				return nil
			},
		}
		if answer.Err != nil {
			c.Short = fmt.Sprintf("The %s-%s extension at %s", tr.Tool.Name, ext.Name, ext.Path)
		}
		tr.Root.AddCommand(c)
	}
	return nil
}

// dispatch runs one extension with its arguments untouched. It only
// returns when the extension could not be started, or when the host could
// not replace itself, except that a test's RunExtension hook may return.
func (tr *Tree) dispatch(name string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	ext, err := extension.Lookup(tr.Tool.Name, tr.path, name)
	if err != nil {
		fmt.Fprintf(stderr, "%s: unknown command %q: no %s-%s on PATH\nRun '%s help' for the commands.\n",
			tr.Tool.Name, term.CleanLine(name), tr.Tool.Name, term.CleanLine(name), tr.Tool.Name)
		return ExitUsage
	}
	if !tr.warned[name] {
		tr.warned[name] = true
		fmt.Fprintf(stderr, "%s: warning: %s is an extension on PATH; %s\n",
			tr.Tool.Name, term.CleanLine(name), extension.Trust)
	}
	if tr.incompat[name] {
		fmt.Fprintf(stderr, "%s: warning: %s may not work with this %s: it requires versions this %s does not advertise\n",
			tr.Tool.Name, term.CleanLine(name), tr.Tool.Name, tr.Tool.Name)
	}
	env := tr.env
	if env == nil {
		env = os.Environ()
	}
	if tr.Tool.RunExtension != nil {
		code, err := tr.Tool.RunExtension(context.Background(), ext, args, env, stdin, stdout, stderr)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %s: %v\n", tr.Tool.Name, term.CleanLine(name), err)
			if code == ExitOK {
				return ExitExtensionFailed
			}
		}
		return code
	}
	if err := extension.Exec(ext, args, env); err != nil {
		fmt.Fprintf(stderr, "%s: %s: %v\n", tr.Tool.Name, term.CleanLine(name), err)
		return ExitExtensionFailed
	}
	return ExitOK
}

// extensionCompletion asks an extension for completions with cobra's
// __complete protocol, giving up after a second.
func extensionCompletion(ext extension.Extension) cobra.CompletionFunc {
	return func(_ *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, ext.Path, append(append([]string{"__complete"}, args...), toComplete)...)
		cmd.WaitDelay = 100 * time.Millisecond
		out, err := cmd.Output()
		if err != nil {
			return nil, cobra.ShellCompDirectiveDefault
		}
		lines := strings.Split(strings.TrimRight(string(bytes.TrimSpace(out)), "\n"), "\n")
		directive := cobra.ShellCompDirectiveDefault
		if n := len(lines); n > 0 && strings.HasPrefix(lines[n-1], ":") {
			if d, err := strconv.Atoi(lines[n-1][1:]); err == nil {
				directive = cobra.ShellCompDirective(d)
			}
			lines = lines[:n-1]
		}
		return lines, directive
	}
}

// ExtensionRecords lists the extension command records; it is for tools
// that build their help themselves.
func (tr *Tree) ExtensionRecords() []record.Command {
	return slices.Clone(tr.extRecords)
}
