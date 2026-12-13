# Writing CLI tools

This is the target house style for the tools rebuild, owned by chainkit.
Existing tools may not yet implement every rule. The record protocol is in
[protocol.md](protocol.md); where the pages overlap, the protocol is the
contract and this page adds the house style. Rules have stable IDs beginning
with **S**; a conformance failure can name the rule it checks.

A conforming tool is a small Linux program. It does one job well, reads files or stdin, writes JSON Lines records to stdout and messages to stderr, and other programs can extend it without changing its code.

Words used below:

- **tool**: the program (`scanparse`).
- **command**: what follows the tool's name (`scanparse items`, `report finding get`).
- **extension**: a separate `<tool>-<name>` program that the tool runs as `<tool> <name>`.
- **backend**: an existing program that the tool wraps (Vale inside prosecheck).

## 1. Scope

- **S1.1** **One job, one data source.** A tool owns one format family, one store or one kind of check, and knows it deeply. It knows nothing about the tools before or after it in a chain (protocol §9).
- **S1.2** **Keep the core small.** The binary does only what needs the format's parser, the tool's identity rules or real performance. Views, filters and integrations are extensions or downstream tools. Precedents: report ADR 0002 ("the core only defines and enforces the format") and scanparse ADR 0002 ("a thin converter plus extensions").
- **S1.3** **Lossless when converting.** A converter keeps every value its source has, such as scanparse's `elements` and `properties`. Anything the tool drops, no extension can recover. When something is too big to include by default, offer it behind a flag (`--output`) instead of leaving it out.
- **S1.4** **No hidden state.** A tool never runs git, keeps nothing it doesn't document, and never reaches the network except through an explicit command (`prosecheck setup`).
- **S1.5** **A library too, where it makes sense.** When other programs will embed the work, put the logic in importable packages and keep `main` thin. prosecheck's checks are Go packages, and report-plugins are thin adapters over them.

## 2. Command line

### Grammar

- **S2.1** Use `tool <verb> [flags] [args]` for a tool with a handful of operations (scanparse, prosecheck). Use `tool <noun> <action> [id...]` once there are several kinds of thing, each with the same operations (report ADR 0009).
  - **S2.2** Nouns are singular: `finding`, not `findings`.
  - **S2.3** The actions are `get`, `add`, `set`, `unset` and `remove`. Each noun takes the ones that mean something for it, so a gap shows up as an empty cell in a table.
  - **S2.4** `get` with no IDs gives every item.
- **S2.5** Give each thing one name. No aliases, compatibility layers, deprecation periods or plural forms.
- **S2.6** Without a reserved flag, the bare tool name prints usage to **stderr** and exits 2. A bare noun, or an action the noun doesn't have, prints that noun's usage and exits 2.
- **S2.7** An unknown command that isn't an extension on `PATH` exits 2 with a hint: `unknown verb x: not built in, and no scanparse-x on PATH (see scanparse help)`.

### Flags

- **S2.8** Flags are GNU-style. Long flags are `--flag`, `--flag value` and `--flag=value`. The only short flag is `-h`, unless a short flag is truly common, like `-i` for "ignore case". There are no single-dash long flags.
- **S2.9** Flags may come before, between or after arguments. `--` ends the flags. `-` is an argument meaning stdin, and may be given once.
- **S2.10** The exception is a command whose arguments after an ID are values that may start with `-`, such as `report finding set`. Its flags go before the ID, and one of its own flags among the values is refused, not written.
- **S2.11** Lists are written as repeatable flags (`--word a --word b`), comma lists (`--only lint,spell`), or both. Say in the usage text which form a flag takes.

### Reserved flags and commands

Every tool and every command in it answers these where applicable. Help,
description, version and completion requests do no work and do not read
stdin; `--json` modifies a command's output.

| Rule | Flag or command | Behaviour |
| --- | --- | --- |
| **S2.12** | `--help`, `-h` | Usage and a description, as text on **stdout**. Exit 0. |
| **S2.13** | `--describe` | One JSON line describing the bare tool or the named command (protocol §5). Exit 0 within 2 s, with no other effect. |
| **S2.14** | `--json` | JSON Lines on stdout even when stdout is a terminal. |
| **S2.15** | `help [command]` | Lists the built-in commands, then the extensions on `PATH`, each described the same way. With a command name, prints that command's help. `--json` makes the list `command` records. |
| **S2.16** | `version`, `--version` | The tool's version, plus its record schema versions and any pinned backends. `--json` gives a `version` record. |
| **S2.17** | `__complete <args> <word>` | Shell completion in cobra's format (report plugin protocol). Optional, but required once the tool has IDs or names worth completing. |

Where they fit, use these names for these meanings:

| Rule | Flag | Meaning |
| --- | --- | --- |
| **S2.18** | `--dry-run` | Check and print exactly what a write would do, and change nothing. |
| **S2.19** | `--yes` | Confirm a destructive action without a terminal. |
| **S2.20** | `--force` | Leave dangling what a refused change would break. |
| **S2.21** | `--cleanup` | Remove what a refused change would break. |
| **S2.22** | `--strict` | Warnings also make the exit code 1. |
| **S2.23** | `--if-rev` | Refuse a write if the item has changed since it was read. |
| **S2.24** | `--min-severity` | Drop records below a level while reading. |
| **S2.25** | `--config <file>` | A settings file laid over the user's file. |
| **S2.26** | `--name <path>` | The path that messages give for stdin. |
| **S2.27** | `--out <path>` | Where a renderer or exporter writes. Commands that emit records use `>`. |
| **S2.28** | `--quiet` | No warnings or progress on stderr. Errors still show. |
| **S2.29** | `--timeout <duration>` | Limit for each network call or child process. |
| **S2.30** | `--plain` | One main target per line, for output to third-party tools only (protocol P3.7). |

### One cobra command per entry

**S2.31** Use cobra and fang for commands and help, with one cobra command per entry.
The command's name, summary, usage, input, output, roles, flags, notes and
run function are kept together. Generate help, `--describe`, the `help`
listing and completion from that entry, so they cannot drift apart.

## 3. Input

- **S3.1** **Files, or stdin when none are named.** Messages give each path as the user wrote it.
- **S3.2** **Don't block on a terminal.** When stdin is a terminal and no files are named, print a one-line usage hint and exit 2 instead of waiting: `no input: name a scan, or pipe records in`.
- **S3.3** **Detect, don't ask.** Work out what the input is from its first byte (`{` means records, `<` means XML) and its extension. Provide `--input <format>` only to override detection. A command that accepts both raw input and its own records (`scanparse items` takes a scan or a results stream) lists both roles in `--describe`.
- **S3.4** **No decompression or archive handling.** Users pipe it in: `zcat scan.nessus.gz | scanparse results`. Show this in the README.
- **S3.5** **Stream.** Process records as they arrive, at flat memory, whatever the input's size. Measure it: scanparse's `scripts/check.sh --perf` converts a 400 MB synthetic scan and checks the time and peak memory. Hold data only when the job needs it, as `diff` holds the older scan, and state the cap and what it counts in the help text (protocol P1.7).
- **S3.6** **Filter early.** A cheap filter that most users want, such as `--min-severity`, is applied while parsing, before anything is built.
- **S3.7** **Input is untrusted.** Follow protocol §7. Refuse XML DOCTYPE and ENTITY declarations, cap line and file sizes (16 MiB lines, and stated caps on retained data, such as evidence), never follow a path out of the working area, and treat every string as data, not as something to run.
- **S3.8** **Read records leniently.** Accept CRLF, skip blank lines, and report a malformed line with its line number as an `input` problem on both streams, then carry on (protocol P1.1 and P1.6).
- **S3.9** **Plain host input.** A command that takes hosts accepts bare lines as well as records (protocol P3.6).

## 4. Output

### stdout

- **S4.1** **Records only.** Write JSON Lines when stdout is a pipe or a file, or when `--json` is given. Never write progress, banners or "done" lines to stdout. `--plain` is the boundary exception in protocol P3.7.
- **S4.2** **Draw tables on a terminal.** On a TTY, the same records are drawn as tables. The cleanest way, used by scanparse and report, is for the command to always produce JSON Lines and for one shared renderer to draw them when stdout is a terminal. A `<tool> table` command draws any records piped to it, so `tool x | jq … | tool table` looks like the built-in output.
- **S4.3** **Deterministic.** The same input gives the same bytes. Members come out in a fixed order, in the order the tool builds them, not hash order (`serde_json`'s `preserve_order`; Go structs). Sort wherever the source's order isn't meaningful.
- **S4.4** **One complete line per write**, so a crash leaves at most one cut-off line.
- **S4.5** **Ignore a closed pipe.** `tool | head` is normal use. Flush at the end, and treat EPIPE as a quiet exit, not an error message.
- **S4.6** **Help text goes to stdout when it was asked for, and to stderr after a usage error.**

### stderr

- **S4.7** **Messages, one per line:** `<tool>: <path>:<line>:<column>: [warning: ]<message>`. Leave out whatever isn't known (protocol §3). Keep the helper that writes them in one place and have it record whether an error was reported.
- **S4.8** **On a terminal, show problems compiler-style**, as report and prosecheck do. That means `error[rule] message`, then `--> path:line:col`, then the source line with carets under the span, then totals such as `1 error, 1 warning`.
- **S4.9** **Say why in one line.** Each message names the thing, the rule and the fix where one exists: `cargo-audit not installed (cargo install cargo-audit)`.

### Styling

How the rules below are drawn — colours, severities, tables, detail views,
help, problems and widths — is described once in
[design/terminal.md](design/terminal.md), whose rule IDs begin with **T**.
chainkit's `term` package is its only implementation; a tool writes no escape
codes of its own. A tool that also serves a web view follows
[design/web.md](design/web.md), whose rule IDs begin with **W** and which
uses the same severity colours, state words and problem wording.

- **S4.10** Use the terminal's own colours (the 16 ANSI colours), not a fixed palette. Colour severities consistently across tools.
- **S4.11** `NO_COLOR` (set to anything non-empty) and `TERM=dumb` turn colour off and keep the layout. Piped output is never styled.
- **S4.12** Wrap prose at 80 columns, or at the terminal's width when it's narrower. Size tables to the terminal's width.
- **S4.13** **Escape control characters** that come from data (documents, scan output, messages) before showing them, so input can't control the terminal.
- **S4.14** **Never print a secret.** Show a preview instead (`q7Rz…(31 chars)`) or a hash. This applies to tables, stderr messages and problem messages taken from a backend.

## 5. Problems and exit codes

Problems follow report's model (report ADR 0011). This page makes that model
required for every tool; protocol §3 and §4 specify the shared contract.

- **S5.1** **Every new problem goes both ways.** It is a chainkit `problem` record on stdout, after the good records, and a line on stderr. When the terminal shows a table, only the stderr form appears. Use chainkit's schema and never redefine it. In `--plain` mode problems go to stderr only (protocol P3.7).
- **S5.2** **A problem names its `command`**, which is the tool's own name, and its `rule`. Never change the `command` of a problem passing through.
- **S5.3** **Prefix rule names with the check or area** (`spell/SpellCheck`, `secrets/github-pat`, `input`). Keep a backend's own rule names after the prefix, so users can look them up in its docs.
- **S5.4** **Levels are `error` and `warning`.** Warnings never change the exit code, except under `--strict`.
- **S5.5** **Upstream errors stop sinks and renderers.** Every command reading records passes upstream problems through unchanged. A sink or renderer reads to the end before changing anything; on an upstream error it changes and renders nothing and exits 1. Filters, converters and other commands exit by their own result (protocol P3.3 and P3.4).

| Rule | Code | Meaning |
| --- | --- | --- |
| **S5.6** | 0 | Success. Warnings may have been reported. |
| **S5.7** | 1 | Problems in the input or the data, or in what was asked for (an unknown ID, a missing file, a declined confirmation). The tool still did what it could. |
| **S5.8** | 2 | Usage error, and only that: wrong flags or arguments, no input on a terminal, or `remove` without `--yes` off a terminal. |
| **S5.9** | 3 | The tool couldn't do the work, so its output says nothing about the input: a backend missing or failing, a timeout, unreadable settings, or a file that changed during a write (run the command again). Say why in one stderr line. |
| **S5.10** | 126 | Reserved for a dispatcher whose extension couldn't be started. |
| **S5.11** | 128+n | An extension was killed by signal n. Pass it through. |

- **S5.12** An extension's exit code passes through `tool <extension>` unchanged.
- **S5.13** **Make outcomes testable with jq, not exit codes.** A command whose output is the answer exits 0 whatever it found. For example, `scanparse diff` exits 0 whatever changed, and users test it with `jq -e`.
- **S5.14** Define the codes once as named constants (`exit::USAGE`, `problems.ExitUsage`) and never write the bare numbers in code.

## 6. Extensibility

**S6.1** The first four approaches below are ways to extend a tool, in order of preference. Pick the first one that works. Libraries and SDKs support those approaches.

### 6.1 Downstream tools and jq

**S6.2** Because records are lossless and documented, most new views need no code in the tool: `scanparse results … | jq …`. Put the common ones in the README's **Recipes** section. Add a feature to the tool only when jq can't do the job in reasonable memory (`group_by` over hundreds of MB) or when every user would otherwise write the same thing.

### 6.2 `<tool>-<name>` executables on `PATH`

This is git-style dispatch, the same protocol as report's plugins:

- **S6.3** **Lookup.** `tool <name>` runs the built-in if there is one. Built-ins always win. Otherwise it runs the first `tool-<name>` in `PATH` order. Skip empty and relative `PATH` entries, which would run whatever is in the current folder. Names are lowercase letters, digits and hyphens.
- **S6.4** **Pass everything.** Once the command name is found, every later argument belongs to that command, including `--version`, `--help` and `--json`. Arguments pass byte for byte, without the name. The extension gets stdin, stdout and stderr, and its exit code passes through. Set `<TOOL>_BIN` to the tool's own absolute path, so the extension calls back into the same version (`SCANPARSE_BIN`, `REPORT_BIN`).
- **S6.5** **Standalone.** An extension also works when run directly, with no `<TOOL>_*` variables set. It falls back to `tool` from `PATH`.
- **S6.6** **Discoverable.** Every extension answers `--describe` and `--help`. `tool help` lists the built-ins, then the extensions with their summaries, and marks an extension that a built-in shadows.
- **S6.7** **Tables for free.** On a terminal, an extension whose `--describe` says `"output":"records"` runs as the tool's child, and the tool draws its records as tables. For `--json`, `--help`, `--version` or `--describe`, or off a terminal, the tool `exec`s it instead; it still passes all command arguments unchanged.
- **S6.8** **Starter extensions** ship in `extensions/` and in the release archive's `bin/`. Write them in bash and jq (1.7 or later), with a shared `<tool>.jq` library that the release inlines. They follow the same skeleton: `set -uo pipefail`, a `VERSION` that the release stamps, `--describe`, `--help`, `fail <code> <message>`, a jq version check, and refusing a terminal stdin. `scanparse/extensions/scanparse-scope` is the template.
- **S6.9** **Extensions keep the tool's rules.** An extension reads the tool's data only through the tool. It never parses the tool's files itself (report ADR 0006). When an extension needs something every extension would want, that's a feature for the tool.

**S6.10** A tool that fits another tool's command set can also be installed under that tool's name: `ln -s scanparse ~/.local/bin/report-nessus`. Plan for this. It costs nothing when `--describe` is already correct.

### 6.3 Namespaced data

**S6.11** When a tool owns a store or a record that others annotate, reserve `x-<name>` for them. report uses `x-<plugin>` for config sections, frontmatter keys and scope columns, and `x-<plugin>-<kind>` for record kinds.

- **S6.12** The tool keeps and edits these values but never interprets them.
- **S6.13** An extension may declare a JSON Schema for its `x-` names, and the tool's validator checks them.
- **S6.14** Every record keeps the members it doesn't know about (protocol P1.4), and that rule is what makes this namespacing work.

### 6.4 User-supplied data files

**S6.15** Word lists, styles and rule sets live as plain files in the tool's config folder: `~/.config/prosecheck/styles/<Name>/`, `--words <file>`. A user's file never replaces a shipped one with the same name. prosecheck ignores a user style named `report` with a notice.

### 6.5 Libraries and SDKs

**S6.16** When extensions are expected in several languages, ship small SDKs that use only the standard library where possible, version them in step with the tool, and have them all run one shared set of conformance cases. A tool uses chainkit for records, problems, exit codes, `--describe`, extension dispatch and tables. It writes its own only where chainkit cannot do the job, and records why in an ADR.

## 7. Settings and state

On top of protocol §6:

- **S7.1** **Paths.** Config goes in `$XDG_CONFIG_HOME/<tool>/config.yaml` and data in `$XDG_DATA_HOME/<tool>/`, with the XDG defaults. A tool that runs as another tool's extension uses that tool's layout (`~/.config/report/plugins/<plugin>/`).
- **S7.2** **Format.** Use YAML, read with a library that keeps comments when the tool writes the file back (report ADR 0001).
- **S7.3** **Unknown keys are an error,** with the file, line and key, so a typo never passes silently. `x-` keys are the only exception, as places reserved for others.
- **S7.4** **Precedence.** Built-in defaults, then the user file, then the per-project or per-report file, then `--config`, then environment variables, then flags. Maps merge key by key. A list given in a later layer replaces the earlier one, unless a flag's help text says it adds to the list. Decode the merged settings over the defaults, then parse the flags.
- **S7.5** **Environment variables** are `<TOOL>_<NAME>`: `PROSECHECK_BACKENDS`, `REPORT_REPORT_DIR`. Document each one in the README.
- **S7.6** **Secrets** come from the environment or from a file named by a flag, never from argv. They are never printed.
- **S7.7** **Engagement and project data** (client, dates, titles) stay out of tools' stores. They come in as flags to whatever needs them (report ADR 0005).

## 8. Wrapping backends

When a tool wraps existing programs, as prosecheck does:

- **S8.1** **Pin each backend in one file.** A single `versions` file lists every backend's version and, per OS and architecture, its URL and sha256. Nothing else in the repository names a version.
- **S8.2** **`tool setup` downloads them.** It checks each sha256 and installs to `$XDG_DATA_HOME/<tool>/backends/<name>-<version>/`. This is the only time the tool uses the network.
- **S8.3** **Lookup order:** `<TOOL>_BACKENDS`, then the data folder, then `PATH`. A backend found on `PATH` with a different version gives a warning.
- **S8.4** **Isolate every run.** Copy the input into a temporary folder, run the backend with a scrubbed environment and a timeout, and never let its own config files (`.vale.ini`, `.gitleaksignore`) or environment variables change the result. Go through one function for this (`backend.Run`).
- **S8.5** **Translate its output.** Prefix the backend's rule names with the check, convert positions to 1-based byte columns, and mask anything sensitive in its messages.
- **S8.6** **A missing or failing backend means exit 3,** not a crash. In a run that uses several backends, the others still report.

## 9. Writing to a store

For tools that own files on disk, as report owns a report:

- **S9.1** **All or nothing.** Check every change before writing any. Stage the files, check that each target is unchanged since it was read, then commit. A write cut short (power loss, kill) is finished from a journal by the next run.
- **S9.2** **Never overwrite a concurrent save.** A file that changed between the read and the commit stops the write with exit 3 and nothing written.
- **S9.3** **Revs.** Records carry an opaque `rev`, and writes accept `--if-rev`. A stale rev is a `rev` problem with exit 1.
- **S9.4** **Keep the author's formatting.** Comments, quoting, line endings and key order stay as they were. Rewrite only the lines that change.
- **S9.5** **Refuse only what breaks something else** (report ADR 0008). A write checks that what it writes is well-formed. It refuses a change only when the change leaves a reference pointing at nothing, unless `--force` or `--cleanup` is given. Judging content against the rules is the validator's job.
- **S9.6** **Ask before destroying.** `remove` asks when stdin and stderr are terminals. Elsewhere it needs `--yes`, or it exits 2.
- **S9.7** **`--dry-run`** on every write prints exactly what the write would print, revs included.

## 10. Safety

- **S10.1** Never print a secret (§4). In tests, build provider-shaped tokens at run time and never commit them as literals, so the repository doesn't trip secret scanners.
- **S10.2** **Client data never enters the repository.** That includes scans, reports, logs and quotes from them. Test fixtures are hand-written or generated, with documentation addresses (`192.0.2.0/24`, `198.51.100.0/24`, `2001:db8::/32`) and `example.test` names. Say this in `AGENTS.md`.
- **S10.3** Every wait ends on its own: network calls, child processes and extensions' `--describe` all have timeouts (protocol §7).
- **S10.4** When running a downloaded or extracted file, don't run it from inside the folder it came in.

## 11. Language and code layout

- **S11.1** **Language.** Go is the default. The scan tool is written in Go, with one parser package per scanner. Use Rust for other throughput-bound work only after measuring it. Write extensions in bash and jq. Python doesn't ship as a tool binary. Record the choice in ADR 0001.
- **S11.2** **Dependencies.** Keep them few and pin them. Pin 0.x crates exactly (`quick-xml = "=0.42.0"`) and comment why. Use the standard library for JSON where it's good enough (Go's `encoding/json/v2`).
- **S11.3** **Thin `main`.** `main` gathers the streams, works out whether each one is a TTY, reads colour and width, calls `run` and exits with its code. Everything else is testable in-process:
  - **S11.4** Go: `func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int`
  - **S11.5** Rust: `pub fn run(args: &[String], io: &mut Io) -> i32`, where `Io` holds the streams and the TTY flags.
- **S11.6** **Layout.** Go: `cmd/<tool>/` for the CLI, top-level packages for the library, `internal/` for the rest. Rust: `src/main.rs`, `src/lib.rs`, `src/cli.rs` (the command table and flags), `src/verbs/<verb>.rs`, and one module each for records (`jsonl.rs`), messages (`diag.rs`), tables (`table.rs`) and extensions (`ext.rs`).
- **S11.7** **Comments** say why, in full sentences, and use the glossary's terms. Each package or module starts with a doc comment naming what it does and which convention section it implements.
- **S11.8** **Formatting.** Go: `gofmt`, `go vet`, `staticcheck`. Rust: `rustfmt` (`max_width = 120`, `use_small_heuristics = "Max"`) and `clippy -D warnings`. Pin the toolchain (`rust-toolchain.toml`, Go's `toolchain` line).

## 12. Testing

- **S12.1** **In-process command tests** call `run` with in-memory stdin, stdout and stderr, and check the exit code, the records and the stderr lines. Give each test a fresh `XDG_CONFIG_HOME`.
- **S12.2** **Golden files** live in `testdata/golden/<case>.jsonl` and `<case>.err`. `UPDATE_GOLDEN=1` rewrites them, and the diff gets reviewed. When another repository consumes the output, its golden files are checked too (prosecheck output changes show in report-plugins).
- **S12.3** **Schema tests** validate every record kind the tool emits against `schema/`.
- **S12.4** **Conformance checklist.** Run it on every command and extension:
  - [ ] **S12.5** `--describe` answers within 2 s, prints one line, has no other effect, and `jq -e .summary` passes.
  - [ ] **S12.6** A malformed input line gives an `input` problem on both streams with its line number and exit 1, and the other records still come out (unless an atomic sink or renderer refuses the input).
  - [ ] **S12.7** Records of other kinds pass through byte for byte (filters).
  - [ ] **S12.8** Unknown members survive on a record the tool changes.
  - [ ] **S12.9** It works with no `<TOOL>_*` or `REPORT_*` variables set.
  - [ ] **S12.10** Usage errors, and only usage errors, exit 2.
  - [ ] **S12.11** A terminal stdin with no files exits 2 without blocking.
  - [ ] **S12.12** `tool x | head -1` exits quietly.
  - [ ] **S12.13** Output is identical across two runs.
- **S12.14** **Backends in CI.** Tests fail, not skip, when a backend is missing under `CI=true`.
- **S12.15** **Performance.** A streaming tool has a `--perf` check on a large synthetic input (`scripts/gen-*.py`), asserting time and peak memory.

## 13. Repository and release

```
<tool>/
├── README.md  LICENSE (MIT)  GLOSSARY.md  AGENTS.md
├── docs/adr/NNNN-<decision>.md   docs/agents/   docs/demo/*.tape
├── schema/<kind>.schema.json     every kind the tool owns
├── extensions/                   starter extensions, if any
├── testdata/                     hand-written fixtures, golden/
├── scripts/check.sh  release.sh  install.sh
├── .github/workflows/ci.yml  release.yml
└── .scratch/                     issue tracker (local markdown, not shipped)
```

- **S13.1** **`scripts/check.sh` is CI.** CI only installs the tools and runs it, so running it locally is running CI. It runs formatting, lints, tests (with race detection in Go), a dependency audit (`govulncheck`, `cargo audit`), the shared chainkit conformance runner with the tool's spec, and a smoke test of the release binary. A missing audit tool fails the run instead of skipping.
- **S13.2** **One version identity.** Every tool is checkout-only until a named external consumer needs a module. A checkout build reports `dev`, or the documented interface version where a compatibility contract needs one. `release.sh` refuses to run on a dirty tree or off a `v*` tag and stamps that tag through `package_version_var`; the archive name, `version`/`--version` and `--describe` must all report the stamped value. `--snapshot` builds the same bytes without a tag. No documented `go install` path exists without a published module.
- **S13.3** **Static Linux binaries.** Build for `linux/amd64` and `linux/arm64` with `CGO_ENABLED=0 -trimpath` or the musl targets. Don't ship Windows or macOS builds.
- **S13.4** **Archives.** Name them `<tool>_<version>_linux_<arch>.tar.gz`. The version has no leading `v`: tag `v0.1.0` gives `scanparse_0.1.0_linux_amd64.tar.gz`. Each unpacks to one folder holding `bin/` (the tool and its extensions), `schema/`, `install.sh` (not executable, so gah doesn't install it; run it with `sh` or `bash`), `README.md` and `LICENSE`. Publish `SHA256SUMS` beside them.
- **S13.5** **Reproducible.** Build with `tar --sort=name --owner=0 --group=0 --numeric-owner` and no timestamps from the build machine, so building the tag again gives the same bytes.
- **S13.6** **Local release workflow.** In the checkout-only phase `release.sh` builds local archives only; no remote, push, tag, publish or release is part of the build. A future publishing workflow needs a named consumer and its own decision.
- **S13.7** **Install paths.** Document installing from a local release archive, or building from a checkout/workspace. Do not claim `go install`, `@latest`, pkg.go.dev or gah until the module or release is published; `install.sh` copies `bin/*` to `~/.local/bin`, or to a temporary `--prefix`.

## 14. Documentation

### README

**S14.1** Use this order: a centred title, a one-line bold tagline, badges (CI, language version, platform, licence) and a section nav. Then **Overview** (what the tool is, what it isn't, and three to five bold-lead bullets), **Install**, **Quick start** (a GIF and a copyable block), **Commands** (a table: command, reads, emits or does), **Input** and **Output**, or **Records** (a trimmed example record and each non-obvious member), **Extensions**, **Settings** (a full example file), **Exit codes**, **Recipes** and **Development**. Use GitHub alerts (`> [!NOTE]`, `[!IMPORTANT]`, `[!TIP]`, `[!WARNING]`) sparingly, for `set -o pipefail` and platform limits.

### Demos

**S14.2** Record GIFs with VHS from `docs/demo/*.tape`, with a `setup.sh` that builds invented data and a `common.tape` for shared settings. Re-record whenever output changes.

### GLOSSARY.md

**S14.3** Each term gets a bold name, a one- or two-sentence definition, and an `_Avoid_:` line listing the synonyms not to use and, in brackets, what those words mean instead. Use the same terms in code, docs, issues and test names. When two tools share a word, qualify it everywhere: in scanparse, "plugin" alone means an report plugin, so Nessus's are "Nessus plugins".

### ADRs

**S14.4** Each ADR is one short file in `docs/adr/NNNN-<decision-as-title>.md`. The title states the decision ("the scan tool is written in Go"). The body gives the context and the ruling (with who decided and the date), then "We considered … We rejected it: …", then a **Consequences** list. A change is added as an `## Amended YYYY-MM-DD` section. A reversal marks the ADR `Status: superseded` and leaves its text in place.

### AGENTS.md

**S14.5** Keep it short. Point to the issue tracker (`.scratch/<feature>/`, see `docs/agents/issue-tracker.md`), the domain docs, the conventions the tool follows (link this page and protocol.md), and any hard rules, such as "never commit real scans" or "never print a secret".

### Prose

**S14.6** Write plain British English in short declarative sentences. Say what something does, not what it "allows" or "enables". Write help text, README text and error messages in the same voice. Write messages in lowercase without a final full stop, and help summaries in sentence case without one.

## 15. New tool checklist

1. **S15.1** Write ADR 0001 (language) and a scope paragraph: the data source, what the tool won't do, and its kinds.
2. **S15.2** Claim kind names (`<domain>-<thing>`) and write `schema/`.
3. **S15.3** Start from chainkit's `template/`, then fill in the command table with `--describe`, `--help`, `help`, `version` and `--json`.
4. **S15.4** Add `<tool>-<name>` dispatch if views will grow, and ship one starter extension as the template.
5. **S15.5** Write `scripts/check.sh`, the CI workflow, `release.sh` and `install.sh`.
6. **S15.6** Pass the §12 conformance checklist.
7. **S15.7** Write the README, GLOSSARY.md, AGENTS.md and the demo tapes.
