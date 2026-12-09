# Terminal drawing

This package implements [the terminal design](../docs/design/terminal.md):
safe text, screen-cell widths, colours, tables, detail and reading views,
markdown and compiler-style problems. It draws records through the shared
`record` package; it does not define record or problem types.

The caller decides each stream's capabilities once and passes them in:

```go
st := term.DetectOS(os.Stdout) // or term.Detect(w, getenv) in tests
out := term.NewOutput(os.Stdout, os.Stderr, st, term.Options{
	Tables: cli.IsTerminal(os.Stdout) && !jsonFlag,
	Kinds:  term.SharedKinds(),
})
for rec, err := range record.Records(os.Stdin) {
	// ...
	out.WriteRecord(rec)
}
err := out.Flush()
```

Use `term.Plain` for a pipe or `TERM=dumb` (no escape sequences),
`term.Attributes` for a terminal with `NO_COLOR` (bold and faint stay), and
`term.Color` for a terminal with colours. `Options.Tables` is the separate
decision to draw tables rather than pass records through (T1.4). A width of
zero means unknown, not 80: nothing is wrapped or cut. `NewOutput` buffers
tables until `Flush`, prints problems to stderr as they happen, and treats a
closed pipe as a quiet end (S4.5). It is safe to `Flush` repeatedly for a
streaming command.

`KindTable` gives a kind's columns and optional one-record detail view.
`Column.Value` receives plain decoded data (`json.Number` keeps a number as
written); its result is cleaned before drawing. `SharedKinds` covers chainkit's
own kinds, and a tool appends its kinds in table order.

Data drawn through the record, table, detail and diagnostic helpers is cleaned
for terminal safety. The exceptions are explicitly pre-styled input:
`ReadingView.Record` facts and `Detail.Line`; clean data put there yourself.
Cleaning is **not secret redaction**: use `SecretPreview` (T9.6) rather than
drawing a secret. `CellWidth` and `Cut` take unstyled data, not a string
containing the package's own escape sequences.

Run `go test ./term` with Go 1.27. The records and their byte-exact goldens are
in `testdata/`: tables, a detail view, a reading view and diagnostics at widths
100, 80, 60, 40 and unknown, each in plain and colour. PTY and environment
tests cover the width decision, `NO_COLOR`, `TERM=dumb`, a pipe and a closed
pipe.
