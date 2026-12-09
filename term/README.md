# Terminal drawing

This package implements the schema-independent text, colour and markdown
parts of [the terminal design](../docs/design/terminal.md). Record-driven
tables, details and problem views still need the shared record APIs.

The caller decides the output stream's capabilities once and passes them in:

```go
style := term.Style{Mode: term.Color, Width: width}
fmt.Println(style.Markdown(document))
```

Use `term.Plain` for a pipe or `TERM=dumb`, `term.Attributes` for a terminal
with `NO_COLOR`, and `term.Color` for a terminal with colours. A width of zero
means unknown, not 80: nothing is wrapped or cut. The package does not inspect
the environment or query a terminal.

All data passed to the public drawing and text functions is cleaned for
terminal safety. Cleaning is **not secret redaction**: a caller must omit
secrets or supply an approved preview before drawing them. `CellWidth` and
`Cut` take unstyled data, not a string containing the package's own escape
sequences.

Run `go test ./term` with Go 1.27. The input record and byte-exact markdown
goldens are in `testdata/`, including colour and plain versions at five
widths. The remaining record views and end-to-end terminal tests are not
implemented yet.
