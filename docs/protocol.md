# Chainable tools

Status: **draft** (2026-11-19). Generalised from rpt's plugin protocol (`util/rpt/docs/plugin-protocol.md`) so that separate tools (rpt, nessie, the KB tool, later scanner tools) can be chained in one shell pipeline without knowing about each other. Open points are marked **Open** at the end.

A tool following this page is a standalone Linux program that reads and writes **records** as JSON Lines. Tools never import each other; they agree only on this page and on the record schemas each one publishes.

```sh
set -o pipefail
nessie items scan.nessus | kb attribute | rpt scope match | rpt findings add
```

## 1. Records

- **JSON Lines**: UTF-8, one JSON object per line, LF line ends (accept CRLF on input). Blank lines are skipped.
- Every record has a **`kind`** member naming its schema.
- **Each kind has exactly one owner**: the tool that defines its schema and publishes it. Other tools may read and emit it but never redefine it.
  - rpt owns `finding`, `scope`, `problem`, `report`, `severity`, `section`, `verb`, `location`, `version`.
  - A tool's own kinds are prefixed with its domain: `nessus-item`, `nessus-host`, `kb-entry`. An unprefixed name is reserved for kinds meant to be shared by every tool (today only rpt's).
- **Unknown members are kept.** A tool that changes a record changes only the members it owns and writes every other member back unchanged, so newer fields survive older tools.
- Records carry **`schema_version`** (an integer, per owning tool) when the shape may change incompatibly. A reader refuses a version it doesn't know rather than guessing.
- **Lines up to 16 MiB.** A longer line, invalid JSON, or JSON that isn't an object is a **malformed line**: report it on stderr with its line number, drop it, keep reading, and exit 1 at the end.

## 2. Streams and filters

A tool takes one of three positions in a pipeline:

| Role | Reads | Writes |
| --- | --- | --- |
| **source** | a file, a service or nothing | records |
| **filter** | records | records |
| **sink** | records | a file, a service or a changed store |

A filter **passes through, byte for byte, every record it doesn't handle**: other kinds and objects with no `kind`. That is what lets a chain mix kinds from several tools.

## 3. Output

- **stdout carries records only.** JSON Lines when stdout is a pipe or a file, or when `--json` is given; a human table is allowed on a terminal.
- **stderr carries messages**, one per line: `<program>: <path>:<line>:<column>: <message>`. Put `warning: ` before the message for warnings, and leave out whatever isn't known.
- **Problems go both ways** (decided 2026-11-26, following rpt ADR 0011). Each problem is an rpt `problem` record on stdout, after the good records and with `command` set to the tool's name, and also a stderr line. A writer or sink that reads an error-level `problem` on stdin changes nothing, passes the problems on, and exits 1. Filters pass problems through.
- **Write each record as one complete line**, so a crash leaves at most one cut-off line.

## 4. Exit codes

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Problems in the input or the data; the tool still did what it could |
| 2 | Usage error: wrong flags or arguments, and only that |
| 3 | Couldn't do the work (a backend missing or failing, a timeout, a file changed during a write), so the output says nothing about the input |

The house style for everything else (command line, terminal output, extensions, settings, testing, release, docs) is in [cli-tools.md](cli-tools.md).

## 5. Describing itself

Given `--describe` as its only argument, a tool (and each subcommand that is a pipeline stage) prints one JSON object on one line and exits 0 within 2 seconds, with no other effect:

```json
{"summary":"Group a .nessus scan's results by Nessus plugin","usage":"nessie items <scan.nessus>","version":"0.1.0","input":"xml/nessus","output":"records","roles":["source"]}
```

- `summary` is required.
- `input` and `output` take `records` or `<format>[/<tool>]` in lowercase, such as `xml/nessus` or `jsonl/nuclei`. Reuse a name another tool already uses for the same data.
- `roles` is a subset of `source`, `filter`, `sink`, `checker` and `writer` (rpt's meanings). List every role the tool or subcommand can take: `nessie items` is a source given a file and a filter on stdin, so it lists both.

This is the same answer rpt expects from an `rpt-<verb>` plugin, so any tool can also be put on `PATH` as `rpt-<verb>` (by symlink or wrapper) and show up in `rpt verbs`.

## 6. Settings and state

- **No shared config file.** Each tool reads its own: `$XDG_CONFIG_HOME/<tool>/config.yaml` (default `~/.config/<tool>/`). Data the tool owns (caches, a KB) goes under `$XDG_DATA_HOME/<tool>/`.
- **Precedence:** built-in defaults, then the user file, then a per-project file if the tool has one, then environment variables, then flags. A later layer replaces a single value and adds to a list.
- **Secrets** (API keys) come from environment variables or a file named by a flag. They never come from argv, which other users can see in `ps`, and are never written to stdout.
- A tool never reads another tool's config or data files. If it needs something another tool knows, it calls that tool, or the user pipes it in.

## 7. Behaving well in a pipeline

- **Every wait ends on its own.** Network calls and child processes have timeouts, because a hang stalls the whole chain.
- **On any failure, exit non-zero.**
- Document in each tool's usage that chains should run with `set -o pipefail`, and that an import should go through a file when a partial run would hurt: `tool-a < in > out.jsonl && tool-b < out.jsonl`.
- **Input files are untrusted.** Parsers refuse XML DOCTYPE and ENTITY declarations, never follow paths out of their working area, and cap sizes.

## 8. Repository shape

Each tool repository has:

- `README.md`, with its commands, records in and out, and an example chain;
- `schema/<kind>.schema.json` for every kind it owns (JSON Schema 2020-12, `additionalProperties: true`);
- `GLOSSARY.md` and `docs/adr/` for domain terms and hard-to-reverse decisions;
- `CLAUDE.md`, pointing agents at the issue tracker (`.scratch/<effort>/`, local markdown) and the domain docs;
- releases as static Linux binaries: `<tool>_<version>_linux_<arch>.tar.gz` plus `SHA256SUMS`.

## 9. One tool per data source

A tool owns **one** source of data (one scanner, one store, one format family) and knows it deeply. It knows nothing about the tools before or after it in a chain. nessie is the reference: it handles Nessus scans only, and nmap or nuclei handling goes in sibling tools, not in nessie.

A new scanner tool follows the same shape:

- **Name:** a short standalone name of its own (nessie for Nessus), not `rpt-<verb>`. Adding it to rpt is an optional symlink.
- **Scope:** it reads its scanner's output (and later, perhaps, the scanner's API), and emits records. It never correlates to a knowledge base, builds report findings, or writes another tool's store. Those jobs belong to the tool downstream.
- **Kinds:** its own data goes in kinds prefixed with the scanner's name (`nessus-…`, `nmap-…`, `nuclei-…`), each with a published schema. Where a shared kind fits, it also emits that kind, such as rpt's `scope` for hosts. It never invents a near-copy of a shared kind.
- **Stable keys:** every record carries the scanner's own stable identifiers (Nessus plugin ID, nuclei template ID, nmap script ID). Names and wording change between scanner versions, so downstream tools key on these IDs and never on display names.
- **Raw and grouped:** a scanner tool should offer both a raw stream (one record per thing the scanner reported) and the groupings that scanner's data invites. Downstream tools can always regroup the raw stream themselves.
- **Language:** this page sets no language. Pick whatever suits the tool. A Go or Rust static binary is easiest to ship, but the contract is the records, not the code.

## Open

- **Shared kinds beyond rpt's.** Should scanner tools emit a common kind, such as an `observation` (scanner, check ID, target, evidence), that the KB tool consumes without knowing the scanner? nessie has settled its own side (2026-11-19): it emits its own `nessus-*` kinds, whose shape it owns, plus rpt's `scope`. Whether a shared kind should exist is for the KB tool and this page to decide.
- **Where schemas are published.** Should they be in each repository only, or collected here too?
- **Does rpt's plugin protocol point here?** Should it point to this page as its parent once the page settles?
- **Go helper.** Should a small shared Go module (record reader, stderr format, `--describe`) be extracted from rpt's `sdk`, or should each tool copy the hundred lines it needs?
