# From scope to report

This is the phase 8 workflow: one project, from an agreed scope and a scan to a
validated report whose tables refresh without touching hand-written text. It
runs the same commands as [the chain test](../chains/test_inventory_to_report.py),
which is the executable specification for this page.

The record rules are in [protocol.md](protocol.md); the command, output and
documentation rules are in [style.md](style.md); terminal output follows
[design/terminal.md](design/terminal.md); shared words are in
[glossary.md](glossary.md). Each tool's own docs are linked where its stage
appears.

The example keeps three things in one project folder:

```
project/
├── scan.nessus
├── inventory.jsonl
└── report/
```

`inventory.jsonl` and `report/` are project data. Neither belongs in a public
repository. The test uses invented fixtures and temporary folders instead.

## 1. The path

| Stage | Command | Reads | Writes |
| --- | --- | --- | --- |
| Seed the report | `rpt new`, `rpt config set`, scope file | agreed scope | `report/` |
| Seed kb | server seed and `kb sync` | built-in definitions | four table entries |
| Make the inventory | `inventory init` | nothing | `inventory.jsonl` |
| Scan to assets | `nessie assets` | `.nessus` or nmap XML | `host`, `component`, `service` |
| Import the scan | `inventory import --scan` | those records | scan, sightings and assets |
| Assess | `inventory component get \| assetcycle check \| inventory import` | components | `inventory-assessment` |
| Verify | `inventory component verify` | component IDs and a note | decisions |
| Assess again | the same check pipeline | components | nothing new |
| Summarise | `inventory summary` | verified components and assessments | `inventory-summary` rows |
| Match and emit | `kb match --emit table` | summary rows | four `finding` records |
| Add to the report | `rpt scope match \| rpt finding add` | findings | finding files |
| Validate | `rpt validate` | the report | problems, or exit 0 |
| Refresh | `rpt finding set` | one emitted table | one section |

The stages are separate programs because each has one job. A filter passes
records and problems on; a sink reads its whole input before it changes
anything. That is why a failed match or import cannot leave half a report
behind.

## 2. Seed the report, its scope and the knowledge base

A report is the rpt folder described in
[rpt's report format](../../rpt/docs/report-format.md). Create it and give it
the agreed scope:

```sh
rpt new report
rpt config set --report report required_sections description remediation
cp agreed-scope.csv report/scope.csv
```

`rpt new` writes `rpt.yaml`, an empty `scope.csv`, `findings/` and `pages/`.
The table entries carry description and remediation, not a proof of concept,
so the chain test makes those the required sections. It writes the same
configuration directly as:

```yaml
format: 2
required_sections: [description, remediation]
```

The scope file needs `id` and `host` columns. The test's
[five-row fixture](../chains/testdata/assets-scope.csv) covers the fixture
network. A project can copy its own agreed file over the empty one, or add
rows with `rpt scope add --report report --host <host>`; see
[`rpt scope add`](../../rpt/README.md). `rpt scope match` later uses these rows
to attribute every finding target.

The four table entries come from kb. Each summary row carries a `finding`
value, and the seeded `report-finding` type uses that value as its key. The
checked-in definitions are:

- [`seed/keys.yaml`](../../knowledge-base/seed/keys.yaml) defines `finding`;
- [`seed/types/report-finding.yaml`](../../knowledge-base/seed/types/report-finding.yaml)
  defines the `finding` key and the `table` emit;
- [`seed/demo.jsonl`](../../knowledge-base/seed/demo.jsonl) holds one entry
  for each of `software`, `operating-system`, `network-device` and
  `hardware`.

A new server gets the built-ins, and `kb-server seed --demo` adds the sample
entries. Sync the client before matching, or use `--offline` after a sync.
An existing server keeps its saved type; an admin must add the `finding` key
and `table` emit there, as [kb's pipeline
guide](../../knowledge-base/docs/pipeline.md) describes. The chain test does
not use a running server: it serves these checked-in files from a fake KB on
the loopback interface.

Make the empty inventory:

```sh
inventory --file inventory.jsonl init
```

`inventory init` creates a private file. Every later command in this guide
names the same file. `--file` is the inventory's only location flag; the
`inventory` docs are in
[`inventory/README.md`](../../inventory/README.md).

## 3. Scan to assets, then import

```sh
nessie assets scan.nessus |
  inventory --file inventory.jsonl import --scan scan.nessus
```

`nessie assets` is a source. It reads a Nessus or nmap scan and emits one
`host`, then its `component` and `service` records, with a `problem` for
anything it had to skip. The fixture scan produces the same four kinds. The
`nessie` docs are in [`nessie/README.md`](../../nessie/README.md).

`inventory import` is a sink. It names the scan with `--scan`, matches assets,
stores components and services, and appends the scan's sightings. Its output
includes one `inventory-scan` record and the records it created or filled.
An upstream warning passes through; an upstream error leaves the file
untouched and exits 1. The matching and append-only rules are in
[`inventory/docs/import.md`](../../inventory/docs/import.md).

The chain imports assets only. Its assertions cover rows, identity and
tables, not the wording of a verdict. When scanner claims matter, import the
observations in the same scan:

```sh
{ nessie assets scan.nessus; nessie results scan.nessus; } |
  inventory --file inventory.jsonl import --scan scan.nessus
```

That is the shape in the import guide. If you import the streams separately,
name the same scan and date so they join; otherwise the inventory treats them
as two scans.

### Provenance and coverage

An import adds evidence; it never changes a verification, a rejection or an
override. Each observation keeps its source, the scan's ID and the date it
saw the thing. `component get` computes the current identity from the newest
sighting, so an older scan imported late cannot overwrite a newer value.

The scan record keeps its coverage and depth. `--coverage complete` is the
default. A filtered scan never proves that something is absent.
`--coverage filtered` records a partial run, and `--depth N` records a
shallower one. Only a later complete scan of equal or greater depth can mark a
component `not seen`. `--seen YYYY-MM-DD` supplies the date when the records
have no `observed_at`. The workflow chain uses the defaults: complete, depth
1, date from the scan.

The summary row keeps the proof for audit: `verification`,
`provenance.components`, `provenance.assessments` and `provenance.sources`,
plus `conflicts`, `not_seen` and `changed` when they apply. The six-column
report table does not copy those members. Keep the inventory, and the summary
stream when you need to inspect a row, as the audit trail.

## 4. Assess, verify, assess again

The first check reads the inventory's components, judges each one and imports
the verdicts:

```sh
inventory --file inventory.jsonl component get |
  assetcycle check --at 2026-12-09T12:00:00Z |
  inventory --file inventory.jsonl import
```

`inventory component get` emits the stored components with their computed
identity. `assetcycle check` is a filter: it reads `inventory-component`,
`component` and `observation` records, replaces each judged component with one
`assetcycle-assessment`, and passes everything else through. With no `--kb`
or `--vulnx` flag it calls no service. `--at` fixes the evaluation time so two
runs can be compared. The verdict members are `outdated`, `unsupported`,
`action`, `latest` and `reasons`; the exact identity is in `subject`, and the
inventory ID is copied to `subject_id`. See
[`assetcycle/docs/commands.md`](../../assetcycle/docs/commands.md).

`inventory import` maps each `assetcycle-assessment` to an
`inventory-assessment`. It requires `subject_id` to name a component that is
already in this inventory; an assessment of a foreign component is refused.
A verdict about the same identity at the same `assessed_at` is imported once.
The first import in the fixture creates one assessment for each of the 17
components.

### Verify or reject

A scan import leaves every component `unverified`. A person confirms the exact
identity with a note:

```sh
inventory --file inventory.jsonl component get --todo
inventory --file inventory.jsonl component verify C-001 C-002 --note "checked the vendor page"
inventory --file inventory.jsonl component reject C-009 --note "removed; stale registry entry"
```

`component verify` records the date, the note and the identity that was
checked. `component reject` records that the component is not real or not
wanted. A rejection is retained, so a later scan cannot present the same false
positive as new. A component seen again after rejection returns to the
`--todo` list for a decision, but it is never reported. A verified component
whose computed identity changes also returns to the list; the old decision
stays on record.

Hand-added components are verified by default. Scan-created components are
not, and import never changes a decision. `inventory summary` will not report
an unverified component. The test verifies all 17 fixture components with one
command:

```sh
ids=$(inventory --file inventory.jsonl component get | jq -r '.id')
inventory --file inventory.jsonl component verify $ids --note "checked the invented device page"
```

The verification rules are in the stored-model ADR,
[`inventory/docs/adr/0001-stored-model.md`](../../inventory/docs/adr/0001-stored-model.md),
and the user-facing summary is in
[`inventory/docs/summary.md`](../../inventory/docs/summary.md).

### Check again

Run the same pipeline a second time, after verification:

```sh
inventory --file inventory.jsonl component get |
  assetcycle check --at 2026-12-09T12:00:00Z |
  inventory --file inventory.jsonl import
```

The test expects three things. The assessments are byte-identical to the first
run, because verification changes the decision, not the evidence. The second
import prints no assessment records, because the same verdict was already
stored. And `inventory.jsonl` is unchanged byte for byte. If a real `--kb` or
`--vulnx` source returns different evidence between runs, the verdict can
change; `--at` fixes the clock, not the source data.

## 5. Turn verified components into summary rows

```sh
inventory --file inventory.jsonl summary
```

`inventory summary` is a source and works offline. It prints one
`inventory-summary` record per table row, then any `problem` records. The
fixture has 17 verified components and produces 17 rows: one network-device,
three operating-system, two hardware and eleven software rows. Two runs of the
same inventory are byte-identical.

A row is not one component. Components are grouped by finding, by report
identity (product, version, edition, build, CPE and the other identity
members) and by the assessment's facts. The asset and service place is not in
the key, so one product and version on many machines is one row whose
`targets` lists every affected asset. The `id` is `SUM-` and a hash of that
key; adding an asset to a row does not change it.

The four `finding` values are assigned in this order:

- `network-device`: every component on a `network-device` or `printer` asset;
- `operating-system`: an `os` component on any other asset;
- `hardware`: a `hardware` component on any other asset, its own finding;
- `software`: a `software` component on any other asset.

Rows sort by finding, product, version and ID. The six report columns are
`product`, `version`, `cves`, `unsupported`, `eol_date` and `targets`; the row
also keeps `outdated`, `action`, `latest`, `stale`, `assessment_status`,
`verified`, `verification`, `provenance` and `conflicts`. The full shape and
the exact flags are in
[`inventory/docs/summary.md`](../../inventory/docs/summary.md).

By default only verified components are reported. Unverified ones are left
out with one warning; `--include-unverified` previews them. A verified row
whose assessment is missing or no longer applies is refused with an error and
exit 1; `--allow-incomplete` prints it marked `stale` or `missing`, for a
preview only. A component a later complete scan did not see is left out
unless `--include-not-seen` is given. Rejected components are never printed.

## 6. Match the four table findings

```sh
inventory --file inventory.jsonl summary |
  kb match --type report-finding --emit table --require-all --quiet
```

`kb match` groups the summary rows by the `finding` key and emits each matching
entry once. The `table` emit writes one `finding` record per category, with
the entry's title, its standing description and remediation, and the Markdown
table in section **Outdated and unsupported**. It writes one table body row
per summary row, in first-seen order. The table has exactly these columns:

| Software | Version | CVEs | Unsupported | EoL Date | Affected assets |
| --- | --- | --- | --- | --- | --- |

`--require-all` turns a missing entry into an error and exit 1. `--quiet`
drops the missing-value summary and warnings, not errors. A row with an
unknown `finding` value is a key problem, and a row whose targets are not a
list fails its whole emit; no partial finding is written. The emit reads
`product` (or `software` or `name`), `version`, `cves`, `unsupported`,
`support.ends` (or `eol`, `eol_date`, `ends` or `support_end`) and `targets`
(or `assets` or `affected_assets`).

A summary row chooses the `finding` key itself, so `--key` is optional and
must be `finding` if given. The seeded entries, the six columns and the
existing-server update are documented in
[kb's pipeline guide](../../knowledge-base/docs/pipeline.md).

### The current CVE and EoL limit

`assetcycle-assessment` carries the judge's verdict, not the evidence behind
it. It has no `support` date and no `vulnx` match. `inventory summary`
therefore writes `cves.error: "not checked"` and no support date for these
rows. The table shows `Unknown` in the CVEs column and `—` in EoL Date. The
verdict is still stored, and the summary mapping already reads `support` and
`vulnx` evidence when an assessment has it. A later change to the assessment
kind can fill these columns without changing the table.

## 7. Add the findings to the report and validate

```sh
inventory --file inventory.jsonl summary |
  kb match --type report-finding --emit table --require-all --quiet |
  rpt scope match --report report |
  rpt finding add --report report
```

`rpt scope match` is a filter. It attributes each target that has a host but
no scope ID to the most specific row in `scope.csv`. It passes problems on.
`rpt finding add` is a sink. It reads the whole stream before writing, stores
one file per finding, and refuses the batch if any error problem is present.
It also refuses a target that has no scope ID, with a message to run
`rpt scope match` first. That refusal leaves the report unchanged. Add the
agreed scope row with `rpt scope add --report report --host <host>`, or use
`--drop-out-of-scope` when dropping the target is intended, then run the
pipeline again.

The test gets four findings, one for each category, each with the seeded
title, its standing text, the table and its targets. It then checks the report:

```sh
rpt validate --report report
rpt finding get --report report
```

`rpt validate` checks every finding against the report config and scope and
exits 1 on any error. `rpt finding get` prints the stored findings. The report
side of the chain is documented in
[`rpt/README.md`](../../rpt/README.md) and
[`rpt/docs/report-format.md`](../../rpt/docs/report-format.md).

## 8. Refresh one section and keep hand-written text

The table sits in its own section, so a refresh can replace that section and
nothing else. The chain test first writes hand text into the description and
remediation, and an old table into the section:

```sh
rpt finding set --report report F-001 description "Hand-written description kept by a table refresh."
rpt finding set --report report F-001 remediation "Hand-written remediation kept by a table refresh."
printf '| an old table |\n| --- |\n| stale |\n' |
  rpt finding set --report report F-001 "sections.Outdated and unsupported"
```

Then it emits the fresh table, selects the section for one finding, and sets
only that section:

```sh
inventory --file inventory.jsonl summary |
  kb match --type report-finding --emit table --require-all --quiet |
  jq -r 'select(.title == "Outdated or unsupported software") |
    .sections["Outdated and unsupported"]' > table.md
rpt finding set --report report F-001 "sections.Outdated and unsupported" < table.md
```

The test does the same for all four stored findings, one at a time, and after
each write checks that:

- only that finding's file changed;
- the hand-written description and remediation are still present;
- the old table is gone and the new one is in the section;
- a second write of the same table leaves the finding files byte-identical;
- `rpt validate` still passes at the end.

The section name must be exact, including its spaces and capitalisation.
`rpt finding set` takes its flags before the ID. With no value, it reads a
section's text from stdin, as above. It rewrites only the lines that change.

## 9. Troubleshooting

**`kb match` exits 1 and `rpt finding add` writes nothing.** The summary named
a `finding` with no entry, or a row could not be emitted. `--require-all`
turns the missing entry into an error. The error is a `problem` record, and
the writer refuses the whole batch, so the report is unchanged. Check the
four values and the seeded entries.

**`inventory summary` exits 1 for a verified component.** Its assessment is
missing or no longer applies to the verified identity. Run the check pipeline
and import it again. `--allow-incomplete` is a preview, not a repair.

**A component is absent from the summary.** It may be unverified, rejected or
not seen. Read the warning. Verify it, or use `--include-unverified` to inspect
it. A rejection is deliberate and stays out. Use `--include-not-seen` only for
a component a later complete scan did not see but that is still known to be
present.

**`rpt finding add` refuses a target with no scope ID.** The host is not in
`scope.csv`, so `scope match` could not attribute it. Add the agreed row with
`rpt scope add --report report --host <host>`, or use
`rpt scope match --drop-out-of-scope` when the target is genuinely out of
scope. The writer refuses the whole batch and the report stays unchanged.

**CVEs say `Unknown` and EoL says `—`.** This is the limitation in section 6:
the current assessment carries a verdict, not support or vulnerability
evidence. It is not a missing table row.

**The verdict changes between two checks.** A real `--kb` or `--vulnx` source
returned different evidence, or the clock moved. `--at` fixes the evaluation
time. With neither service named, the checker has only the records in front of
it and the fixture is stable.

**A repeated import adds assessments again.** It should not. The same verdict
about the same identity at the same `assessed_at` is imported once; the
inventory file stays byte-identical. If it does not, the subject IDs or the
assessment dates differ.

**A pipeline looks fine but the report changed.** Use `set -o pipefail`. When
a partial import would hurt, stage to a file:
`stage < in > out.jsonl && next < out.jsonl`. The sinks read all their input
before writing, but a killed process cannot send a problem. The staging rule
is in [protocol.md §7](protocol.md).

**`kb match` cannot reach a server.** Sync the client, or pass `--offline` to
match the cache. `inventory summary` itself needs no network.

**An older server has no table emit.** It keeps its saved `report-finding`
type. An admin adds the `finding` key and `table` emit in **Admin → Types**
using the seed file, then clients sync. See
[kb's pipeline guide](../../knowledge-base/docs/pipeline.md).

## 10. Run the workflow offline

The chain test is the reference run. It uses hand-written fixtures, a fake KB
on the loopback interface and temporary home, cache, inventory and report
folders. It never uses a real scan, service, credential, inventory or report.

From `chainkit/`, the full check builds the five binaries into `../bin` and
runs both chains:

```sh
../../refactor/box/run scripts/check.sh
```

After that, the phase 8 chain alone runs in about two seconds:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s chains \
  -p 'test_inventory_to_report.py' -v
```

The test starts `FakeKB` in process and serves the checked-in key and type
definitions and the four demo entries. It sets `KB_URL`, `KB_TOKEN` and a
temporary `KB_CACHE`, puts `../bin` and nessie's extensions on `PATH`, and
sets `NESSIE_BIN`. The scan is
[`nessie/testdata/scans/assets.nessus`](../../nessie/testdata/scans/assets.nessus);
the scope is [the five-row fixture](../chains/testdata/assets-scope.csv). The
invalid-summary case uses
[`chains/testdata/invalid-summary.jsonl`](../chains/testdata/invalid-summary.jsonl)
and checks that neither `kb match` nor `rpt finding add` changes the report.

The test builds the report with `rpt new` and the same configuration and
scope. It verifies all 17 components, checks twice, compares two summaries
byte for byte, adds four findings, writes hand text and an old table, then
refreshes each of the four sections. Those assertions are the acceptance
criteria for this page; when a command or flag here changes, the test and this
page change together.

## Where to read more

- Records, problems, roles and exit codes: [protocol.md](protocol.md).
- Command grammar, help and terminal behaviour: [style.md](style.md) and
  [design/terminal.md](design/terminal.md).
- Shared terms: [glossary.md](glossary.md).
- Inventory model: [`inventory/docs/adr/0001-stored-model.md`](../../inventory/docs/adr/0001-stored-model.md);
  import rules: [`inventory/docs/import.md`](../../inventory/docs/import.md);
  report rows: [`inventory/docs/summary.md`](../../inventory/docs/summary.md).
- Scanner output: [`nessie/README.md`](../../nessie/README.md).
- Assessment and evidence: [`assetcycle/docs/commands.md`](../../assetcycle/docs/commands.md)
  and [`assetcycle/docs/evidence-sources.md`](../../assetcycle/docs/evidence-sources.md).
- KB matching and the table emit: [`knowledge-base/docs/pipeline.md`](../../knowledge-base/docs/pipeline.md)
  and [`knowledge-base/README.md`](../../knowledge-base/README.md).
- Report format and validation: [`rpt/docs/report-format.md`](../../rpt/docs/report-format.md)
  and [`rpt/README.md`](../../rpt/README.md).
