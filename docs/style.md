# Writing CLI tools

Status: **draft** (2026-11-26). Taken from rpt, themis and nessie (`util/`). This page is the house style for writing a tool like them. The record protocol that lets tools chain is in [chainable-tools.md](chainable-tools.md), and this page doesn't repeat it. Where the two pages overlap, chainable-tools.md is the contract and this page adds the house style. Open points are marked **Open** at the end.

A conforming tool is a small Linux program. It does one job well, reads files or stdin, writes JSON Lines records to stdout and messages to stderr, and other programs can extend it without changing its code.

Words used below:

- **tool**: the program (`nessie`).
- **command**: what follows the tool's name (`nessie items`, `rpt finding get`).
- **extension**: a separate `<tool>-<name>` program that the tool runs as `<tool> <name>`.
- **backend**: an existing program that the tool wraps (Vale inside themis).

## 1. Scope

- **One job, one data source.** A tool owns one format, one store or one kind of check, and knows it deeply. It knows nothing about the tools before or after it in a chain (chainable-tools §9).
- **Keep the core small.** The binary does only what needs the format's parser, the tool's identity rules or real performance. Views, filters and integrations are extensions or downstream tools. Precedents: rpt ADR 0002 ("the core only defines and enforces the format") and nessie ADR 0002 ("a thin converter plus extensions").
- **Lossless when converting.** A converter keeps every value its source has, such as nessie's `elements` and `properties`. Anything the tool drops, no extension can recover. When something is too big to include by default, offer it behind a flag (`--output`) instead of leaving it out.
- **No hidden state.** A tool never runs git, keeps nothing it doesn't document, and never reaches the network except through an explicit command (`themis setup`).
- **A library too, where it makes sense.** When other programs will embed the work, put the logic in importable packages and keep `main` thin. themis's checks are Go packages, and rpt-plugins are thin adapters over them.

## 2. Command line

### Grammar

- Use `tool <verb> [flags] [args]` for a tool with a handful of operations (nessie, themis). Use `tool <noun> <action> [id...]` once there are several kinds of thing, each with the same operations (rpt ADR 0009).
  - Nouns are singular: `finding`, not `findings`.
  - The actions are `get`, `add`, `set`, `unset` and `remove`. Each noun takes the ones that mean something for it, so a gap shows up as an empty cell in a table.
  - `get` with no IDs gives every item.
- Give each thing one name. No aliases and no plural forms.
- The bare tool name prints usage to **stderr** and exits 2. A bare noun, or an action the noun doesn't have, prints that noun's usage and exits 2.
- An unknown command that isn't an extension on `PATH` exits 2 with a hint: `unknown verb x: not built in, and no nessie-x on PATH (see nessie help)`.

### Flags

- Flags are GNU-style. Long flags are `--flag`, `--flag value` and `--flag=value`. The only short flag is `-h`, unless a short flag is truly common, like `-i` for "ignore case". There are no single-dash long flags.
- Flags may come before, between or after arguments. `--` ends the flags. `-` is an argument meaning stdin, and may be given once.
- The exception is a command whose arguments after an ID are values that may start with `-`, such as `rpt finding set`. Its flags go before the ID, and one of its own flags among the values is refused, not written.
- Lists are written as repeatable flags (`--word a --word b`), comma lists (`--only lint,spell`), or both. Say in the usage text which form a flag takes.

### Reserved flags and commands

Every tool, and every command in it, answers these. None of them does any work or reads stdin:

| Flag or command | Behaviour |
| --- | --- |
| `--help`, `-h` | Usage and a description, as text on **stdout**. Exit 0. |
| `--describe` | One JSON line describing the tool or command (chainable-tools §5). Exit 0 within 2 s, with no other effect. |
| `--json` | JSON Lines on stdout even when stdout is a terminal. |
| `help [command]` | Lists the built-in commands, then the extensions on `PATH`, each described the same way. With a command name, prints that command's help. `--json` makes the list `command` records. |
| `version`, `--version` | The tool's version, plus its record schema versions and any pinned backends. `--json` gives a `version` record. |
| `__complete <args> <word>` | Shell completion in cobra's format (rpt plugin protocol). Optional, but required once the tool has IDs or names worth completing. |

Where they fit, use these names for these meanings:

| Flag | Meaning |
| --- | --- |
| `--dry-run` | Check and print exactly what a write would do, and change nothing. |
| `--yes` | Confirm a destructive action without a terminal. |
| `--force` | Leave dangling what a refused change would break. |
| `--cleanup` | Remove what a refused change would break. |
| `--strict` | Warnings also make the exit code 1. |
| `--if-rev` | Refuse a write if the item has changed since it was read. |
| `--min-severity` | Drop records below a level while reading. |
| `--config <file>` | A settings file laid over the user's file. |
| `--name <path>` | The path that messages give for stdin. |

### One table per command

Hold each command as one entry in a table: its name, summary, usage, input, output, roles, flags, notes and run function. The help text, `--describe`, the `help` listing and completion are all generated from that entry, so they can't drift apart. Examples are nessie's `Verb` in `src/cli.rs` and themis's `check` in `cmd/themis/main.go`.

## 3. Input

- **Files, or stdin when none are named.** Messages give each path as the user wrote it.
- **Don't block on a terminal.** When stdin is a terminal and no files are named, print a one-line usage hint and exit 2 instead of waiting: `no input: name a scan, or pipe records in`.
- **Detect, don't ask.** Work out what the input is from its first byte (`{` means records, `<` means XML) and its extension. Provide `--input <format>` only to override detection. A command that accepts both raw input and its own records (`nessie items` takes a scan or a results stream) lists both roles in `--describe`.
- **No decompression or archive handling.** Users pipe it in: `zcat scan.nessus.gz | nessie results`. Show this in the README.
- **Stream.** Process records as they arrive, at flat memory, whatever the input's size. Measure it: nessie's `scripts/check.sh --perf` converts a 400 MB synthetic scan and checks the time and peak memory. Hold data in memory only when the job needs it, as `diff` holds the older scan, and say so in the help text.
- **Filter early.** A cheap filter that most users want, such as `--min-severity`, is applied while parsing, before anything is built.
- **Input is untrusted.** Follow chainable-tools §7. Refuse XML DOCTYPE and ENTITY declarations, cap line and file sizes (16 MiB lines, and stated caps on others, such as 10 MiB of evidence), never follow a path out of the working area, and treat every string as data, not as something to run.
- **Read records leniently.** Accept CRLF, skip blank lines, and report a malformed line with its line number, then carry on (chainable-tools §1).

## 4. Output

### stdout

- **Records only.** Write JSON Lines when stdout is a pipe or a file, or when `--json` is given. Never write progress, banners or "done" lines to stdout.
- **Draw tables on a terminal.** On a TTY, the same records are drawn as tables. The cleanest way, used by nessie and rpt, is for the command to always produce JSON Lines and for one shared renderer to draw them when stdout is a terminal. A `<tool> table` command draws any records piped to it, so `tool x | jq … | tool table` looks like the built-in output.
- **Deterministic.** The same input gives the same bytes. Members come out in a fixed order, in the order the tool builds them, not hash order (`serde_json`'s `preserve_order`; Go structs). Sort wherever the source's order isn't meaningful.
- **One complete line per write**, so a crash leaves at most one cut-off line.
- **Ignore a closed pipe.** `tool | head` is normal use. Flush at the end, and treat EPIPE as a quiet exit, not an error message.
- **Help text goes to stdout when it was asked for, and to stderr after a usage error.**

### stderr

- **Messages, one per line:** `<tool>: <path>:<line>:<column>: [warning: ]<message>`. Leave out whatever isn't known (chainable-tools §3). Keep the helper that writes them in one place and have it record whether an error was reported, as nessie's `Diag` does.
- **On a terminal, show problems compiler-style**, as rpt and themis do. That means `error[rule] message`, then `--> path:line:col`, then the source line with carets under the span, then totals such as `1 error, 1 warning`.
- **Say why in one line.** Each message names the thing, the rule and the fix where one exists: `cargo-audit not installed (cargo install cargo-audit)`.

### Styling

- Use the terminal's own colours (the 16 ANSI colours), not a fixed palette. Colour severities consistently across tools.
- `NO_COLOR` (set to anything non-empty) and `TERM=dumb` turn colour off and keep the layout. Piped output is never styled.
- Wrap prose at 80 columns, or at the terminal's width when it's narrower. Size tables to the terminal's width.
- **Escape control characters** that come from data (documents, scan output, messages) before showing them, so input can't control the terminal.
- **Never print a secret.** Show a preview instead (`q7Rz…(31 chars)`) or a hash. This applies to tables, stderr messages and problem messages taken from a backend.

## 5. Problems and exit codes

Problems follow rpt's model (rpt ADR 0011). This page makes that model required for every tool, and chainable-tools §3 and §4 now say the same.

- **Every problem goes both ways.** It is a `problem` record on stdout, after the good records, and a line on stderr. When the terminal shows a table, only the stderr form appears. `problem` is rpt's kind: emit it with rpt's schema and never redefine it.
- **A problem names its `command`**, which is the tool's own name, and its `rule`. Never change the `command` of a problem passing through.
- **Prefix rule names with the check or area** (`spell/SpellCheck`, `secrets/github-pat`, `input`). Keep a backend's own rule names after the prefix, so users can look them up in its docs.
- **Levels are `error` and `warning`.** Warnings never change the exit code, except under `--strict`.
- **Upstream errors stop writers and sinks.** A writer or renderer that reads an error-level problem on stdin changes nothing, passes the problems on, and exits 1. Filters and checkers pass problems through and carry on.

| Code | Meaning |
| --- | --- |
| 0 | Success. Warnings may have been reported. |
| 1 | Problems in the input or the data, or in what was asked for (an unknown ID, a missing file, a declined confirmation). The tool still did what it could. |
| 2 | Usage error, and only that: wrong flags or arguments, no input on a terminal, or `remove` without `--yes` off a terminal. |
| 3 | The tool couldn't do the work, so its output says nothing about the input: a backend missing or failing, a timeout, unreadable settings, or a file that changed during a write (run the command again). Say why in one stderr line. |
| 126 | Reserved for a dispatcher whose extension couldn't be started. |
| 128+n | An extension was killed by signal n. Pass it through. |

- An extension's exit code passes through `tool <extension>` unchanged.
- **Make outcomes testable with jq, not exit codes.** A command whose output is the answer exits 0 whatever it found. For example, `nessie diff` exits 0 whatever changed, and users test it with `jq -e`.
- Define the codes once as named constants (`exit::USAGE`, `problems.ExitUsage`) and never write the bare numbers in code.

## 6. Extensibility

There are four ways to extend a tool, in order of preference. Pick the first one that works.

### 6.1 Downstream tools and jq

Because records are lossless and documented, most new views need no code in the tool: `nessie results … | jq …`. Put the common ones in the README's **Recipes** section. Add a feature to the tool only when jq can't do the job in reasonable memory (`group_by` over hundreds of MB) or when every user would otherwise write the same thing.

### 6.2 `<tool>-<name>` executables on `PATH`

This is git-style dispatch, the same protocol as rpt's plugins:

- **Lookup.** `tool <name>` runs the built-in if there is one. Built-ins always win. Otherwise it runs the first `tool-<name>` in `PATH` order. Skip empty and relative `PATH` entries, which would run whatever is in the current folder. Names are lowercase letters, digits and hyphens.
- **Pass everything.** Arguments pass byte for byte, without the name. The extension gets stdin, stdout and stderr and the exit code. Set `<TOOL>_BIN` to the tool's own absolute path, so the extension calls back into the same version (`NESSIE_BIN`, `RPT_BIN`).
- **Standalone.** An extension also works when run directly, with no `<TOOL>_*` variables set. It falls back to `tool` from `PATH`.
- **Discoverable.** Every extension answers `--describe` and `--help`. `tool help` lists the built-ins, then the extensions with their summaries, and marks an extension that a built-in shadows.
- **Tables for free.** On a terminal, an extension whose `--describe` says `"output":"records"` runs as the tool's child, and the tool draws its records as tables. With `--json`, `--help` or `--describe`, or off a terminal, the tool `exec`s it instead.
- **Starter extensions** ship in `extensions/` and in the release archive's `bin/`. Write them in bash and jq (1.7 or later), with a shared `<tool>.jq` library that the release inlines. They follow the same skeleton: `set -uo pipefail`, a `VERSION` that the release stamps, `--describe`, `--help`, `fail <code> <message>`, a jq version check, and refusing a terminal stdin. `nessie/extensions/nessie-scope` is the template.
- **Extensions keep the tool's rules.** An extension reads the tool's data only through the tool. It never parses the tool's files itself (rpt ADR 0006). When an extension needs something every extension would want, that's a feature for the tool.

A tool that fits another tool's command set can also be installed under that tool's name: `ln -s nessie ~/.local/bin/rpt-nessus`. Plan for this. It costs nothing when `--describe` is already correct.

### 6.3 Namespaced data

When a tool owns a store or a record that others annotate, reserve `x-<name>` for them. rpt uses `x-<plugin>` for config sections, frontmatter keys and scope columns, and `x-<plugin>-<kind>` for record kinds.

- The tool keeps and edits these values but never interprets them.
- An extension may declare a JSON Schema for its `x-` names, and the tool's validator checks them.
- Every record keeps the members it doesn't know about (chainable-tools §1), and that rule is what makes this namespacing work.

### 6.4 User-supplied data files

Word lists, styles and rule sets live as plain files in the tool's config folder: `~/.config/themis/styles/<Name>/`, `--words <file>`. A user's file never replaces a shipped one with the same name. themis ignores a user style named `rpt` with a notice.

### 6.5 Libraries and SDKs

When extensions are expected in several languages, ship small SDKs that use only the standard library where possible, version them in step with the tool, and have them all run one shared set of conformance cases (rpt's `testdata/sdk`). Otherwise each tool copies the hundred-odd lines it needs: a record reader, the stderr format and `--describe`.

## 7. Settings and state

On top of chainable-tools §6:

- **Paths.** Config goes in `$XDG_CONFIG_HOME/<tool>/config.yaml` and data in `$XDG_DATA_HOME/<tool>/`, with the XDG defaults. A tool that runs as another tool's extension uses that tool's layout (`~/.config/rpt/plugins/<plugin>/`).
- **Format.** Use YAML, read with a library that keeps comments when the tool writes the file back (rpt ADR 0001).
- **Unknown keys are an error,** with the file, line and key, so a typo never passes silently. `x-` keys are the only exception, as places reserved for others.
- **Precedence.** Built-in defaults, then the user file, then the per-project or per-report file, then `--config`, then environment variables, then flags. Maps merge key by key. A list given in a later layer replaces the earlier one, unless a flag's help text says it adds to the list. Decode the merged settings over the defaults, then parse the flags.
- **Environment variables** are `<TOOL>_<NAME>`: `THEMIS_BACKENDS`, `RPT_REPORT_DIR`. Document each one in the README.
- **Secrets** come from the environment or from a file named by a flag, never from argv. They are never printed.
- **Engagement and project data** (client, dates, titles) stay out of tools' stores. They come in as flags to whatever needs them (rpt ADR 0005).

## 8. Wrapping backends

When a tool wraps existing programs, as themis does:

- **Pin each backend in one file.** A single `versions` file lists every backend's version and, per OS and architecture, its URL and sha256. Nothing else in the repository names a version.
- **`tool setup` downloads them.** It checks each sha256 and installs to `$XDG_DATA_HOME/<tool>/backends/<name>-<version>/`. This is the only time the tool uses the network.
- **Lookup order:** `<TOOL>_BACKENDS`, then the data folder, then `PATH`. A backend found on `PATH` with a different version gives a warning.
- **Isolate every run.** Copy the input into a temporary folder, run the backend with a scrubbed environment and a timeout, and never let its own config files (`.vale.ini`, `.gitleaksignore`) or environment variables change the result. Go through one function for this (`backend.Run`).
- **Translate its output.** Prefix the backend's rule names with the check, convert positions to 1-based byte columns, and mask anything sensitive in its messages.
- **A missing or failing backend means exit 3,** not a crash. In a run that uses several backends, the others still report.

## 9. Writing to a store

For tools that own files on disk, as rpt owns a report:

- **All or nothing.** Check every change before writing any. Stage the files, check that each target is unchanged since it was read, then commit. A write cut short (power loss, kill) is finished from a journal by the next run.
- **Never overwrite a concurrent save.** A file that changed between the read and the commit stops the write with exit 3 and nothing written.
- **Revs.** Records carry an opaque `rev`, and writes accept `--if-rev`. A stale rev is a `rev` problem with exit 1.
- **Keep the author's formatting.** Comments, quoting, line endings and key order stay as they were. Rewrite only the lines that change.
- **Refuse only what breaks something else** (rpt ADR 0008). A write checks that what it writes is well-formed. It refuses a change only when the change leaves a reference pointing at nothing, unless `--force` or `--cleanup` is given. Judging content against the rules is the validator's job.
- **Ask before destroying.** `remove` asks when stdin and stderr are terminals. Elsewhere it needs `--yes`, or it exits 2.
- **`--dry-run`** on every write prints exactly what the write would print, revs included.

## 10. Safety

- Never print a secret (§4). In tests, build provider-shaped tokens at run time and never commit them as literals, so the repository doesn't trip secret scanners.
- **Client data never enters the repository.** That includes scans, reports, logs and quotes from them. Test fixtures are hand-written or generated, with documentation addresses (`192.0.2.0/24`, `198.51.100.0/24`, `2001:db8::/32`) and `example.test` names. Say this in `CLAUDE.md`.
- Every wait ends on its own: network calls, child processes and extensions' `--describe` all have timeouts (chainable-tools §7).
- When running a downloaded or extracted file, don't run it from inside the folder it came in.

## 11. Language and code layout

- **Language.** Go is the default: static binaries, rpt's `sdk`, and the shared scripts. Use Rust when throughput is the job, after measuring it, as nessie ADR 0001 records. Write extensions in bash and jq. Python doesn't ship as a tool binary. Record the choice in ADR 0001.
- **Dependencies.** Keep them few and pin them. Pin 0.x crates exactly (`quick-xml = "=0.42.0"`) and comment why. Use the standard library for JSON where it's good enough (Go's `encoding/json/v2`).
- **Thin `main`.** `main` gathers the streams, works out whether each one is a TTY, reads colour and width, calls `run` and exits with its code. Everything else is testable in-process:
  - Go: `func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int`
  - Rust: `pub fn run(args: &[String], io: &mut Io) -> i32`, where `Io` holds the streams and the TTY flags.
- **Layout.** Go: `cmd/<tool>/` for the CLI, top-level packages for the library, `internal/` for the rest. Rust: `src/main.rs`, `src/lib.rs`, `src/cli.rs` (the command table and flags), `src/verbs/<verb>.rs`, and one module each for records (`jsonl.rs`), messages (`diag.rs`), tables (`table.rs`) and extensions (`ext.rs`).
- **Comments** say why, in full sentences, and use the glossary's terms. Each package or module starts with a doc comment naming what it does and which convention section it implements.
- **Formatting.** Go: `gofmt`, `go vet`, `staticcheck`. Rust: `rustfmt` (`max_width = 120`, `use_small_heuristics = "Max"`) and `clippy -D warnings`. Pin the toolchain (`rust-toolchain.toml`, Go's `toolchain` line).

## 12. Testing

- **In-process command tests** call `run` with in-memory stdin, stdout and stderr, and check the exit code, the records and the stderr lines. Give each test a fresh `XDG_CONFIG_HOME`.
- **Golden files** live in `testdata/golden/<case>.jsonl` and `<case>.err`. `UPDATE_GOLDEN=1` rewrites them, and the diff gets reviewed. When another repository consumes the output, its golden files are checked too (themis output changes show in rpt-plugins).
- **Schema tests** validate every record kind the tool emits against `schema/`.
- **Conformance checklist.** Run it on every command and extension:
  - [ ] `--describe` answers within 2 s, prints one line, has no other effect, and `jq -e .summary` passes.
  - [ ] A malformed input line gives one stderr line with its line number and exit 1, and the other records still come out.
  - [ ] Records of other kinds pass through byte for byte (filters).
  - [ ] Unknown members survive on a record the tool changes.
  - [ ] It works with no `<TOOL>_*` or `RPT_*` variables set.
  - [ ] Usage errors, and only usage errors, exit 2.
  - [ ] A terminal stdin with no files exits 2 without blocking.
  - [ ] `tool x | head -1` exits quietly.
  - [ ] Output is identical across two runs.
- **Backends in CI.** Tests fail, not skip, when a backend is missing under `CI=true`.
- **Performance.** A streaming tool has a `--perf` check on a large synthetic input (`scripts/gen-*.py`), asserting time and peak memory.

## 13. Repository and release

```
<tool>/
├── README.md  LICENSE (MIT)  GLOSSARY.md  CLAUDE.md
├── docs/adr/NNNN-<decision>.md   docs/agents/   docs/demo/*.tape
├── schema/<kind>.schema.json     every kind the tool owns
├── extensions/                   starter extensions, if any
├── testdata/                     hand-written fixtures, golden/
├── scripts/check.sh  release.sh  install.sh
├── .github/workflows/ci.yml  release.yml
└── .scratch/                     issue tracker (local markdown, not shipped)
```

- **`scripts/check.sh` is CI.** CI only installs the tools and runs it, so running it locally is running CI. It runs formatting, lints, tests (with race detection in Go), a dependency audit (`govulncheck`, `cargo audit`) and a smoke test of the release binary. A missing audit tool fails the run instead of skipping.
- **One version source.** That's `Cargo.toml`, the `versions` file, or `-ldflags -X main.version` taken from the tag. `release.sh` refuses to run on a dirty tree, off a `v*` tag, or when the tag doesn't match that source. It stamps the version into the extensions.
- **Static Linux binaries.** Build for `linux/amd64` and `linux/arm64` with `CGO_ENABLED=0 -trimpath` or the musl targets. Don't ship Windows or macOS builds.
- **Archives.** Name them `<tool>_<version>_linux_<arch>.tar.gz`. Each unpacks to one folder holding `bin/` (the tool and its extensions), `schema/`, `install.sh` (not executable, so gah doesn't install it), `README.md` and `LICENSE`. Publish `SHA256SUMS` beside them.
- **Reproducible.** Build with `tar --sort=name --owner=0 --group=0 --numeric-owner` and no timestamps from the build machine, so building the tag again gives the same bytes.
- **Release workflow.** Pushing a `v*` tag runs `release.sh` and publishes the archives. The release notes are the annotated tag's body.
- **Install paths.** Document installing from a release, with gah (`gah install <owner>/<tool> --unattended`), and from source (`go install` or `cargo install --locked`). `install.sh` copies `bin/*` to `~/.local/bin`, or to `--prefix`.

## 14. Documentation

### README

Use this order: a centred title, a one-line bold tagline, badges (CI, language version, platform, licence) and a section nav. Then **Overview** (what the tool is, what it isn't, and three to five bold-lead bullets), **Install**, **Quick start** (a GIF and a copyable block), **Commands** (a table: command, reads, emits or does), **Input** and **Output**, or **Records** (a trimmed example record and each non-obvious member), **Extensions**, **Settings** (a full example file), **Exit codes**, **Recipes** and **Development**. Use GitHub alerts (`> [!NOTE]`, `[!IMPORTANT]`, `[!TIP]`, `[!WARNING]`) sparingly, for `set -o pipefail` and platform limits.

### Demos

Record GIFs with VHS from `docs/demo/*.tape`, with a `setup.sh` that builds invented data and a `common.tape` for shared settings. Re-record whenever output changes.

### GLOSSARY.md

Each term gets a bold name, a one- or two-sentence definition, and an `_Avoid_:` line listing the synonyms not to use and, in brackets, what those words mean instead. Use the same terms in code, docs, issues and test names. When two tools share a word, qualify it everywhere: in nessie, "plugin" alone means an rpt plugin, so Nessus's are "Nessus plugins".

### ADRs

Each ADR is one short file in `docs/adr/NNNN-<decision-as-title>.md`. The title states the decision ("nessie is written in Rust"). The body gives the context and the ruling (with who decided and the date), then "We considered … We rejected it: …", then a **Consequences** list. A change is added as an `## Amended YYYY-MM-DD` section. A reversal marks the ADR `Status: superseded` and leaves its text in place.

### CLAUDE.md

Keep it short. Point to the issue tracker (`.scratch/<feature>/`, see `docs/agents/issue-tracker.md`), the domain docs, the conventions the tool follows (link this page and chainable-tools.md), and any hard rules, such as "never commit real scans" or "never print a secret".

### Prose

Write plain British English in short declarative sentences. Say what something does, not what it "allows" or "enables". Write help text, README text and error messages in the same voice. Write messages in lowercase without a final full stop, and help summaries in sentence case without one.

## 15. New tool checklist

1. Write ADR 0001 (language) and a scope paragraph: the data source, what the tool won't do, and its kinds.
2. Claim kind names (`<domain>-<thing>`) and write `schema/`.
3. Build the command table, with `--describe`, `--help`, `help`, `version` and `--json`.
4. Build the record reader and writer, the message helper and the exit-code constants, and the TTY table renderer.
5. Add `<tool>-<name>` dispatch if views will grow, and ship one starter extension as the template.
6. Write `scripts/check.sh`, the CI workflow, `release.sh` and `install.sh`.
7. Pass the §12 conformance checklist.
8. Write the README, GLOSSARY.md, CLAUDE.md and the demo tapes.

## Open

- **nessie conformance.** nessie still reports problems on stderr only. It should emit rpt `problem` records too, and use exit 3 where it applies (§5).
- **Shared record and diagnostics module.** Should rpt's Go `sdk` be the shared helper for every Go tool, and should a Rust crate be extracted from nessie's `jsonl.rs`, `diag.rs` and `ext.rs`? (This continues chainable-tools' "Go helper" question.)
- **Shared table renderer.** nessie, rpt and themis each draw their own tables in the same style. Should `<tool> table` delegate to one implementation, or should the style just be specified here?
- **Completion.** Should `__complete` be required for every tool, or only for those with IDs?
