# Shared glossary

These terms are used by more than one tool. Each tool's glossary keeps the
details particular to that tool. The record and diagnostic rules are in
[protocol.md](protocol.md).

## Records and diagnostics

**Record**:
One JSON object exchanged in a JSON Lines stream. Its `kind` names its schema.
_Avoid_: object, row, message

**Record kind**:
The name of a record's schema, carried in its `kind` member. Each kind has one
owner, which defines and publishes its schema.
_Avoid_: record type

**Record stream**:
A sequence of records in JSON Lines, often passed between commands on standard
input and output.
_Avoid_: live stream (knowledgebase's live stream carries invalidations, not records)

**Problem**:
A diagnostic reported as a `problem` record, such as a broken rule or an
operational error. It can describe an error or a warning and, when known, a
location.
_Avoid_: error or warning (these are levels), lint error, lint, violation,
finding (that belongs to a report), alert, issue

## Reports and inventories

**Report**:
A plain folder holding a report's config, scope, pages and findings; the only
state report has. Engagement details, such as client, dates and title, belong to
whatever manages the project, not to the report.
_Avoid_: project, engagement folder, workspace

**Finding** (report finding):
One issue found during a test and recorded in an report report.
_Avoid_: issue, vuln, vulnerability, scanner result

**Report page**:
Report-level prose, such as an executive summary, methodology or conclusions,
stored as a Markdown file in `pages/`. It has a title and an ID, and the report
config orders pages around the findings.
_Avoid_: front matter, chapter, appendix finding

**Scope row**:
One entry of the agreed scope in an report report's `scope.csv`: a host, address
range or wildcard domain, optionally narrowed by port and protocol.
_Avoid_: scope item, asset, in-scope host

**Target** (report target):
One place a finding was found, attributed to a scope row: the row's ID, where
inside it when needed, and optionally a port and protocol. A finding has one
or more targets.
_Avoid_: asset, affected host (in data), endpoint

**Report asset**:
Evidence as an assembled report report gives it: its reference as written, its
path in the report, its absolute file, and its media type.
_Avoid_: asset alone across tools, evidence (the file in the report), attachment

**Inventory asset**:
A device in one project inventory, identified by an inventory ID.
_Avoid_: asset alone across tools, scope row (the agreed scope belongs to report)

## Changes and external programs

**Revision** (rev):
An opaque value representing the state of something when read, compared for
equality. A write given a stale revision does not overwrite the newer state.
_Avoid_: version, etag, hash (an implementation detail)

**Backend**:
An existing program that another tool runs to do a job, such as checking
spelling or finding secrets. The caller wraps the backend and translates its
results.
_Avoid_: engine, tool (alone), dependency, plugin or check (the caller wraps
the backend)
