# New tool template

This is a working chainkit tool, not a sketch. It has one `filter` command
that reads JSON Lines and writes them back unchanged, the command metadata
the conformance runner checks, and its own tests. Use it as the starting
point in style.md §15.3.

## Make a tool

From a new repository beside `chainkit`:

```sh
chainkit/template/scripts/new-tool.sh /path/to/tools/scan example.test/scan scan
```

The arguments are the target repository, its Go module path, and the command
name. If the name is omitted, the target folder's name is used. The script
copies this template, renames `cmd/__TOOL__`, fills in the placeholders, and
adds a `replace` for the local chainkit checkout. Then:

```sh
cd /path/to/tools/scan
go mod tidy                 # if the local module cache needs it
scripts/check.sh
chainkit/conformance/conformance.py .tmp/scan --spec conformance/spec.json
```

The last command is what chainkit's own `test_template.py` runs against a
freshly generated copy. It must exit 0 with no failures and no blocked
checks. `scripts/check.sh` runs it too when a sibling `chainkit` checkout or
`CHAINKIT_CONFORMANCE` is available.

## What to fill in

- `internal/app/app.go`: the tool summary, release version and every kind the
  tool owns in `SchemaVersions`. `cli` already advertises `command`,
  `version` and `problem`.
- `internal/app/filter.go`: replace the pass-through with the work. Change
  only the kinds the tool owns, with `record.SetMember`; forward every other
  record from `Rec.Raw` unchanged. Keep the upstream-problem handling and
  the delayed `input` problems: they are the P1.6, P3.2 and P3.3 promises.
- `conformance/spec.json` and `testdata/`: a fixture case for every command
  that reads records or a source format. The generated filter case shows the
  minimum.
- `schema/`: one JSON Schema per kind the tool owns (protocol P8.1), and
  claim the kind names before writing them.
- `README.md`, `GLOSSARY.md`, `docs/adr/` and the release scripts from
  chainkit's `scripts/` and reusable workflows.

Placeholders in this directory are `__TOOL__` (the command name),
`__MODULE__` (the Go module path) and `__CHAINKIT__` (the local chainkit
path, written by the script). Never commit a generated repository with one
left in place.
