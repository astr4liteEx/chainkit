package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"charm.land/fang/v2"
	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/extension"
	"github.com/astr4liteEx/chainkit/record"
	"github.com/astr4liteEx/chainkit/term"
)

// Tool is one program: its metadata, built-in command entries and how to
// find extensions. Flags, summaries and usage live on the cobra commands
// themselves, so an entry keeps everything about itself in one place.
type Tool struct {
	Name           string // the executable's name
	Summary        string // one line for the root help and --describe
	Long           string // the root long help
	Version        string // the release, or dev
	Format         int    // report's report format; 0 when not applicable
	SchemaVersions map[string]int

	// Commands are the built-in entries, one cobra command per entry.
	Commands []*cobra.Command

	// Globals registers the tool's own global flags on the root command.
	Globals func(*cobra.Command)

	// Env is the complete environment extensions get, before <TOOL>_BIN is
	// set; nil means os.Environ. Path is the PATH searched for extensions;
	// "" means $PATH. DescribeTimeout bounds an extension's --describe; zero
	// means the extension package's two seconds.
	Env             func() []string
	Path            string
	DescribeTimeout time.Duration

	// Self is the host binary extensions call back into; "" means this
	// executable.
	Self string

	// RunExtension runs one extension and returns its exit code; nil means
	// replace this process with it through extension.Exec. Tests set it to
	// run the extension as a child, or to simulate it, without syscall.Exec
	// replacing the test binary.
	RunExtension func(ctx context.Context, ext extension.Extension, args []string, env []string, stdin io.Reader, stdout, stderr io.Writer) (int, error)

	// run is the invocation being wired; one Tool is not run concurrently.
	run *runState
}

// Tree is a built command tree: the tool's entries, its generated help,
// version and completion entries, and the extensions found on PATH.
type Tree struct {
	Tool       *Tool
	Root       *cobra.Command
	builtins   []*cobra.Command
	extensions []extension.Extension
	extRecords []record.Command
	answers    map[string]extension.Answer
	incompat   map[string]bool
	warned     map[string]bool
	env        []string
	path       string
}

// NewTree builds the root command. Help, version and completion are added
// when the tool has no entry of that name. Extensions are discovered,
// described and listed in the tree, but a built-in of the same name always
// wins.
func (t *Tool) NewTree() (*Tree, error) {
	if !extension.ValidName(t.Name) {
		return nil, fmt.Errorf("invalid tool name %q", t.Name)
	}
	if strings.TrimSpace(t.Summary) == "" {
		return nil, fmt.Errorf("tool %s has no summary", t.Name)
	}
	tr := &Tree{Tool: t, answers: map[string]extension.Answer{}, incompat: map[string]bool{}, warned: map[string]bool{}}
	root := &cobra.Command{
		Use:           t.Name,
		Short:         t.Summary,
		Long:          t.Long,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.CompletionOptions.DisableDefaultCmd = true
	root.PersistentFlags().Bool("json", false, "Write JSON Lines even on a terminal")
	tr.Root = root
	tr.builtins = append(tr.builtins, t.Commands...)
	if t.Globals != nil {
		t.Globals(root)
	}
	if tr.findBuiltin("help") == nil {
		tr.builtins = append(tr.builtins, tr.HelpCommand())
	}
	if tr.findBuiltin("version") == nil {
		tr.builtins = append(tr.builtins, tr.VersionCommand())
	}
	if tr.findBuiltin("completion") == nil {
		tr.builtins = append(tr.builtins, tr.CompletionCommand())
	}
	for _, c := range tr.builtins {
		root.AddCommand(c)
	}
	root.SetHelpCommand(tr.findBuiltin("help"))

	if err := tr.discoverExtensions(); err != nil {
		return nil, err
	}
	if len(tr.extRecords) > 0 {
		root.Long = strings.TrimSpace(root.Long + "\n\n" + extension.Trust)
	}
	return tr, nil
}

// findBuiltin returns the built-in entry with this top-level name.
func (tr *Tree) findBuiltin(name string) *cobra.Command {
	for _, c := range tr.builtins {
		if c.Name() == name {
			return c
		}
	}
	return nil
}

// advertisement is the version record extensions' requirements are checked
// against.
func (tr *Tree) advertisement() record.VersionInfo {
	versions := map[string]int{"version": 1, "command": 1, "problem": 1}
	for kind, version := range tr.Tool.SchemaVersions {
		versions[kind] = version
	}
	return record.VersionInfo{Kind: record.KindVersion, SchemaVersion: 1, Version: tr.Tool.Version, SchemaVersions: versions, Format: tr.Tool.Format}
}

// Run executes the tool: it answers --describe and --version without doing
// work, hands a <tool>-<name> command to its extension untouched, and runs
// everything else through cobra and fang. It returns the exit code.
func Run(ctx context.Context, t *Tool, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	tr, err := t.NewTree()
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", t.Name, err)
		return ExitUsage
	}
	root := tr.Root
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)
	state := &runState{tree: tr, stderr: stderr}
	t.run = state
	wire(root, t)

	completion := len(args) > 0 && (args[0] == "__complete" || args[0] == "__completeNoDesc")
	if !completion {
		target, _, ferr := root.Find(args)
		if target != nil && target.Annotations[extensionAnnotation] != "" {
			return tr.dispatch(target.Name(), argsAfterName(args, target.Name(), root), stdin, stdout, stderr)
		}
		if hasDescribe(args) {
			words := positional(argsAfterDescribe(args), root)
			if ferr != nil || (target == root && len(words) > 0) {
				fmt.Fprintf(stderr, "%s: unknown command %q\nRun '%s --help' for usage.\n", t.Name, strings.Join(words, " "), t.Name)
				return ExitUsage
			}
			if target == nil || target == root {
				return emit(stderr, stdout, DescribeRoot(t))
			}
			return emit(stderr, stdout, DescribeCommand(target))
		}
		if len(positional(args, root)) == 0 && hasSwitch(args, "--version") {
			return emit(stderr, stdout, tr.advertisement())
		}
	}
	if len(args) == 0 {
		root.SetOut(stderr)
		_ = root.Help()
		return ExitUsage
	}
	ferr := fang.Execute(ctx, root,
		fang.WithoutVersion(), fang.WithoutCompletions(), fang.WithoutManpage(),
		fang.WithColorSchemeFunc(fang.AnsiColorScheme),
		fang.WithErrorHandler(func(w io.Writer, _ fang.Styles, err error) {
			printUsage(t, state.command, w, err)
		}))
	if ferr != nil && state.err == nil {
		return ExitUsage
	}
	return state.exit()
}

// emit writes one description line.
func emit(stderr io.Writer, w io.Writer, v any) int {
	if err := record.Emit(w, v); err != nil {
		fmt.Fprintf(stderr, "write description: %v\n", err)
		return ExitProblems
	}
	return ExitOK
}

// runState carries what a command returned through cobra, whose RunE must
// return nil for anything but a usage error so fang does not print it too.
type runState struct {
	tree    *Tree
	stderr  io.Writer
	command string
	err     error
}

func (s *runState) exit() int {
	if s.err == nil {
		return ExitOK
	}
	var usage UsageError
	var exit *ExitError
	switch {
	case errors.As(s.err, &usage):
		return ExitUsage
	case errors.As(s.err, &exit):
		if exit.Err != nil {
			fmt.Fprintf(s.stderr, "%s: %v\n", s.tree.Tool.Name, exit.Err)
		}
		return exit.Code
	case errors.Is(s.err, ErrProblems):
		return ExitProblems
	}
	fmt.Fprintf(s.stderr, "%s: %v\n", s.tree.Tool.Name, s.err)
	return ExitProblems
}

// wiredAnnotation marks an entry already wrapped, so a Tool's commands can
// be used in more than one Run without nesting wrappers.
const wiredAnnotation = "chainkit.wired"

// wire makes every runnable entry record its name and error in the Tool's
// current run, and lets only usage errors reach fang's error handler.
func wire(c *cobra.Command, t *Tool) {
	for _, sub := range c.Commands() {
		wire(sub, t)
	}
	if c.Run != nil && c.RunE == nil {
		run := c.Run
		c.Run = nil
		c.RunE = func(cc *cobra.Command, args []string) error {
			run(cc, args)
			return nil
		}
	}
	if c.RunE == nil || c.Annotations[wiredAnnotation] == "1" {
		return
	}
	runE := c.RunE
	c.RunE = func(cc *cobra.Command, args []string) error {
		state := t.run
		state.command = commandName(cc)
		state.err = nil
		err := runE(cc, args)
		state.err = err
		var usage UsageError
		if errors.As(err, &usage) {
			return err
		}
		return nil
	}
	if c.Annotations == nil {
		c.Annotations = map[string]string{}
	}
	c.Annotations[wiredAnnotation] = "1"
}

// printUsage writes a usage error in fang's place, pointing at the failing
// command's help.
func printUsage(t *Tool, command string, w io.Writer, err error) {
	help := t.Name + " --help"
	if command != "" && command != t.Name {
		help = t.Name + " " + command + " --help"
	}
	fmt.Fprintf(w, "%s: %s\nRun '%s' for usage.\n", t.Name, term.CleanLine(err.Error()), term.CleanLine(help))
}

// hasDescribe reports whether --describe is among the arguments before --.
func hasDescribe(args []string) bool { return hasSwitch(args, "--describe") }

// argsAfterDescribe removes --describe from before --.
func argsAfterDescribe(args []string) []string {
	var out []string
	for i, arg := range args {
		if arg == "--" {
			return append(out, args[i:]...)
		}
		if arg != "--describe" {
			out = append(out, arg)
		}
	}
	return out
}

// hasSwitch reports whether one of names is an argument before --.
func hasSwitch(args []string, names ...string) bool {
	for _, arg := range args {
		if arg == "--" {
			return false
		}
		if slices.Contains(names, arg) {
			return true
		}
	}
	return false
}

// positional returns the words that name commands, skipping flags and the
// values of known value-taking flags.
func positional(args []string, root *cobra.Command) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			return append(out, args[i+1:]...)
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			out = append(out, arg)
			continue
		}
		if root == nil {
			continue
		}
		name, _, hasValue := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		if hasValue {
			continue
		}
		if f := root.PersistentFlags().Lookup(name); f != nil && f.NoOptDefVal == "" {
			i++
		}
	}
	return out
}

// argsAfterName returns the arguments after the command word name, skipping
// the tool's own global flags and their values. The first word that is not a
// flag value must be the command, so a flag's value can never name it.
func argsAfterName(args []string, name string, root *cobra.Command) []string {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 < len(args) && args[i+1] == name {
				return args[i+2:]
			}
			return nil
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			if arg == name {
				return args[i+1:]
			}
			return nil
		}
		flag, _, hasValue := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		if hasValue {
			continue
		}
		if f := root.PersistentFlags().Lookup(flag); f != nil && f.NoOptDefVal == "" {
			i++
		}
	}
	return nil
}
