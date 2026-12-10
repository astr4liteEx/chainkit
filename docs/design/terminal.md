# Terminal design

This is the one description of how a chainkit tool draws on a terminal:
colours, severities, tables, detail views, help, problems, widths, and what
happens with no colour. `chainkit/term` is its only implementation (step 3.2
of the rebuild plan); a tool never writes its own escape codes, borders or
widths.

It expands [style.md](../style.md) §4 (S4.1–S4.14) and
[protocol.md](../protocol.md) §3, which stay the contract. Rules here have
stable IDs beginning with **T**, so a test or a review can name one.

**What the tools do today.** They share the look, not the code: report and
prosecheck draw with lipgloss, knowledgebase and `cross-tool-plugins` write their own escape
codes, and scanparse has its own Rust code. This page describes what they share.
Where they differ it follows report, and every difference is recorded in the
rebuild's notes, `tools/handoff/differences.md`, outside this repository.
Three kinds of entry there need the user's eye: the rules this page takes
from the other tools because report has no equivalent (T3.4, T3.7, T4.3, T5.7,
T6.1); the three where it knowingly goes further than report (T4.4, T5.6, T9.3,
each a defect in report's drawing rather than a choice it made); and the two
where report does not yet meet a rule it already has (T4.1, T8.6).

| Tool | How it draws today |
| --- | --- |
| report | lipgloss, cobra and fang (`internal/cli/style.go`, `output.go`, `columns.go`, `clean.go`) |
| prosecheck | lipgloss, problems only (`problems/terminal.go`) |
| knowledgebase | own escape codes (`internal/cli/style.go`, `table.go`, `detail.go`, `diag.go`) |
| `inventory`, `assetcheck` | one package for both (`cross-tool-plugins/internal/cli/style.go`, `table.go`) |
| scanparse | own Rust code (`src/table.rs`, `src/diag.rs`) |

## 1. What is drawn, and when

- **T1.1** **Only terminal output is styled.** A record never carries a style,
  a colour or a padded field. Styling happens where output is written, not
  where records are built.
- **T1.2** **Draw from the records.** A table is drawn from the records the
  command has already encoded as JSON Lines, so what a pipe gets and what a
  terminal shows cannot drift apart.
- **T1.3** **One decision, in `main`.** `main` works out for each stream
  whether it is a terminal, whether colour is allowed and how wide it is, and
  passes that down (S11.3). Nothing below asks again, and nothing queries the
  terminal (T10.5).
- **T1.4** **stdout is records or tables; stderr is messages.** Tables appear
  only when stdout is a terminal and `--json` was not given (S4.1, S4.2).
  `--plain` writes plain lines and is never styled (P3.7).
- **T1.5** **On a terminal showing tables, a problem is only its stderr
  form** (S5.1, P3.2). Its `problem` record still goes down a pipe.
- **T1.6** **Tables are flushed when the command ends,** after the stderr
  messages it has already printed. A command that keeps running, such as
  `knowledgebase sync --watch`, flushes after each record instead, so a row appears when
  it happens.
- **T1.7** **A `tool table` command draws records piped to it** and passes
  them on unchanged off a terminal (S4.2), so `tool x | jq … | tool table`
  looks like the tool's own output.

## 2. Colour

- **T2.1** **Use the terminal's own 16 colours** (S4.10), so output follows
  the user's theme. No fixed palette, no hex colours, no background colours.

| Rule | Role | Colour | SGR | lipgloss |
| --- | --- | --- | --- | --- |
| **T2.2** | borders, quiet text, `info` | grey (bright black) | `90` | `Color("8")` |
| **T2.3** | secondary text, labels, counts | faint | `2` | `Faint(true)` |
| **T2.4** | headers, titles, a problem's message | bold | `1` | `Bold(true)` |
| **T2.5** | errors, `critical`, removed lines | red | `31` | `Color("1")` |
| **T2.6** | warnings, `medium`, needs attention | yellow | `33` | `Color("3")` |
| **T2.7** | `low`, in progress, a problem's gutter | blue | `34` | `Color("4")` |
| **T2.8** | finished well, added lines | green | `32` | `Color("2")` |
| **T2.9** | markdown headings | magenta | `35` | `Color("5")` |

- **T2.10** **One exception to the 16 colours:** `high` severity is the
  256-colour orange `38;5;208`, because ANSI has no orange and `high` must not
  look like `critical` or `medium`. Every tool already makes it.
- **T2.11** **Colour is never the only signal.** A severity, level or state is
  always its word as well, so the output reads with colour off, in a capture
  or by someone who cannot tell the colours apart.
- **T2.12** **Colour the text, not the space around it.** Padding, alignment
  gaps and borders stay outside the escape sequences, so a cell's colour never
  bleeds across a table and widths stay right.
- **T2.13** **Close what you open.** Every styled run ends with a reset, and
  no style spans a line ending.

## 3. Severities, levels and states

- **T3.1** **Severity words are `critical`, `high`, `medium`, `low` and
  `info`** (P1.11), in these colours. `critical` and `high` are also bold.

| Severity | Colour | SGR |
| --- | --- | --- |
| `critical` | bold red | `1;31` |
| `high` | bold orange | `1;38;5;208` |
| `medium` | yellow | `33` |
| `low` | blue | `34` |
| `info` | grey | `90` |

- **T3.2** **A severity this page does not name is printed plain.** report's
  report-specific `finding` severities come from the report's settings and may
  be any word (P1.11); they are never relabelled to be coloured.
- **T3.3** **Problem levels are `error` (bold red) and `warning` (bold
  yellow)** (S5.4), in a stream and in a table.
- **T3.4** **State words follow their meaning,** not their tool: green for
  done or healthy (`ready`, `passed`, `applied`, `published`, `ok`,
  `supported`, `fixed`), blue for under way or accepted (`pending`,
  `checking`, `approved`, `announced`), yellow for needs attention
  (`blocked`, `warned`, `end_of_sale`, `legacy`, `host-missing`), red for
  failed or gone (`failed`, `rejected`, `stale`, `deleted`, `forced`,
  `unreachable`, `end_of_life`, `new`), grey for not applicable or unknown
  (`withdrawn`, `skipped`, `unknown`, `unverified`). A new state word joins
  one of these five groups; it does not get a sixth colour.
- **T3.5** **A severity totals line goes under a table whose records have a
  severity:** how many, then each level present with its count, as
  `4 findings · critical 1 · high 1 · medium 1 · info 1`. The count and the
  separators are faint, each level is in its colour, and the noun is singular
  for one row.
- **T3.6** **The totals order is the report's severities where there is a
  report,** then any other level seen, in the order it was seen. Elsewhere it
  is `critical`, `high`, `medium`, `low`, `info`.
- **T3.7** **Any other table with more than one row gets a faint count line**
  with the kind's noun: `3 entries`, `12 assets`, `2 hosts`.

## 4. Widths

- **T4.1** **Prose wraps at 80 columns, or at the terminal's width when that
  is narrower** (S4.12). Wrapping breaks at spaces. Lines that start with a
  space or a tab, and code inside fences, are left exactly as they are, so
  they copy as written.
- **T4.2** **Width is read from stdout, once.** An unknown width is 0: nothing
  is cut, nothing is wrapped, and the layout is drawn as if it were wide
  enough. Off a terminal there is no width.
- **T4.3** **A table is sized to the width.** When it is wider, columns are
  narrowed in the order the kind's column list marks them: the prose columns
  first, those marked first before those marked second, each down to 12
  columns; then the widest remaining column, one column at a time, down to 4.
  An identifier is narrowed only when that is not enough. A table that still
  does not fit is drawn at its narrowest and the terminal wraps it.
- **T4.4** **A narrowed prose cell wraps at spaces, inside its row.** Wrapping
  never breaks a word that has no space in it, such as an ID, a host or a
  path: that is cut with `…` instead. Headers are cut with `…` too.
- **T4.5** **A cut is always visible,** marked with `…`, so nobody reads a cut
  value as the whole one.
- **T4.6** **Count in screen cells, not bytes or runes.** Wide and full-width
  characters take two cells, combining marks and format characters none. This
  is how padding, cutting, wrapping and a caret's position are worked out.

## 5. Tables

A table of four findings and one scope row at 100 columns, with its stderr
problem above it (colour stripped; `report table`):

```
warning[input] host with no results
  --> scan.nessus:12

╭──────┬──────────┬──────┬──────────╮
│ ID   │ HOST     │ PORT │ PROTOCOL │
├──────┼──────────┼──────┼──────────┤
│ S-02 │ 10.0.0.7 │ 8080 │ tcp      │
╰──────┴──────────┴──────┴──────────╯
╭───────┬──────────┬───────────────────────────────────────────┬───────────╮
│ ID    │ SEVERITY │ TITLE                                     │ SCOPE     │
├───────┼──────────┼───────────────────────────────────────────┼───────────┤
│ F-003 │ critical │ Unauthenticated administrative interface  │ S-02      │
│ F-004 │ high     │ Outdated OpenSSH with known remote issues │ S-02,S-03 │
│ F-005 │ medium   │ TLS certificate expired three months ago  │ S-03      │
│ F-006 │ info     │ Service banners disclose product versions │ S-03      │
╰───────┴──────────┴───────────────────────────────────────────┴───────────╯
4 findings · critical 1 · high 1 · medium 1 · info 1
1 warning
```

- **T5.1** **A rounded box with a grey border:** `╭┬╮`, `├┼┤`, `╰┴╯`, `│` and
  `─`. One space of padding on each side of every cell. The border, the rules
  and the bars are grey; nothing else is.
- **T5.2** **Headers are bold and UPPERCASE,** one word where one word will
  do: `ID`, `HOST`, `SEVERITY`, `END OF SUPPORT`.
- **T5.3** **One table per kind, and a fixed order.** Each kind has a fixed
  column list; the kinds print in a fixed order, whatever order they arrived
  in. Rows keep the stream's order, so the command, not the drawing, decides
  what comes first.
- **T5.4** **A kind with no table is not drawn as one.** Its records are
  printed after the tables, one cleaned line each, so nothing piped in to be
  shown is lost.
- **T5.5** **A cell is one line.** Newlines, carriage returns and tabs in data
  become spaces (T9.2). A list is joined with `,`, an object is its compact
  JSON, a missing member is an empty cell, and a boolean is `true` or `false`.
- **T5.6** **A number is shown as the record writes it.** Reading a record
  must not reformat `1000000` as `1e+06` or drop a trailing digit.
- **T5.7** **Columns that count things are right-aligned.** Everything else is
  left-aligned, padded with spaces.
- **T5.8** **An empty column stays.** A gap in a table is information: it
  shows that an action or a member does not apply to that row (S2.3).
- **T5.9** **One record is still one row.** A kind with many members and one
  record at a time, such as `version` or `status`, has a one-row table like
  any other, or a detail view (§6) where it has one. There is no field-and-value
  table.
- **T5.10** **A `problem` record a tool cannot read as a problem is drawn as a
  row** in a problem table, with its path, line, level, rule and message, so
  a broken problem is still seen.

The first two findings at 60 columns and at 40, as T4.3 and T4.4 require them:
the prose column narrowed and wrapped at its spaces, and words with no space in
them, headers included, cut with `…`.

```
╭───────┬──────────┬─────────────────────────────┬─────────╮
│ ID    │ SEVERITY │ TITLE                       │ SCOPE   │
├───────┼──────────┼─────────────────────────────┼─────────┤
│ F-003 │ critical │ Unauthenticated             │ S-02    │
│       │          │ administrative interface    │         │
│ F-004 │ high     │ Outdated OpenSSH with known │ S-02,S… │
│       │          │ remote issues               │         │
╰───────┴──────────┴─────────────────────────────┴─────────╯
```

```
╭───────┬───────┬───────────────┬──────╮
│ ID    │ SEVE… │ TITLE         │ SCO… │
├───────┼───────┼───────────────┼──────┤
│ F-003 │ crit… │ Unauthentica… │ S-02 │
│       │       │ administrati… │      │
│       │       │ interface     │      │
│ F-004 │ high  │ Outdated      │ S-0… │
│       │       │ OpenSSH with  │      │
│       │       │ known remote  │      │
│       │       │ issues        │      │
╰───────┴───────┴───────────────┴──────╯
```

The 100-column drawing above is report's own output. The two narrow ones differ
from it in one cell: report breaks `S-02,S-03` across two lines today, where T4.4
cuts it. That difference, and the alternative of keeping one row per record and
cutting only, are in `tools/handoff/differences.md` §4.

## 6. Detail and reading views

- **T6.1** **One record, one view.** When a terminal would show exactly one
  record of a kind that has a detail view, it shows the detail view instead of
  a one-row table. Two or more of that kind go back to the table.
- **T6.2** **A detail view is built from a few parts,** and nothing else:
  - a **title**, bold, on the first line;
  - a **facts line**: short values joined by a faint `  ·  `, empty ones left
    out;
  - **fields**: `label:` faint, then the value, one per line, empty ones left
    out;
  - **sections**: a bold heading, then indented lines;
  - **prose**: cleaned and wrapped (T4.1);
  - a **document**: markdown shown as written (T6.4);
  - **list items**: `  - ` and a hanging indent.
- **T6.3** **A reading view separates records with grey rules:** one above the
  first, one under each record's header, and one after its body, so one rule
  separates two records. The rule is as wide as the reading width, or as the
  header when that is wider.
- **T6.4** **Markdown is shown as written, for reading, not rendered:**
  heading lines magenta and bold, fences faint, prose wrapped at the reading
  width, and code inside fences never wrapped or re-indented, so it copies as
  written.
- **T6.5** **A diff keeps its markers.** `+` lines green, `-` lines red, and
  the sign stays in the text, so the diff reads with colour off.
- **T6.6** **A run of checks is a name, a state word in its colour and a
  faint note,** in aligned columns, with each problem's message faint and
  indented under it.
- **T6.7** **Paths under the user's home are shown as `~/…`.**
- **T6.8** **A question is a rounded box with a yellow border,** as report asks
  one, so a confirmation cannot be mistaken for output. It is asked only when
  stdin and stderr are both terminals; elsewhere the command needs `--yes`
  (S9.6).

scanparse's one-record scan view, with faint labels in a column, and knowledgebase's status
view, with bold labels and facts joined by faint dots. Both are real output:

```
Fixture compliance
  File            scanparse/testdata/scans/compliance.nessus
  Policy          Fixture audit
  Hosts           1
  1 result · medium 1
```

```
server   none configured · not asked (--offline)
cache    ~/.local/share/kb/cache.sqlite · cursor 0 · never synced
pending  0 changes
```

## 7. Help and usage

- **T7.1** **Help comes from cobra and fang** (S2.31), with one cobra
  command per entry, so help, `--describe`, the `help` listing and completion
  cannot drift apart. No tool writes its own help layout.
- **T7.2** **fang draws it with the ANSI colour scheme**
  (`fang.WithColorSchemeFunc(fang.AnsiColorScheme)`), so help follows the
  user's theme like everything else. fang's own version, manpage and
  completion commands are off; the tool owns `version` and `completion`
  (S2.16, S2.17).
- **T7.3** **Asked-for help goes to stdout and exits 0. Help after a usage
  error goes to stderr and exits 2** (S4.6, S2.6). The bare tool name is a
  usage error.
- **T7.4** **A usage error is one short message and where to look:** on a
  terminal, fang's error heading, the message, then
  `Run 'tool command --help' for usage.`; off a terminal, two plain lines,
  `tool: <message>` and the same hint. The message is lowercase, with no final
  full stop (S14.6).
- **T7.5** **`help` prints `command` records,** so a terminal gets the
  commands as a table and a pipe gets records (S2.15). A command's own
  `--help` prints text.

## 8. Problems on a terminal

- **T8.1** **A problem on a terminal is compiler-style** (S4.8), in this
  layout:

```
error[input] line is not a JSON object
  --> scan.jsonl:3

warning[spell/SpellCheck] Did you mean to spell `recieved` this way?
  --> notes.md:3:12
   |
 3 | The client recieved a reset email.
   |            ^^^^^^^^

1 error, 1 warning
```

The first problem has no source line to show, as a record stream has none; the
second has one, with its caret span.

- **T8.2** **The first line is the level, its rule in brackets, then the
  message.** The level and the brackets are in the level's colour and bold,
  the message is bold. With no rule, the level stands alone.
- **T8.3** **The second line points at the place:** two spaces, a blue `-->`,
  then `path:line:column`, leaving out what is not known. A problem with no
  path has no such line.
- **T8.4** **The source line is shown when there is one to show,** between
  blue `|` bars, with the line number in blue in the gutter and the gutter
  padded to its width. Carets under the span are in the level's colour, and
  the first caret sits under the column's character, counted in screen cells
  (T4.6). Where a tool has no source to show, as knowledgebase has none for a record
  stream, the block is left out rather than guessed at.
- **T8.5** **A blank line follows each problem, and the totals come once at
  the end:** `N errors, M warnings`, each part in its colour, joined by `, `,
  and only when something was printed.
- **T8.6** **Off a terminal each message is one line** (P3.2, S4.7):
  `tool: path:line:column: [warning: ]message`, with whatever is not known
  left out, and the message on one line. This is the only stderr form in a
  pipe: no colour, no block, no totals.
- **T8.7** **Problems are printed in the order they happen,** before the
  tables that follow at the end (T1.6).
- **T8.8** **Under `--plain`, problems go to stderr only** (P3.7), in the
  one-line form.

## 9. Text from data is cleaned

- **T9.1** **Clean every string that comes from data** before it is shown:
  scan output, documents, messages from a backend, file names, anything a
  client or a scanner wrote (S4.13). Nothing in it may drive the terminal.
  This is the rule it costs most to get wrong, and the reason there is one
  implementation.
- **T9.2** Control characters are written as visible escapes: C0 and C1
  controls, `DEL`, and the bidirectional controls that reorder a line
  (`U+061C`, `U+200E`, `U+200F`, `U+202A`–`U+202E`, `U+2066`–`U+2069`) become
  `\xNN` or `\uNNNN`. Bytes that are not UTF-8 become `\xNN`. The text still
  shows what was there, escaped, rather than being dropped.
- **T9.3** `U+2028` and `U+2029`, the line and paragraph separators, are
  escaped too. They are not control characters, but they break a line where
  the layout does not expect it. knowledgebase and `cross-tool-plugins` already escape
  them; report does not, and this is one of the three places where this page goes
  further than report.
- **T9.4** **On one line,** newline, carriage return and tab become a single
  space, and `CRLF` counts once. **In a block,** newline and tab stay, and
  `CRLF` becomes a newline.
- **T9.5** **Cleaning is not escaping for a shell or for JSON.** A record
  carries the original string; only what is drawn is cleaned.
- **T9.6** **Never print a secret** (S4.14). Show a preview, `q7Rz…(31
  chars)`, or a hash, in tables, in stderr messages and in a message quoted
  from a backend.

## 10. With no colour, and other environments

- **T10.1** **`NO_COLOR` set to anything, or `TERM=dumb`, turns colour off**
  (S4.11). The layout, the box characters, the words and the markers all stay,
  so the output still reads and still lines up.
- **T10.2** **With `NO_COLOR`, bold and faint stay;** they are not colours,
  and they carry the structure. With `TERM=dumb` every escape goes.
- **T10.3** **Off a terminal, nothing is styled at all** (S4.11). A pipe or a
  file gets records, or plain text with no escape sequences. Whether the stream
  is a terminal is settled first, and only then is anything styled, so no
  environment variable — `CLICOLOR_FORCE` included — can colour a pipe.
- **T10.4** **A width of 0 behaves as in T4.2.** Colour and width are decided
  apart: `NO_COLOR` in a wide terminal still sizes tables.
- **T10.5** **Never query the terminal, and never move the cursor.** No OSC
  queries for the background, no alternate screen, no cursor movement, no
  spinners or progress bars. A command-line tool writes lines and nothing
  else; interactive drawing belongs to `chainkit/tui`.
- **T10.6** **The box characters assume a UTF-8 terminal.** There is no ASCII
  fallback, and none is planned: these are Linux tools in a UTF-8 locale, and
  every tool today draws the characters unconditionally. A terminal that
  cannot show them is told to use `--json`.

## 11. Testing the drawing

- **T11.1** **Golden files, with the escapes in them.** `testdata/` holds
  records and the exact bytes they draw, so a change of colour, padding or
  border shows up as a diff.
- **T11.2** **Every golden is drawn twice, coloured and plain,** and at
  several widths: 100, 80, 60, 40 and unknown. The narrow ones are where
  cutting, wrapping and alignment break.
- **T11.3** **Cases that must be covered:** a severity table with its totals,
  a table with a count line, a kind with no table, a one-record detail view, a
  reading view with markdown and a fence, a problem with and without a source
  line, a problem with a caret span, wide characters, a cell holding escape
  codes and invalid UTF-8, and a secret.
- **T11.4** **Capture through a pty of a known size,** so the width is the
  test's choice, not the test runner's. A golden holds no terminal query, no
  cursor movement and no trailing whitespace beyond what the layout needs.
- **T11.5** **`NO_COLOR`, `TERM=dumb`, a pipe and a closed pipe each have a
  test.** A closed pipe is a quiet exit, not an error (S4.5).
