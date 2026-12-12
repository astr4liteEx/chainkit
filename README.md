<div align="center">

# chainkit

**Shared Go packages for the suite's records, commands and terminal views**

[![CI](https://github.com/astr4liteEx/chainkit/actions/workflows/ci.yml/badge.svg)](https://github.com/astr4liteEx/chainkit/actions/workflows/ci.yml)
![Go 1.27](https://img.shields.io/badge/go-1.27-00ADD8?logo=go&logoColor=white)
![Linux](https://img.shields.io/badge/platform-linux-lightgrey)
[![License: MIT](https://img.shields.io/badge/license-MIT-yellow.svg)](LICENSE)

[Overview](#overview) • [Install](#install) • [Quick start](#quick-start) • [Commands](#commands) • [Records](#records) • [Extensions](#extensions) • [Settings](#settings) • [Exit codes](#exit-codes) • [Recipes](#recipes) • [Development](#development) • [License](#license)

</div>

## Overview

chainkit is the shared Go library behind the suite's command-line tools. It owns the JSON Lines record contract, the shared record kinds, command dispatch, extension discovery, CPE parsing, and the terminal and TUI layers. It is a library: it ships no command, no archive and no manifest row.

chainkit is part of the [suite](https://github.com/astr4liteEx/suite). report, report-tui, report-plugins, scanparse, knowledgebase, prosecheck, assetlist, assetcheck and sources build on it.

- **One record contract.** `record` reads and writes JSON Lines, keeps unknown members, passes upstream problems through and defines the shared `problem`, `command`, `version`, `observation`, `host`, `service` and `component` kinds.
- **One command layer.** `cli` turns a cobra command tree into help, `--describe`, version, completion and `<tool>-<name>` extension dispatch, so every tool behaves the same.
- **One terminal look.** `term` draws safe text, tables, detail views, Markdown and compiler-style problems. `tui` holds the parts Bubble Tea interfaces share.
- **Two modules, one release.** The root module holds the shared packages. `tui` is a nested module, so command-line tools that import chainkit do not link Bubble Tea.

It is not a report format, a knowledge base, a scanner or an installer. Those belong to the tools. The rules are in [docs/protocol.md](docs/protocol.md) and [docs/style.md](docs/style.md); the practical guide is [docs/workflow.md](docs/workflow.md).

## Install

The first release is `v0.1.0`. Add the root module at its tag, and the nested TUI module at the `tui/` tag:

```sh
go get github.com/astr4liteEx/chainkit@v0.1.0
go get github.com/astr4liteEx/chainkit/tui@v0.1.0
```

The root tag is `v0.1.0` and the nested module tag is `tui/v0.1.0`. Both name the same commit. A `go.mod` records both as `v0.1.0`:

```go
require (
	github.com/astr4liteEx/chainkit v0.1.0
	github.com/astr4liteEx/chainkit/tui v0.1.0
)
```

Tools that use only the command-line packages need the root module. A tool with a Bubble Tea interface adds `tui`. For local development, point both modules at a checkout with `replace` directives. The release procedure is in [docs/release.md](docs/release.md).

## Quick start

This small filter reads JSON Lines from standard input and writes every record back unchanged:

```go
package main

import (
	"fmt"
	"os"

	"github.com/astr4liteEx/chainkit/record"
)

func main() {
	for rec, err := range record.Records(os.Stdin) {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		fmt.Println(string(rec.Raw))
	}
}
```

Build it in a new module and run it over an invented stream:

```sh
go mod init example.test/filter
go get github.com/astr4liteEx/chainkit@v0.1.0
go run . < records.jsonl
```

## Commands

chainkit has no command of its own. The root module provides packages; the nested module provides the TUI parts.

| Package | What it does |
| --- | --- |
| `record` | Reads and emits JSON Lines, edits members, decodes shared kinds and carries problem records. |
| `extension` | Discovers `<tool>-<name>` programs on `PATH`, asks for `--describe`, caches the answer and checks compatibility. |
| `cli` | Builds help, `--describe`, `version`, completion and extension dispatch on cobra and fang. |
| `cpe` | Parses CPE names and derives the one product key every consumer uses. |
| `term` | Draws safe terminal text, tables, detail and reading views, Markdown and diagnostics. |
| `tui` | Nested module: themes, keys, lists, forms, tables, the palette and copy helpers for Bubble Tea views. |

## Records

Every record is one JSON object per line. A trimmed shared `observation`:

```json
{"kind":"observation","schema_version":1,"scanner":"nmap","check_id":"tls-1.0","title":"TLS 1.0 accepted","target":{"host":"www.example.test","port":443,"protocol":"tcp"},"severity":"medium"}
```

- `kind` names the schema and its owner. A tool changes only the members it owns.
- `schema_version` is the kind's integer version. A reader refuses a version it does not know.
- `target` holds the host, address, port, protocol and URL when the scanner has them.
- `severity` is `critical`, `high`, `medium`, `low` or `info`.
- `x-*` members belong to an extension and survive a round trip unchanged.

`Problem`, `Command` and `VersionInfo` are the shared record types in `record`. The schemas are in `schema/`; the version rules are in [docs/protocol.md](docs/protocol.md).

## Extensions

An extension is a separate `<tool>-<name>` program on `PATH`, run as `<tool> <name>`. `extension` discovers it, asks for its single-line `--describe` answer, caches that answer and checks its requirements against the host's advertised versions. `cli` gives built-ins precedence, warns once when an extension is incompatible, and still runs it.

Extensions are trusted code. They run with the user's own permissions, and chainkit claims no sandbox. Install and run only code you trust. The shared statement is in `extension.Trust` and the host help.

## Settings

chainkit has no settings file and no environment variables of its own. Each tool reads `$XDG_CONFIG_HOME/<tool>/config.yaml` under its own precedence rules; chainkit never reads another tool's config.

## Exit codes

chainkit ships no executable, so it has no exit codes of its own. Tools built on `cli` use the shared outcomes:

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Problems in the input or the data; the tool did what it could |
| 2 | Usage error: wrong flags or arguments |
| 3 | Could not do the work, so the output says nothing about the input |

## Recipes

**Pass unknown kinds through byte for byte.** Read with `record.Records`, change only the kinds you own, and write `Rec.Raw` back for everything else.

**Decode only at a version you know.** Call `Rec.Decode` with the versions the reader understands; a missing `schema_version` means 1.

**Derive one product key.** Use `cpe.ProductKey` for both the knowledge base and the source platform, so a product has one key everywhere.

## Development

Go 1.27. From a checkout:

```sh
scripts/check.sh
```

The shared check runs shellcheck, the packaging tests, the conformance runner's own tests, the shared schema tests, the Go tests and the nested TUI tests. It needs no sibling checkout.

`scripts/check-dev.sh` adds the sibling tool pipelines and needs a checkout of each consumer, Python 3.9 or newer with `jsonschema` 4.25.1, and jq 1.7 or newer. It builds scanparse, knowledgebase, report, assetlist and assetcheck into a sibling `bin/` and runs the chains in `chains/`. It uses checked-in fixtures, an ephemeral loopback fake knowledge base, and temporary directories; it never runs a real scan.

## License

MIT. See [LICENSE](LICENSE).
