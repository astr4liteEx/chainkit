# chainkit

Shared infrastructure for the tools rebuild. The rules are in
[docs/protocol.md](docs/protocol.md) and [docs/style.md](docs/style.md), the
practical guide from scope to report is in
[docs/workflow.md](docs/workflow.md), how the tools draw on a terminal is in
[docs/design/terminal.md](docs/design/terminal.md) and in a browser in
[docs/design/web.md](docs/design/web.md), the library release procedure is in
[docs/release.md](docs/release.md), the conformance runner is
in `conformance/`, and the first integration test exercises the
Nessus-to-report chain using the sibling checkouts. The shared Go packages
are `record` (records, problems, shared kinds, stream and emission), `extension`
(discovery, description, compatibility and execution), `cli` (cobra and
fang commands, help, completion and dispatch), `cpe` (one CPE parser and
product-key rule for every consumer) and `term` (the terminal look). `tui/` is a separate Go module with the parts the Bubble Tea
interfaces share: themes, keys, lists, forms, the palette and copying. It
depends on `term`, so the interactive and command-line looks stay together,
while the command-line tools stay free of Bubble Tea. Run its tests with
`(cd tui && go test ./...)`.

`template/` is a working starting point for a new tool. Its
`scripts/new-tool.sh` fills in a name and module path, and
`conformance/test_template.py` generates a copy, builds it and runs the
conformance runner against it.

Run the shared check from this directory:

```sh
../../refactor/box/run scripts/check.sh
```

The shared check needs no sibling checkout: it runs shellcheck, the packaging
tests, the conformance runner's own tests, the shared schema tests and the Go
tests. Every consumer's own `scripts/check.sh` calls this runner directly;
chainkit's check never calls a consumer's check.

Run the integration/dev gate when the sibling checkouts are present:

```sh
../../refactor/box/run scripts/check-dev.sh
```

That gate runs the shared check, builds `scanparse`, `knowledgebase`, `report`,
`assetlist` and `assetcheck` from their sibling repositories into `../bin`, and
runs the tests in `chains/`; it is deliberately separate so a consumer that
calls the conformance runner cannot recurse into the shared check. It needs Go
1.27, Python 3.9 or newer with `jsonschema` 4.25.1, and jq 1.7 or newer. The
container provides these. It uses the checked-in scanner and KB fixtures, an
ephemeral loopback fake KB, and temporary home, cache, inventory and report
directories. No running service, credentials, real scan, existing inventory or
existing report is needed.

The finding chain checks all 14 fixture results against nine matched findings,
including repeated targets, the omitted zero port and unsupported protocol,
and nested KB provenance. It checks the stored report with `validate` and
`assemble`. A scan truncated by 40 bytes must pass its error problem through
the pipeline, exit nonzero at the writer, and leave both an empty and a
populated report unchanged. A separate scope chain tests the same failure
property and imports all three hosts from the whole scan. `scope match` is a
filter, so the truncated chain still carries its findings and the upstream
problem to the writer, which is a sink: it must exit 1 and change nothing.
The finding writer also receives scoped findings followed by the error
directly, so its all-or-nothing rule is tested independently of the filter.

The phase 8 workflow chain imports a whole fixture network with `scanparse
assets`, checks every component with `assetcheck check`, verifies them, checks
again and imports the assessments as `assetlist-assessment`. It then compares
two `assetlist summary` runs byte for byte, matches the four table findings
with `knowledgebase match`, adds them to a report, and refreshes only the section
**Outdated and unsupported** for every finding. Hand-written descriptions and
remediations survive each refresh, a second refresh is byte-identical, and an
invalid summary stream leaves the report unchanged.

## Conformance

`conformance/conformance.py` holds any tool to the rules, from outside, by
running it in a throwaway work folder, HOME and `XDG_*` folders:

```sh
conformance/conformance.py ../bin/scanparse --spec conformance/specs/scanparse.json
conformance/conformance.py ../bin/report --spec conformance/specs/report.json --verbose
```

Every check names its rule (`P1.6`, `S2.15`), so a failure says which rule
broke. It exits 0 when every check it could make passed, 1 when one failed,
and 3 when a check could not be made: what cannot be judged is reported as
blocked, never quietly passed. The cases needing input come from a fixture
spec, whose format is documented at the top of `conformance.py`; the specs in
`conformance/specs/` use the sibling repositories' own fixtures, and the role
each case names is the claim being tested. A spec says `"report_format": true`
only for report, so the runner fails any other tool that advertises `format`
and fails report when its advertisement omits it (N1/S7). `conformance/test_conformance.py`
tests the runner itself against `conformance/testdata/fake`, a deliberately
conformant tool that can be told to break one promise at a time.

The shared schemas are in `schema/`. The runner validates `help --json` and
`version --json` against the `command` and `version` schemas and checks
advertisements for the built-in output kinds listed in help. It reports schema
checks as blocked if a schema or the Python `jsonschema` package is
unavailable. The per-kind version and legacy migration rules are in
`docs/protocol.md`.

`schema/testdata/<kind>/{valid,invalid}/*.json` holds language-neutral cases
for the shared `observation`, `host`, `service` and `component` kinds. The
Python schema tests load every case, and the Go type tests load and re-emit
each valid case from the same files. Each invalid case isolates one broken
rule.

`specs/` covers `report`, `scanparse`, `knowledgebase`, `prosecheck`,
`assetlist`, `assetcheck`, `report-tui`, `assetlist-tui`, `report-lint` and the
two plugins that read records, `report-redact` and `report-render-md`. An
`"interface": "extension"` spec checks `--describe` and, when it names
`version_args`, that the printed version is the same identity; extension specs
do not pretend to have `help --json` or `version --json` records. The
record-reading plugin specs need state a spec cannot create on its own, so they
name it by absolute path in `env`: the pinned backends under
`prosecheck/.cache/data` and `report-plugins/.cache/data`, which each
repository's own `scripts/check.sh` downloads, and `../bin` on `PATH` for the
plugins, which call back into `report`. Without them those cases report blocked.
`specs/report-plugins-report.jsonl` is `report assemble --report
report-plugins/testdata/report`, kept as a file because a spec's stdin is
static; regenerate it if that fixture changes. A consumer gate calls the runner
with `--allow-blocked`: blocked cases stay visible in the count and list, but a
deliberately uninstrumented command does not fail the gate. What every tool
fails today is recorded in `../handoff/conformance.md`.

## Packaging

### Checkout-only identity and shared release rule

Every tool is checkout-only until a named external consumer needs a module:
the sibling workspace or a clone is the only build environment. There is no
published Go module, `go install`/`@latest` path, pkg.go.dev page, remote, tag
or release in this step, and docs must not claim one. A checkout build reports
a development identity (`dev`, or the documented interface version where a
compatibility contract needs a number); a release archive is built only by
`scripts/release.sh` from an exact `v*` tag, which stamps the version through
`package_version_var` so the archive name, `version`/`--version` and
`--describe` agree. `--snapshot` builds the same bytes without a tag or
publication.

`scripts/release.sh` and `scripts/install.sh` implement packaging for a
checked-out tool. A tool supplies a trusted Bash file `.chainkit/package.sh`:

```bash
package_name=example
package_builds=("example=./cmd/example")
package_files=("README.md=README.md" "LICENSE=LICENSE")
# Optional: stamp this Go string variable; omit if the tool has its own version.
package_version_var=main.version
# Optional: use the tag without its leading v in names and stamped versions.
package_strip_v=1
```

Each build item is an archive-relative binary path followed by `=` and its Go
package; each file item is a repository-relative source followed by `=` and
its archive-relative destination. File items may be directories. A definition
may provide `package_validate tag version snapshot` to check release-specific
invariants and `package_stage directory tag version arch` to add generated
assets. `package_images tag version` runs for `--images`, and
`package_install ...` replaces the common binary selection when a tool has its
own supported installer interface (knowledgebase's client/server choices, for example).
Hooks can read the resolved `root`; these functions run trusted repository
code, not external input.

From a tool directory, run `../chainkit/scripts/release.sh --snapshot` to
build Linux amd64 and arm64 archives without a tag, or omit `--snapshot` for
a clean tree on an exact `v*` tag. The latter checks the tag but never
publishes it. `--root DIR` chooses the tool; `--output DIR` chooses the output
instead of `dist/`. Existing output files are never overwritten. The archives
and `SHA256SUMS` are reproducible for the same commit and toolchain. They are
Linux-only, name both `amd64` and `arm64` files, refuse to replace an existing
output, carry a non-executable `install.sh`, and an archive install goes to a
temporary prefix without Go. Each tool's local packaging test builds a
snapshot, checks the contents and checksum, installs it to a temporary prefix,
and runs the installed binary's `--version` and `--describe`.

`../chainkit/scripts/install.sh --root DIR --bin-dir DIR [binary ...]`
builds the named binaries, or all of them if none are named. Omitting
`--bin-dir` uses `$PREFIX/bin` or `~/.local/bin`. Each archive contains the
same installer and package definition; run `bash install.sh --bin-dir DIR`
from it to install the prebuilt binaries without Go. Archive installers are
deliberately non-executable so executable-discovery installers do not treat
them as tools. Tool-specific installation of non-binary assets uses the
`package_install` hook.

The reusable workflows in `.github/workflows/` run a tool's `scripts/check.sh`
and build/publish its tagged archives. `publish: false` uploads the archives as
an artifact instead, so a caller can run other release jobs before publishing.
Callers must use the same chainkit ref for the reusable release workflow and
its script checkout. When chainkit is private, the caller must pass a read
token as `chainkit-read-token` and enable access to the reusable workflows.
These workflows describe a future release; running the local archive tests
neither creates a tag nor publishes anything.
