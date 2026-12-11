# Chainable tools

This is the target record protocol for the tools rebuild. It is owned by
chainkit; existing tools may not yet implement every rule. The house style
for commands, terminals, extensions and repositories is in [style.md](style.md).
Rules have stable IDs beginning with **P**; a conformance failure can name the
rule it checks.

A tool following this page is a standalone Linux program that reads and writes
**records** as JSON Lines. A tool never imports another tool's internals. It
may import chainkit and any package a tool publishes as a library.

```sh
set -o pipefail
scanparse items scan.nessus | knowledgebase match | report scope match | report finding add
```

## 1. Records

- **P1.1 — Encoding.** JSON Lines is UTF-8, one JSON object per line, with LF
  line ends. Accept CRLF on input and skip blank lines.
- **P1.2 — Kind.** Every record has a `kind` member naming its schema.
- **P1.3 — Ownership.** Each kind has exactly one owner: the repository that
  defines and publishes its schema. Other tools may read and emit the kind
  but never redefine it. chainkit owns the shared `problem`, `command` and
  `version` kinds. The shared `observation`, `host`, `service` and
  `component` kinds are owned by chainkit, with schemas in `schema/`.
  report owns `finding`, `scope`, `report`, `location`, `config`, `evidence` and
  `page`. Domain-specific kinds are prefixed with their domain, for example
  `nessus-result`, `nessus-host` and `kb-entry`; unprefixed names are reserved
  for kinds intended for use across tools.
- **P1.4 — Unknown members.** A tool that changes a record changes only the
  members it owns and writes every other member back unchanged, so newer
  fields survive older tools.
- **P1.5 — Versions.** Every newly defined kind carries an integer
  `schema_version`, starting at 1. A record without one is version 1. A reader
  refuses a version it does not know rather than guessing. The kind's owner
  controls its versions.
- **P1.6 — Line limit.** The limit is 16 MiB for one line. A longer line,
  invalid JSON, or JSON that is not an object is malformed: report an
  error-level `problem` with rule `input` and the line number on both streams,
  drop the line, keep reading, and exit 1 at the end. A sink or renderer
  changes nothing when it encounters the error (P3.4).
- **P1.7 — Stream limit.** A command that reads records has no limit on the
  whole stream. A command that must hold data states its cap and what the cap
  counts in its help text.
- **P1.8 — Member names.** Members of shared kinds use `snake_case`, except
  extension-owned `x-` names, which keep their reserved prefix.
- **P1.9 — Port.** In a shared kind, `port` is an integer from 1 to 65535;
  leave it out when there is no port.
- **P1.10 — Protocol.** In a shared kind, `protocol` is lowercase `tcp` or
  `udp`; leave it out otherwise.
- **P1.11 — Severity.** In a shared kind, `severity` is `critical`, `high`,
  `medium`, `low` or `info`.
- **P1.12 — Times.** Times in shared kinds are RFC 3339 in UTC.

These common member rules apply to chainkit's shared kinds, not to a scanner's
lossless source kinds. For example, a `nessus-result` retains `port: 0` or an
unsupported protocol; a converter applies P1.9 and P1.10 when it emits a
shared kind. report's report-specific `finding` severity is selected from the
report's configurable severities, which can include other names; do not
relabel those existing findings as one of P1.11's values.

### Version advertisements and compatibility

A `version` record's `schema_version` identifies the `version` kind itself;
like any other kind, its absence means 1. Its required `schema_versions` map
instead gives the current positive integer schema version for each kind the
tool's built-in commands may newly produce. Forwarded records and the output
of separately dispatched extensions are not included on that basis. For
example:

```json
{"kind":"version","schema_version":1,"version":"1.2.0","schema_versions":{"command":1,"problem":1,"version":1,"finding":3},"format":2}
```

The map includes `version` and must agree with the version record's own
version. Built-ins newly produce only the advertised version of each kind.
The map advertises output, not which versions a tool can read or a promise to
accept input. `format` is optional and reserved for report's report format:
only report sets it, and every other tool omits it. Conformance checks this
(`S2.16`, N1); a non-report tool that advertises a format has borrowed report
vocabulary, and report that omits it cannot satisfy `requires.format`.

An extension declares `requires.schema_versions` as a map from each host
output kind it depends on to an inclusive range, for example
`{"finding":{"min":3,"max":3},"problem":{"min":1}}`. Bounds are positive
integers; either may be omitted, and a kind not listed is unconstrained.
Every listed kind must be present in the host advertisement and within its
range. A missing kind or advertisement, invalid range (including min greater
than max), or unparseable advertisement is unknown, treated as incompatible
and reported by the dispatcher's existing listing and warning behavior.
Unrecognized requirement or range members also make compatibility unknown;
preserve them rather than assuming they impose no constraint. A reader still
refuses any version it does not know. `requires.format` remains a separate
report report-format range; a missing or invalid advertised format is
incompatible when the range is required. The old tool-wide
`requires.schema_version` is rejected, not interpreted as a per-kind range.

### Identities and aliases

A record kind name, a schema `$id` and a binary or module name is a
compatibility promise once a consumer stores or resolves it. Keep the current
historical identifiers: `assetcycle-assessment` with its `assetcycle/` schema
namespace, scanparse's `nessus-*` schemas under `nessie/`, and report's schemas
under `rpt/`. Do not rename them globally to match a project's current name.
A rename or a new alias needs evidence from every consumer that resolves the
name — stored records, an import switch, or a documented `$ref` — and a tested
migration. Document a permanent historical name as the stable identifier, not
as an accident. A compatibility alias may resolve beside the canonical name
for one deprecation cycle when a consumer shows it used the old advertised
name.

### Legacy report records

Current report used a tool-wide record-schema version 3, while most of its
records omit `schema_version`. The old `version` record used that member for
the tool-wide value. Under P1.5, absence is 1, and an isolated value 3 might
instead mean the record kind's version 3. Neither identifies a legacy record.

Identify a legacy capture only by trusted out-of-band provenance, such as a
known producer build and capture manifest; quarantine inputs whose legacy
status matters but is ambiguous. Preserve the original, validate known report-owned
records against the appropriate legacy schemas, then explicitly label those
known v3 records, including embedded
records. Never stamp unknown or extension-owned kinds. Transform legacy
`problem`, `command` and `version` records to the shared v1 semantics, and
validate them against chainkit's schemas; refuse records whose required
information cannot be established. A legacy `version` record's tool-wide
number can become a reviewed per-kind map only with known provenance; its own
version then becomes 1. Translate old extension requirements only after
reviewing the particular kinds and versions the extension uses. Migration
belongs with the affected tools, not implicit decoding.

## 2. Streams and roles

A command declares every role whose promise it keeps on every run:

| Rule | Role | Promise |
| --- | --- | --- |
| **P2.1** | `source` | Makes records from a file, a service or nothing. |
| **P2.2** | `filter` | Reads and writes records, passing on kinds it does not handle. |
| **P2.3** | `converter` | Reads some kinds and writes others; drops the rest, but never a `problem`. |
| **P2.4** | `checker` | Emits problems and changes nothing. |
| **P2.5** | `sink` | Changes a store, a service or a file. |
| **P2.6** | `renderer` | Writes a document to a place it is given. |

- **P2.7 — Filter pass-through.** A filter passes through byte for byte every
  record it does not handle, including other kinds and objects with no
  `kind`. Every command reading records also follows P3.3.

## 3. Output and problems

- **P3.1 — stdout.** stdout carries records only: JSON Lines when stdout is a
  pipe or a file, or when `--json` is given. A human table is allowed on a
  terminal. `--plain` is the explicit boundary exception in P3.7.
- **P3.2 — Diagnostics.** stderr carries messages, one per line:
  `<program>: <path>:<line>:<column>: <message>`. Put `warning: ` before the
  message for warnings and leave out whatever is not known. Each new problem
  is a chainkit `problem` record on stdout, after the good records, with
  `command` set to the tool's name, and also a stderr line. On a terminal
  showing a table, show the stderr form only.
- **P3.3 — Upstream problems.** Every command that reads records passes on
  each `problem` it reads unchanged, even when it drops or converts every
  other kind. A filter or converter that passes on an upstream error exits by
  its own result. This does not override P3.4 or a failure of the command
  itself. `--plain` is the boundary exception in P3.7.
- **P3.4 — Safe changes.** A sink or renderer reads its input to the end
  before changing anything or rendering a document. If it reads an
  error-level `problem`, it changes nothing, renders nothing, passes the
  problems on, and exits 1. Warnings alone do not stop it.
- **P3.5 — Complete lines.** Write each record as one complete line, so a
  crash leaves at most one cut-off line.
- **P3.6 — Plain input.** A command that takes hosts accepts bare lines as
  well as records.
- **P3.7 — Plain output.** A command whose records have one main target may
  offer `--plain`, which prints one target per line: `host`, `host:port` or a
  URL. It is for leaving the record world, for example
  `scanparse services --plain | httpx`, never for a pipeline between these tools.
  In this mode problems, including upstream problems, go to stderr only.

For example:

```text
{"kind":"nessus-service","host":{"ip":"192.0.2.10"},"port":443,"protocol":"tcp"}
{"kind":"nessus-service","host":{"ip":"192.0.2.11"},"port":8080,"protocol":"tcp"}

192.0.2.10:443
192.0.2.11:8080
```

## 4. Exit codes

**P4.1 — Outcomes.** Use these codes for the command's own outcome; P3.3 and
P3.4 specify how upstream problems affect it.

| Code | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Problems in the input or the data; the tool still did what it could |
| 2 | Usage error: wrong flags or arguments, and only that |
| 3 | Could not do the work (a backend missing or failing, a timeout, a file changed during a write), so the output says nothing about the input |

## 5. Describing itself

**P5.1 — Describe.** Given `--describe` as its only argument, the bare tool
prints one JSON object on one line and exits 0 within 2 seconds, with no
other effect. Every command answers too, for example
`report finding add --describe`, without reading stdin or doing work.

```json
{"summary":"Match records to entries","input":"records","output":"records","reads":["nessus-result"],"emits":["finding","problem"],"roles":["converter"]}
```

- **P5.2 — Summary.** `summary` is required.
- **P5.3 — Data formats.** `input` and `output` take `records` or
  `<format>[/<tool>]` in lowercase, such as `xml/nessus` or `jsonl/nuclei`.
  Reuse a name another tool uses for the same data.
- **P5.4 — Roles.** `roles` is a subset of `source`, `filter`, `converter`,
  `checker`, `sink` and `renderer` (P2.1–P2.6). List every role the command
  can take and whose promise it keeps.
- **P5.5 — Kinds.** Optional `reads` and `emits` are arrays of kind names:
  the kinds a command handles and the kinds it produces, respectively.
  Include `problem` in `emits` when the command produces problems. A
  conformance check can compare produced kinds with `emits` when it is
  present; records forwarded unchanged under P2.7 or P3.3 are not newly
  produced kinds and need not be enumerated.
- **P5.6 — Command source.** A `command` record uses `source: "extension"`
  for an extension, not `plugin`; built-ins use `source: "builtin"`.
- **P5.7 — Trusted code.** An extension, plugin, backend or chain pack is
  trusted code: the host runs it with the user's own permissions and does not
  sandbox it. A host states this beside its extension list and before it runs
  one, and an installer warns before installing chain packs. Listing or
  describing an extension runs its `--describe` code too. Incompatibility is
  a warning, not a security boundary.

The description is also the answer expected from an `report-<name>` extension,
so a tool can be put on `PATH` as such an extension and shown in `report help`.

## 6. Settings and state

- **P6.1 — Separate state.** Each tool reads its own config:
  `$XDG_CONFIG_HOME/<tool>/config.yaml` (default `~/.config/<tool>/`). Data
  the tool owns, such as caches or a KB, goes under `$XDG_DATA_HOME/<tool>/`.
  There is no shared config file.
- **P6.2 — Precedence.** Built-in defaults, then the user file, then a
  per-project or per-report file, then `--config`, then environment
  variables, then flags. Maps merge key by key; later scalar values and lists
  replace earlier ones, unless a flag's help says it adds to a list.
- **P6.3 — Secrets.** API keys and other secrets come from environment
  variables or a file named by a flag, never from argv, and are never written
  to stdout.
- **P6.4 — Other tools' data.** A tool never reads another tool's config or
  data files. If it needs something another tool knows, it calls that tool or
  the user pipes it in.

## 7. Behaving well in a pipeline

- **P7.1 — Timeouts.** Network calls and child processes have timeouts: a hang
  stalls the whole chain.
- **P7.2 — Failures.** On a command's own failure, exit non-zero. An
  upstream problem passed through is handled as in P3.3 and P3.4.
- **P7.3 — Staging.** Document that chains should run with
  `set -o pipefail`, and that an import should go through a file when a
  partial run would hurt: `tool-a < in > out.jsonl && tool-b < out.jsonl`.
  A killed process cannot send a problem; its output can look like a short,
  complete stream. `pipefail` alone cannot undo a downstream write.
- **P7.4 — Untrusted input.** Parsers refuse XML DOCTYPE and ENTITY
  declarations, never follow paths out of their working area, and cap sizes
  as stated in P1.6 and P1.7.

## 8. Repository shape

**P8.1 — Repository.** Each tool repository has:

- `README.md`, with commands, records in and out, and an example chain;
- `schema/<kind>.schema.json` for each kind it owns (JSON Schema 2020-12,
  `additionalProperties: true`);
- `GLOSSARY.md` and `docs/adr/` for domain terms and hard-to-reverse decisions;
- `AGENTS.md`, pointing agents at the issue tracker and domain docs;
- releases as static Linux binaries:
  `<tool>_<version>_linux_<arch>.tar.gz` plus `SHA256SUMS`.

## 9. Scanner scope

- **P9.1 — One scan tool.** One scan tool handles scanner formats through a
  separate Go parser package per scanner. It emits scanner-specific,
  lossless kinds as well as shared kinds such as `observation`; it does not
  correlate to a knowledge base, build report findings or write another
  tool's store. Those jobs belong downstream.
- **P9.2 — Scanner kinds.** Scanner-specific data uses the scanner's prefix
  (`nessus-…`, `nmap-…`, `nuclei-…`), with published schemas. Use a shared
  kind where one fits rather than inventing a near-copy.
- **P9.3 — Stable keys.** Scanner records carry the scanner's own stable
  identifiers, such as Nessus plugin IDs or nuclei template IDs. Downstream
  tools key on these IDs, not display names.
- **P9.4 — Raw and grouped.** Offer a raw stream, one record per thing the
  scanner reported, and the groupings that scanner's data invites.
