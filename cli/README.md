# cli

`cli` is the shared command layer on cobra and fang. A tool describes each
entry once as a `*cobra.Command`; `cli.Run` generates help, `--describe`,
`help --json`, version, completion and `<tool>-<name>` extension dispatch
from that tree.

```go
tool := &cli.Tool{
    Name: "scan", Summary: "Read scans", Version: "dev",
    SchemaVersions: map[string]int{"item": 2},
    Commands: []*cobra.Command{readCommand()},
}
os.Exit(cli.Run(ctx, tool, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
```

An entry puts its pipeline metadata in annotations: `input`, `output`,
`roles`, `reads` and `emits`, each as the protocol defines them. Its
`Short`, `Use` and `Example` supply the summary, synopsis and usage forms;
its `RunE` does the work. `Globals` registers the tool's own persistent
flags; the root already defines `--json`. Commands return `cli.Usagef` for
a usage error, `cli.ErrProblems` after writing problems, or
`cli.Exit(code, err)` for another code.

`Run` answers `--describe` for the tool and every built-in entry before
cobra validates arguments, so a description never reads stdin or does work.
`help --json` writes `command` records for the built-ins and for the
extensions on `PATH`; `help` with no argument draws fang's root help.
`completion` prints cobra's script, and `__complete` asks extensions for
their own completions. A command that is not built in is handed to
`<tool>-<name>` with its arguments untouched; incompatible extensions still
run, after a warning. Built-ins always win over an extension of the same
name.

Extensions are discovered and described on each tree build. Their
`--describe` answers and requirements are bounded and checked by the
`extension` package; `<TOOL>_BIN` is set for extension callbacks. Discovery,
describe, cache and compatibility are that one package, so report is a thin
adapter and every tree behaves the same.

Extensions are trusted code: they run with the user's permissions. The root
help and an extension's help show `extension.Trust`, and running one prints
the same warning once. No sandbox is claimed; built-ins are the only code the
tool has checked.

One `Tool` runs one process at a time: its command entries are wrapped once
and remember the current run. Build the commands afresh for a new process,
as command-line tools do.

`cli` imports `term`, so a tool built on it links the terminal stack. The
measured weight and the S29 no-split decision are in
[`../term/README.md`](../term/README.md#composition-s29).
