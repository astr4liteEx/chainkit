# Web design

This is the one description of how a chainkit tool draws a web view:
principles, colours and themes, type, spacing, layout, navigation, the
components with their states, forms, tables, live updates, accessibility,
security and wording. It is the counterpart of
[design/terminal.md](terminal.md) for tools that serve HTML, and it uses the
same severity colours, state words and problem wording, so one tool reads the
same way on a terminal and in a browser.

It expands [style.md](../style.md) §4 and §10, and
[protocol.md](../protocol.md) §3, which stay the contract. Rules here have
stable IDs beginning with **W**, so a test or a review can name one.

**Where it comes from.** knowledgebase's admin UI is the only web view in the ecosystem
today, and it is the source of almost everything here: one hand-written
stylesheet (`web/static/app.css`, 1177 lines), 21 Go `html/template` files,
`app.js`, `theme.js`, `live.js`, the design note `.design/12-admin-ui.md`,
`docs/admin-ui-checklist.md` and ADRs 0005 (server-rendered), 0009 (templates
not code), 0013 (the dashboard look), 0015 (live invalidations), 0018 (UI
preferences, proposed) and 0019 (public information). Step 2.7 of the rebuild
plan reviewed it page by page in both themes at four widths, measured
contrast, focus, labels and headings in a browser, and recorded the result in
`tools/handoff/web-design.md`, outside this repository, with 112 screenshots.
The values and ratios below are from that run or computed from the same
colours.

That review has its own numbering — `C1`–`C12` for what is consistent,
`W1`–`W19` for what is not, `A1`–`A11` for accessibility, `K1`–`K8` for what
is knowledgebase's alone. Those are findings, not rules. A rule on this page always has
a dot in it: `W6.2`.

**Where knowledgebase does not meet these rules yet.** Nineteen rules below are written
the way the review asked for them, rather than the way knowledgebase draws them today.
They are defects the review found and reproduced, not new ideas, and each
names the finding it comes from: W2.8 (A1, W8), W2.9 and W12.3 (A2), W2.10
(A3), W5.9 (W15), W6.2 (W1), W6.3 (W4, A8), W6.5 (W2), W6.6 (W3), W6.9
(W18), W7.2 (W7), W7.3 (W9), W7.12 (W5), W7.18 (W16), W8.10 (W12), W8.11
(W14), W9.8 (W11), W12.5 (A9) and W14.4 (W10). Changes that are a matter of
taste rather than a defect are not rules: they are in §17, for the user to
decide (step 12.3 of the plan). What belongs to knowledgebase alone is in §16.

## 1. What a web view is, and when

- **W1.1** **A web view is optional.** Every tool is complete from the
  command line; a web view adds a way to read and administer what the tool
  already does, and it never becomes the only way to do something.
- **W1.2** **The server renders HTML.** Go `html/template` (or the tool's
  equivalent), one page per request, no client-side framework, no bundler and
  no build step. The templates hold the markup; the handlers hold the
  decisions (knowledgebase ADR 0005, 0009).
- **W1.3** **A page shows what the records say.** Everything on a page comes
  from the same values the tool writes as records, so a page and a pipe cannot
  drift apart. The web adds presentation, never data of its own (compare
  T1.2).
- **W1.4** **Every action is a form or a link,** and works with JavaScript
  turned off. JavaScript is an enhancement: a control that needs it is
  rendered with `hidden` and revealed by the tool's own script, so nothing
  dead is ever shown.
- **W1.5** **Assets are first-party and served from the tool.** One
  stylesheet, the tool's own scripts, vendored third-party scripts with their
  version pinned, and self-hosted fonts. No CDN, no analytics, no external
  request at all: a page must render on a network with no route off it.
- **W1.6** **GET never changes anything.** Reads are GET and are safe to
  repeat, prefetch or refresh; every change is a POST with a CSRF token
  (§13). A change that cannot be undone gets its own confirmation page or
  disclosure (W7.13).
- **W1.7** **One stylesheet, custom properties for the palette.** Both themes
  are one set of properties on `:root` and `:root[data-theme="light"]`; no
  component carries a literal colour.
- **W1.8** **Say who the view is for.** A view's audience — a trusted network,
  a single administrator, the public — is written down in the tool's ADRs, and
  the rules that follow from it (sessions, rate limits, what may be shown)
  belong there, not in the templates.

![knowledgebase's dashboard in the dark theme at 1440 px](web/dashboard-dark-1440.png)

## 2. Colour and themes

Values are knowledgebase's, measured on the running server. Both themes are built from
four surfaces, four text tiers, an accent and four meaning colours.

| Token | Dark | Light |
| --- | --- | --- |
| `--color-bg` (page) | `hsl(240 8% 9%)` | `hsl(240 8% 94%)` |
| `--color-widget` (card) | `hsl(240 9% 10%)` | `hsl(240 10% 98%)` |
| `--color-widget-border` | `hsl(240 9% 13%)` | `hsl(240 8% 87%)` |
| `--color-widget-shadow` | `hsl(240 7% 8%)` | `hsl(240 8% 89%)` |
| `--color-separator` | `hsl(240 9% 14%)` | `hsl(240 8% 89%)` |
| `--color-highlight-bg` | `hsl(240 8% 15%)` | `hsl(240 8% 92%)` |
| `--color-input` | `hsl(240 9% 8%)` | `#fff` |
| `--color-input-border` / hover | `hsl(240 8% 19%)` / `26%` | `hsl(240 7% 80%)` / `66%` |
| `--color-text-highlight` | `hsl(240 8% 85%)` | `hsl(240 10% 14%)` |
| `--color-text-paragraph` | `hsl(240 8% 73%)` | `hsl(240 8% 24%)` |
| `--color-text-base` | `hsl(240 8% 58%)` | `hsl(240 6% 38%)` |
| `--color-text-subdue` | `hsl(240 8% 35%)` | `hsl(240 5% 62%)` |
| `--color-primary` (accent) | `hsl(43 50% 70%)` | `hsl(36 80% 31%)` |
| `--color-on-primary` | `hsl(240 9% 10%)` | `#fff` |
| `--color-positive` | `hsl(95 40% 66%)` | `hsl(110 55% 27%)` |
| `--color-negative` | `hsl(0 70% 70%)` | `hsl(0 65% 43%)` |
| `--color-warning` | `hsl(28 75% 66%)` | `hsl(25 85% 35%)` |
| `--color-info` | `hsl(210 55% 72%)` | `hsl(212 65% 38%)` |

- **W2.1** **Four surfaces, one behind the other:** the page, a card on it,
  the card's edge, and a field inset in the card. Nothing invents a fifth;
  depth comes from the border and one flat shadow (`0 3px 0 0` in the shadow
  colour), never from a gradient or a blur.
- **W2.2** **Four text tiers, by job:** `highlight` for titles, values and
  identity; `paragraph` for body text; `base` for labels, meta lines and
  secondary text; `subdue` for marks that are not text (W2.8).
- **W2.3** **The accent is for one thing at a time:** the current navigation
  item, links, the primary button, the focus ring and the required star. It is
  not a decoration and never fills a large area.
- **W2.4** **Four meaning colours, with the same meanings as the terminal:**
  `positive` for done or healthy, `negative` for failed or gone, `warning`
  for needs attention, `info` for under way or accepted (T3.4). A fifth
  meaning does not get a fifth colour.
- **W2.5** **Both themes are complete.** Every component is drawn in both; a
  theme is never a filter or an inversion of the other, and no component is
  readable in one theme only. `color-scheme` is set for each theme, so form
  controls, scrollbars and the browser's own chrome follow.
- **W2.6** **The theme choice is the reader's, applied before the first
  paint.** A small script in `<head>`, loaded without `defer`, reads the saved
  choice and sets `data-theme` on `<html>`, so there is no flash of the other
  theme. knowledgebase defaults to dark and remembers the toggle per browser
  (`localStorage`, ADR 0013); whether a tool also follows the system setting
  is in §17.
- **W2.7** **Colour is never the only signal** (T2.11). A severity, a level, a
  state, a diff line and an alert each carry their word or their marker as
  well, so the page reads in greyscale, in a screenshot and for a reader who
  cannot tell two hues apart.
- **W2.8** **Text meets 4.5:1 against the surface behind it;** large text
  (over 18.66 px bold or 24 px) meets 3:1. The lowest text tier that may
  carry words is `--color-text-base` (5.33:1 dark, 6.36:1 light on a card).
  `--color-text-subdue` is 2.33:1 and 2.68:1, so it is for generated marks
  only — the `·` between meta items, list markers, a horizontal rule, an
  arrow glyph — and never for a word, a number, a placeholder or the `—` that
  means "no value". A dimmer text tier, if one is ever wanted, needs at least 54 %
  lightness in dark and at most 47 % in light at these hues. (Review A1, W8.)
- **W2.9** **One focus indicator:** `:focus-visible { outline: 2px solid
  var(--color-primary); outline-offset: 2px }`, on every focusable thing,
  links, buttons and fields alike. The accent ring measures 10.3:1 in dark
  and 5.4:1 in light against a card, far above the 3:1 that a non-text
  indicator needs. Fields do not get a weaker ring of their own, and nothing
  uses bare `:focus`, which also fires on a mouse click. (Review A2.)
- **W2.10** **A control's resting boundary meets 3:1** against the surface it
  sits on (WCAG 1.4.11), so an empty field can be found without hovering it.
  At these hues that means at least 42 % lightness in dark and at most 59 %
  in light; knowledgebase's `--color-input-border` is 1.31:1 and 1.58:1 today. (Review
  A3.)
- **W2.11** **Tints are mixed from the meaning colour,** not hand-picked:
  `color-mix(in srgb, var(--color-negative) var(--tint), transparent)` for a
  row or a diff line, a smaller `--alert-tint` for an alert's fill. One tint
  value per theme keeps every tinted thing at the same strength.
- **W2.12** **No background colour behind body text** beyond these surfaces
  and tints, and no coloured text on a coloured fill except the primary
  button, whose pair (`--color-primary` with `--color-on-primary`) is defined
  as a pair.

## 3. Severities, levels and states

The web has no severity scale today: knowledgebase renders a finding's `severity` as an
ordinary field value, and the word `severity` appears nowhere in its
stylesheet, templates or scripts. These five colours are therefore new. They
carry exactly the meanings of T3.1, `high` included, which keeps its own
orange so that it cannot be read as `critical` or as `medium`.

| Severity | Token | Dark | Light | Weight |
| --- | --- | --- | --- | --- |
| `critical` | `--sev-critical` = `--color-negative` | `hsl(0 70% 70%)`, 6.50:1 | `hsl(0 65% 43%)`, 6.12:1 | 700 |
| `high` | `--sev-high` | `hsl(32 85% 62%)`, 8.58:1 | `hsl(28 90% 33%)`, 5.54:1 | 700 |
| `medium` | `--sev-medium` | `hsl(48 80% 58%)`, 10.83:1 | `hsl(45 95% 27%)`, 5.13:1 | 400 |
| `low` | `--sev-low` = `--color-info` | `hsl(210 55% 72%)`, 8.56:1 | `hsl(212 65% 38%)`, 6.40:1 | 400 |
| `info` | `--sev-info` = `--color-text-base` | `hsl(240 8% 58%)`, 5.35:1 | `hsl(240 6% 38%)`, 6.38:1 | 400 |

Ratios are against a card; against the page background every one is higher,
and all ten pass AA for body text.

- **W3.1** **Severity words are `critical`, `high`, `medium`, `low` and
  `info`** (P1.11, T3.1), in these colours, with `critical` and `high` bold —
  the weight that the terminal gets from `1;31` and `1;38;5;208`.
- **W3.2** **A severity is always its word,** in a `.sev` span whose class
  names the level. It is never a bare dot, a bar or a colour in a cell.

```html
<span class="sev sev-high">high</span>
```

- **W3.3** **A severity this page does not name is printed plain** (T3.2). A
  report's own severity words come from its settings and may be anything; they
  are never relabelled to be coloured.
- **W3.4** **Problem levels are `error` (`--color-negative`) and `warning`
  (`--color-warning`), both bold** (S5.4, T3.3).
- **W3.5** **State words follow their meaning, not their tool,** in the same
  five groups as T3.4. knowledgebase's `.status-*` classes already agree one for one;
  the web adds `valid`/`invalid` and the `*-after-force` family, which the
  terminal has no equivalent of yet.

| Group | Colour | Words |
| --- | --- | --- |
| done, healthy | `--color-positive` | `ready`, `passed`, `applied`, `published`, `ok`, `supported`, `fixed`, `valid`, `passed-after-force` |
| under way, accepted | `--color-info` | `pending`, `checking`, `approved`, `announced` |
| needs attention | `--color-warning` | `blocked`, `warned`, `end_of_sale`, `legacy`, `host-missing`, `warned-after-force` |
| failed, gone | `--color-negative` | `failed`, `rejected`, `stale`, `deleted`, `forced`, `invalid`, `unreachable`, `end_of_life`, `new`, `failed-after-force`, `queued-after-force` |
| not applicable, unknown | `--color-text-base` | `withdrawn`, `skipped`, `unknown`, `unverified`, `skipped-after-force` |

- **W3.6** **A new state word joins one of those five groups.** It does not
  get a sixth colour, and it is added to both this table and T3.4 together.
- **W3.7** **The state component is a dot and the word,** and the dot's shape
  carries meaning as well as its colour: filled for a settled state, a ring
  for one in progress (`pending`, `checking`), a rotated square for `forced`.
  One partial draws it everywhere.

```html
<span class="status status-ready">ready</span>
<span class="status status-checking">checking</span>
<span class="status status-forced">forced</span>
```

- **W3.8** **The web's `--color-warning` is an amber,** between the severity
  orange and the severity yellow, because knowledgebase uses it for alerts and states
  already. So a `high` severity and a `warned` state can look alike at a
  glance; they are told apart by their words (W2.7) and by sitting in
  different columns. §17 offers the alternative.

## 4. Type

- **W4.1** **One family, one scale.** knowledgebase sets JetBrains Mono everywhere, with
  a monospace stack behind it, because its content is slugs, keys, revisions,
  paths, records and diffs, which line up in a monospace face. The scale is
  11, 12, 13, 14, 15, 17 and 20 px (`--fs-h6` … `--fs-h1`), body 13 px,
  line-height 1.6. Whether every tool's view uses this face is in §17.
- **W4.2** **Fonts are self-hosted and preloaded,** two weights at most
  (400 and 700), `font-display: swap`, with a system stack behind them.
- **W4.3** **Headings are not bold.** They are weight 400 in
  `--color-text-highlight`, one or two steps larger than body text; `strong`
  is the only weight-700 run in prose. Size and colour carry the hierarchy,
  which keeps a dense page quiet.
- **W4.4** **Uppercase with letter-spacing marks a label, not a heading:**
  widget titles, table headers, `legend`, the eyebrow and section links. Any
  text a reader must read as a sentence is sentence case.
- **W4.5** **Prose is capped at 82ch** (`.prose`), and so is a form's measure
  (W8.10). Code and records are never wrapped to a measure; they wrap or scroll
  as written.
- **W4.6** **Numbers and identifiers do not change in the browser.** No
  thousands separators invented in CSS, no small-caps, no ligatures
  (`font-variant-ligatures: none`), so a revision or a key reads exactly as
  the record holds it (T5.6).

## 5. Spacing, layout and the page frame

- **W5.1** **A page is a column of blocks, one gap apart:** optional alerts,
  an optional page head, then widgets or one of the three grids. The frame is
  `header` → `main#main` → `footer`, inside a `--content-max` of 1600 px with
  `--content-pad` of 24 px.
- **W5.2** **Three grids, and no more:** a dashboard
  (`300px / 1fr / 300px`), a split (`1fr / 340px`) for an object with its
  side matter, and halves (`1fr / 1fr`). A fourth layout is a sign that a
  page is doing two jobs.
- **W5.3** **Spacing comes from the tokens:** `--widget-gap` 23 px between
  blocks, `--column-gap` 25 px between columns, `--widget-pad-y`/`-x` 15 × 17
  px inside a card, `--radius` 5 px (4 px on controls, 3 px on chips),
  `--control-height` 36 px. No component sets a margin that the tokens do not
  explain.
- **W5.4** **Five breakpoints, each with a reason:** 1340 px the header's
  tools wrap to their own row, 1300 px the dashboard drops to two columns,
  1100 px the split becomes one column, 900 px everything becomes one column
  and multi-column form grids collapse, 640 px the padding tightens and
  non-essential header text is dropped. `@media (pointer: coarse)` raises
  controls to 44 px.
- **W5.5** **One column is the narrow layout.** A narrow page is the same
  page in one column, in the same order as the wide one; nothing is hidden
  that a wide window shows, and nothing appears that it does not.
- **W5.6** **Order follows importance,** because at 900 px the columns stack
  in document order. A side column that must be read first is written first.
- **W5.7** **Nothing floats over the page** except the skip link while it has
  focus and the two sticky things in W5.9. There is no fixed header, no
  floating action button and no overlay that follows the scroll.
- **W5.8** **A page scrolls; a region does not,** apart from a table's
  horizontal scroll (W9.2), a preview pane and a `pre` with its own cap. Two
  nested scrollbars on one axis are a defect.
- **W5.9** **Sticky layers have one order:** a section strip at the top of a
  page sits above a table's sticky header, and a table header inside a
  sticky strip is not sticky at all. knowledgebase has `th` at `z-index: 1` and the type
  editor's section links at `z-index: 5`, both at `top: 0`, so a long table
  slides under the strip; a sticky element declares its offset from the one
  above it. (Review W15.)
- **W5.10** **Hash targets land below whatever is sticky** above them
  (`[id] { scroll-margin-top: … }`).

## 6. Navigation and page structure

- **W6.1** **One header bar, one row of tabs.** The header holds the tool's
  name, the main navigation, a search field where the view has search, the
  live state, the theme toggle, who is signed in and how to sign out. The
  same bar is on every page, and the main navigation is a `nav` with an
  `aria-label`.
- **W6.2** **Navigation never hides an item.** With more tabs than fit, the
  tools wrap to their own row, the labels shorten, or the overflow goes into a
  menu that says how many are in it — but no tab is cut off with no
  affordance. knowledgebase clips the last tab between 1341 px and about 1.5 k px,
  where the wider window is the worse one. (Review W1; visible in
  `web/dashboard-dark-1440.png`, where "Settings" shows as a bare "S".)
- **W6.3** **One `h1` per page, in one place: the page's own title.** A list
  page's title may be the first widget's title, but then that widget carries
  the `h1` on every list page; a detail or editor page uses the page head.
  Widget titles are `h2`. A heading inside a card is a real `h3`; the small
  uppercase label that is not a heading gets a class of its own, not a
  heading element. (Review W4, A8.)
- **W6.4** **An object page says what it is above its title:** an eyebrow
  with the kind and a link back to the list, the title, then the object's
  identity and state in a meta line. A visually hidden `h1` is allowed only
  where the page is a dashboard of widgets with no natural title.
- **W6.5** **Two tab components, named by their job.** *Page tabs* link to
  other pages or to a filtered view of this one and mark the current one.
  *Section links* jump within one long page and mark nothing. A third tab
  look is not added; knowledgebase has three (`.nav-item`, `.widget-tabs`, `.tabs`).
  (Review W2.)
- **W6.6** **`aria-current="page"` is the only value used** for "this is
  where you are", because every current marker in these views is a link to a
  page or to a query of one. `aria-current="true"` is for a current item that
  is not a link. (Review W3.)
- **W6.7** **A skip link is the first focusable thing** on the page and
  targets `main#main`, which has `tabindex="-1"` so focus lands in it.
- **W6.8** **A count in the navigation is a chip on the tab,** and it is left
  out when it is zero rather than shown as `0`.
- **W6.9** **Every page has the header's theme toggle and the footer,** signed
  in or not, including the sign-in page and error pages — that is the first
  page a reader sees, and the footer is where the tool's version and the
  server's name are. (Review W18.)

## 7. Components

Each component has one definition, one markup shape and the states listed
with it. A new component is added here before it is used twice.

### 7.1 Widget

- **W7.1** **The widget is the only card.** A `section.widget` with an
  optional `.widget-header` — an uppercase title, then a count (W7.2), then
  at most one of a link, page tabs or a small button — and a
  `.widget-content` box. Every page is widgets in one of the three grids;
  there is no second card style. `aria-labelledby` ties the section to its
  title.
- **W7.2** **The header's second slot is a count,** reading `N nouns`
  (`7 matching entries`). A sentence about the widget is a subtitle under the
  title, not the count slot. (Review W7.)
- **W7.3** **A widget's summary and its list come from one source.** A
  "last backup" line above a table of backups is computed from that same
  table, so a page cannot say "none yet" above two successes. (Review W9.)
- **W7.4** **`.widget-content.flush` removes the padding** when the content
  provides its own: a table, a toolbar, an empty state. Sections inside a card
  are separated by one `--color-separator` rule, never by a nested card.

```html
<section class="widget" aria-labelledby="w-changes">
  <div class="widget-header">
    <h2 id="w-changes">Changes</h2>
    <span class="count">4 open changes</span>
    <span class="spacer"></span>
    <a class="widget-link" href="/admin/review">All changes →</a>
  </div>
  <div class="widget-content">…</div>
</section>
```

### 7.2 Status and severity

- **W7.5** **One partial draws a state** (W3.7) and one draws a severity
  (W3.2). Both are inline spans that sit in a heading, a cell, a meta line or
  a key-value row without changing the line's height.

### 7.3 Alert

- **W7.6** **An alert has four levels** — `ok`, `info`, `warning`, `error` —
  a 3 px left border in the level's colour, a tint of it as the fill, and an
  optional `strong` lead-in in that colour. Alerts about the page live in one
  `.page-alerts` block at the top of `main`; an alert about one widget lives
  inside that widget.
- **W7.7** **An alert's role matches its job:** `role="status"` for the
  result of something the reader just did, `role="alert"` for an error that
  needs reading now. A notice that is neither is a plain paragraph.

```html
<p class="alert alert-ok" role="status">Change 7f3c approved and applied.</p>
<div class="alert alert-warning"><strong>Known problems</strong>
  <ul class="problems">…</ul>
</div>
```

### 7.4 Lists

- **W7.8** **An item list is a title and a dot-separated meta line**
  (`.item-list > li > .item-title + .meta`), used wherever records are listed
  without a table. Meta items are separated by a generated `·`, which is the
  same rhythm as the terminal's facts line (T6.2).
- **W7.9** **A stat list is a name on the left and a value on the right,**
  one per row, with an optional second line under the name. A value may take
  `positive`, `negative`, `warning` or `zero`; `zero` is still readable text
  (W2.8), because a zero is a real answer.
- **W7.10** **A key-value grid is a `dl`** with `dt` in `--color-text-base`
  and `dd` in `--color-text-highlight`, two columns above 640 px and stacked
  below.

```html
<ul class="item-list">
  <li>
    <a class="item-title" href="/admin/changes/7f3c">Add TLS downgrade entry</a>
    <div class="meta"><span><span class="status status-ready">ready</span></span>
      <span>report-finding</span><span>analyst</span><span>6h</span></div>
  </li>
</ul>

<ul class="stat-list">
  <li><span class="stat-name">Blocked<small>policy failures</small></span>
      <span class="stat-value warning">2</span></li>
  <li><span class="stat-name">Failed<small>check infrastructure</small></span>
      <span class="stat-value zero">0</span></li>
</ul>
```

### 7.5 Buttons and links

- **W7.11** **Four button looks, by role:** `primary` (one per view, the
  action the page is for), default, `ghost` (a cancel or a reset), `danger`
  (outlined in the negative colour, never filled). `small` is the size inside
  a widget header or a pagination row. A link that reads as a button is an
  `a.button`; a button that reads as a link is a `.text-button`.
- **W7.12** **Disable a control, do not fake one.** A control that cannot be
  used is a real `button[disabled]` with the reason in text beside it. A link
  that leads nowhere is left out of the markup, not rendered as a dead span
  styled as a button: a span is not focusable and is not announced. (Review
  W5.)
- **W7.13** **A destructive action is separated from the rest:** a danger
  widget at the end of the page, a `danger` button, and a confirmation step
  that names the object and says what will happen and what will not. The
  confirmation is its own page where it must work without JavaScript.
- **W7.14** **A button has five states and no more:** resting, hover (a
  brighter border and the highlight fill), focus (W2.9), disabled (dimmed,
  not clickable, with the reason beside it) and, for a form's primary action
  while it is in flight, a request indicator. There is no active-state
  animation and no spinner that replaces the label.

```html
<div class="actions">
  <button class="primary" type="submit">Approve and apply</button>
  <a class="button ghost" href="/admin/review">Cancel</a>
  <button class="danger" type="submit">Reject</button>
  <button type="submit" disabled>Recheck</button>
  <span class="help">Rechecking needs a ready change.</span>
</div>
```

### 7.6 Disclosure

- **W7.15** **A disclosure is `details` with a widget's look.** It is not a
  modal: there is no focus trap and no Escape, because it must work without
  JavaScript; Enter on the summary opens it. Something that must have the
  reader's full attention is a page of its own (W7.13), not a disclosure
  dressed as a dialog.
- **W7.16** **A disclosure that carries a risk is tinted negative,** states
  the risk in a paragraph before the form, and asks for a reason and an
  acknowledgement.

```html
<details class="disclosure force-dialog">
  <summary>Force this change…</summary>
  <form method="post" action="…/force" class="stack">
    <input type="hidden" name="_csrf" value="…">
    <div class="field required">
      <label for="force-reason">Reason</label>
      <textarea id="force-reason" name="reason" rows="3" required></textarea>
    </div>
    <div class="checkline">
      <input id="force-ack" type="checkbox" name="ack" value="1" required>
      <label for="force-ack">I understand the risk…</label>
    </div>
    <button class="danger" type="submit">Force apply</button>
  </form>
</details>
```

### 7.7 Empty state

- **W7.17** **An empty state explains and offers the next step:** an `h3`
  saying what is not there, one sentence of why or what to try, and usually
  one primary button. An empty table is never an empty box, and an empty
  state is not an error.

```html
<div class="empty">
  <h3>No entries match</h3>
  <p>Try a different search, type or tag.</p>
  <a class="button primary" href="/admin/entries/new">New entry</a>
</div>
```

### 7.8 Chips

- **W7.18** **One chip, with named variants.** A chip is a small rounded
  label: `tag` for a value, `tag op` for an operation, `rule` for a rule name
  (W10.2), `count` for a number on a tab. They share the radius, the height
  and the type size, and the variant says what the chip means. knowledgebase has four
  near-identical chip classes with different meanings today. (Review W16.)

```html
<span class="tag-row"><span class="tag">web</span><span class="tag">tls</span></span>
<span class="tag op">update</span>
<span class="rule">secrets/github-pat</span>
```

### 7.9 Diff

- **W7.19** **A diff keeps its markers** (T6.5): `+` and `-` stay in the
  text, with a tinted background in the positive or negative colour, so the
  diff reads with no colour at all. A value that changed is shown as the
  before and the after, each marked, not as two colours alone.

```html
<pre class="diff"><span class="line meta">@@ summary @@</span>
<span class="line del"><span class="marker">-</span>TLS 1.0 accepted</span>
<span class="line add"><span class="marker">+</span>TLS 1.0 and 1.1 accepted</span></pre>
```

### 7.10 Prose

- **W7.20** **Rendered Markdown lives in `.prose`,** capped at 82ch, with
  headings, lists, quotes, tables and code styled there and nowhere else. Raw
  HTML in the source is not rendered, and link and image destinations are
  filtered to relative links and known schemes (§13).

### 7.11 Copy surface

- **W7.21** **A copy surface is a read-only form control with a copy
  button,** and the reason is written down rather than copied blindly: over
  plain HTTP there is no asynchronous clipboard, so the fallback is
  `select()` plus `execCommand`, which needs a form control to select. The
  control is labelled, so it is announced as a read-only field and not as an
  editable one, and the button is rendered hidden and revealed by script
  (W1.4). (Review W17.)

### 7.12 Run of checks

- **W7.22** **A run is a name, a state word, a faint meta line, and its
  problems under it** (T6.6): exit code and duration in the meta line, each
  problem as a problem line (W10.1), and long output in a `details` with a
  capped `pre`.

![a change page in the dark theme: evidence in the main column, the decision beside it](web/change-dark-1440.png)

## 8. Forms and errors

- **W8.1** **One field shape:** `.field` with the label above the control,
  help text under it, and the field's error under that. Required fields are
  marked with a star in the accent colour and `required` on the control.
- **W8.2** **Every control has a real `label`** with `for`, or an
  `aria-label` where the layout has no room for a visible one (a filter in a
  table header, a checkbox in a grid of them). Help text is tied with
  `aria-describedby`.

```html
<div class="field required">
  <label for="title">Title</label>
  <input id="title" name="title" type="text" value="TLS downgrade accepted"
         aria-describedby="title-help title-err" aria-invalid="true" required>
  <span id="title-help" class="help">Shown in the report's finding table.</span>
  <span id="title-err" class="err">Give the finding a title.</span>
</div>
```

- **W8.3** **A field has six states:** resting, hover, focus (W2.9), in error
  (`aria-invalid="true"` plus the message), read-only (W8.11) and disabled
  with the reason beside it. A field is never styled as in error before it
  has been submitted.
- **W8.4** **Fields are grouped in a `form-grid`** of one, two, three or six
  columns, which collapses at 900 px. A group of fields that belongs to one
  idea is a `fieldset` with an uppercase `legend`.
- **W8.5** **The server validates and the server reports.** Browser
  validation is a convenience; the handler checks everything again and
  re-renders the form with the values the reader typed, each error under its
  field, and a summary alert at the top when more than one field failed.
- **W8.6** **A field in error carries `aria-invalid="true"`** and its message
  is tied to it with `aria-describedby`. The message says what to do, not
  that something is invalid.
- **W8.7** **An error never loses the reader's work.** Values, including the
  ones that failed, come back in the form; a long body is never cleared.
- **W8.8** **One primary action per form,** named for what it does
  ("Submit for review", "Approve and apply", "Save type"). A form whose
  button changes meaning with a checkbox says so in the button's text.
- **W8.9** **A long form keeps its save row at the end,** in a `.form-foot`
  after the widgets, with the primary button first and a cancel link beside
  it. A form that is edited is marked so that leaving the page warns.
- **W8.10** **A form has a measure.** Text inputs and textareas are capped
  near the prose measure (82ch) rather than filling a 1000 px column, where a
  line of monospace runs to about 120 characters. Short values (a port, a
  count, a slug) get a short field; the field's width is a hint about the
  value. (Review W12.)
- **W8.11** **A value that cannot be edited is not an input.** An immutable
  identifier is text, or a copy surface (W7.21), and if a read-only control
  is unavoidable it is visibly not editable — no field fill, no field border —
  as well as `readonly`. (Review W14.)
- **W8.12** **A destructive form asks for words, not just a click:** a reason
  where the record keeps one, and an acknowledgement checkbox where the action
  cannot be undone.
- **W8.13** **A file upload says what it accepts** and what will happen,
  offers a dry run where the import is staged, and shows the result as
  problems (W10.1) before anything is written.
- **W8.14** **A setting says where its value came from.** A chip beside the
  label names the source — a file, the built-in default, the database — and
  where a stored value overrides one of the others, the field offers to reset
  it back. This is the clearest pattern in knowledgebase's settings page, and it belongs
  anywhere a tool's state can come from more than one place (style.md §7,
  protocol.md §6).

![the entry editor in the dark theme: a split layout with the preview beside the form](web/entry-editor-dark-1440.png)

## 9. Tables

- **W9.1** **A table is for a kind of record,** with the kind's fixed columns
  in a fixed order (T5.3), the rows in the stream's order, and uppercase
  `th`s one word long where one word will do (T5.2).
- **W9.2** **A table scrolls sideways inside its card** (`.table-wrap`), and
  the sticky header keeps the column names while the body scrolls. Columns
  are not dropped or reflowed on a narrow screen, because a cut column is
  worse than a scroll that can be seen.
- **W9.3** **The first column carries the identity and is self-sufficient:**
  the title as a link, a `.sub` line with the slug, the summary or whatever
  tells two rows apart. That is what makes W9.2 safe on a phone, where the
  later columns are off-screen. (Review W19.)
- **W9.4** **A cell is one line of meaning.** Times are `nowrap`, counts are
  right-aligned (T5.7), a list of values is chips, a missing value is a
  readable `—` (W2.8), and an empty column stays, because a gap is
  information (T5.8).
- **W9.5** **A row is not a control.** Hovering tints the row, but the link
  is the title: there is no whole-row click target, no row that only works
  with JavaScript and no hidden action that appears on hover.
- **W9.6** **A table of records with a severity gets a totals line under it,**
  in the same words and order as the terminal (T3.5, T3.6):
  `4 findings · critical 1 · high 1 · medium 1 · info 1`, each level in its
  colour, the counts and separators in `--color-text-base`. Any other table
  of more than one row gets its count with the kind's noun (T3.7).
- **W9.7** **Paging is under the body,** with the page number and the total
  between the two buttons, and an absent page is an absent button (W7.12).
- **W9.8** **Long values break at their separators.** A path, a URL or a
  dotted key gets a break opportunity at `/`, `.` or `-` rather than
  `overflow-wrap: anywhere`, which splits a word mid-syllable; an opaque
  string (a hash, a token preview) may break anywhere. (Review W11.)
```html
<div class="table-wrap"><table>
  <thead><tr><th>Entry</th><th>Type</th><th>Severity</th><th>Updated</th></tr></thead>
  <tbody><tr>
    <td class="title"><a href="/admin/entries/tls-downgrade">TLS downgrade accepted</a>
      <span class="status status-pending">pending</span>
      <span class="sub">tls-downgrade · a server that still offers TLS 1.0</span></td>
    <td class="nowrap">report-finding</td>
    <td><span class="sev sev-high">high</span></td>
    <td class="nowrap muted small">2026-12-08 09:14</td>
  </tr></tbody>
</table></div>
<p class="meta"><span>4 findings</span><span class="sev sev-critical">critical 1</span>
  <span class="sev sev-high">high 1</span><span class="sev sev-medium">medium 1</span>
  <span class="sev sev-info">info 1</span></p>
```

- **W9.9** **A filter above a table is a toolbar:** labelled fields in one
  row, a submit button that works without JavaScript, and a reset link. With
  JavaScript it may update the table in place, but the same request must work
  as a plain GET, and the URL must carry the filter so a filtered view can be
  linked.

![the entries table in the light theme at 1440 px](web/entries-light-1440.png)
![the same table at 390 px, scrolling inside its card](web/entries-light-390.png)

## 10. Problems

A problem is the same thing as on a terminal (S5.1, T8.1): one wording, two
renderings. The web has no source line to point at, so it shows the rule, the
message and the field.

- **W10.1** **A problem list is a `ul.problems`,** one problem per item: the
  rule as a chip, the message, then the field or path in brackets. The same
  partial serves structural validation, checks, imports, previews and saves.

```html
<ul class="problems">
  <li><span class="rule">input</span> line is not a JSON object
      <span class="muted small">(body)</span></li>
</ul>
```

- **W10.2** **The rule chip holds the rule name as the record holds it**
  (S5.3), including its prefix, so it can be looked up.
- **W10.3** **Problems are grouped by what produced them,** under the check,
  the file or the field that reported them, and never merged into one list
  that loses that.
- **W10.4** **An error that stops the page is an alert with `role="alert"`;**
  problems that describe the data are a list, not an alert. A page with
  warnings still renders.
- **W10.5** **Nothing from data is trusted markup.** A message, a file name,
  a scanner's text or a backend's quote is escaped by the template, and a
  secret is never shown (S4.14, T9.6): a preview or a hash instead.

## 11. Live updates

knowledgebase's model (ADR 0015) is the one to copy: the server says a view may have
changed, the client reads it again with an ordinary GET, and the page works
without any of it.

- **W11.1** **An invalidation carries no data.** The server names what
  changed (`sync`, `change`, `backup`); the client re-reads the view and the
  server's own checks, such as an edit's base revision, stay decisive.
- **W11.2** **A live view is an element with an id and the invalidations it
  shows,** declared in a data attribute, with an optional fragment URL so
  only that part is fetched.
- **W11.3** **A view is swapped in only when nobody is using it:** no focus
  or selection inside it, no edited field, no open disclosure. Otherwise the
  view offers a Refresh notice and leaves the page alone.
- **W11.4** **The stream's state is shown as a state word** in the header,
  using the state component (W3.7): `connecting`, `live`, `offline`,
  `signed out`, each with a title saying what it means for the page.
- **W11.5** **Polling is the fallback, not the default.** A view that polls
  stands down while the stream is open and resumes when it closes. A poll has
  an interval of seconds, not milliseconds, and only on a page that is
  waiting for something (a check run, a backup).
- **W11.6** **A change the reader did not make is announced politely** in a
  live region (`aria-live="polite"`), once, in a sentence.
- **W11.7** **Without JavaScript there are no live updates,** and the page
  says how to see the current state: a Refresh link or the fact that it
  reloads on its own. Nothing is hidden that only live updates would reveal.
- **W11.8** **A stream is per session and closes with it.** When the session
  ends, the state says so and the page asks the reader to reload and sign in
  again, rather than retrying for ever.

## 12. Accessibility

- **W12.1** **Landmarks on every page:** `header`, `nav[aria-label]`,
  `main#main`, `footer`, `role="search"` on the search form, and
  `aria-labelledby` on every widget section.
- **W12.2** **Keyboard order is document order,** and every action is
  reachable without a pointer. No positive `tabindex`, no element made
  focusable that is not a control, and no keyboard trap.
- **W12.3** **The focus indicator is the one in W2.9,** visible on every
  control in both themes and never removed.
- **W12.4** **A long header costs every page its first tab stops,** so the
  skip link (W6.7) is mandatory, and a navigation of more than about ten
  items is a reason to group them (W6.2). knowledgebase's header is thirteen stops
  before any content. (Review A4.)
- **W12.5** **Touch targets are at least 44 px under `pointer: coarse`,**
  including the small uppercase links — a widget's "ALL CHANGES →",
  "SHOW MORE" and "+ Add another field", which are 11 px text today. (Review
  A9.)
- **W12.6** **Headings describe the structure** (W6.3): one `h1`, no level
  skipped, and no heading used for its size.
- **W12.7** **Decorative SVG is `aria-hidden="true"` and
  `focusable="false"`;** an icon that is the only content of a control gets
  the control an `aria-label`.
- **W12.8** **`prefers-reduced-motion` is respected,** and there is almost
  nothing to respect: no animation, one short opacity transition for a
  request indicator, no auto-scroll and no carousel.
- **W12.9** **A control's state is in the markup, not only in its colour:**
  `aria-current`, `aria-invalid`, `aria-disabled` where a control is kept but
  disabled, `aria-expanded` where a script controls a region.
- **W12.10** **The page works at 200 % zoom and at 320 px of width** without
  losing content: that is what W5.5 and W9.2 are for.
- **W12.11** **Nothing depends on hover.** Hover may tint a row or brighten a
  link; it never reveals an action, a label or a value.
- **W12.12** **The accessible name says what will happen,** not where it goes:
  "Switch to the light theme", "Approve and apply", "Download backup
  2026-12-08". A bare "Click here" or an icon with no name is a defect.

![the focus ring on the entries page after walking the page with Tab](web/focus-ring-entries-1440.png)

## 13. Security

- **W13.1** **A strict Content-Security-Policy, and markup that needs no
  exception:** `default-src 'self'; img-src 'self' data:; style-src 'self';
  script-src 'self'; object-src 'none'; base-uri 'none';
  frame-ancestors 'none'`, with `X-Content-Type-Options: nosniff`,
  `Referrer-Policy: no-referrer` and `X-Frame-Options: DENY`.
- **W13.2** **No inline script, no inline style, no `on*` attribute,
  anywhere.** Not in a template, not in a partial, not in markup a script
  builds. A script sets classes and attributes; the stylesheet holds the
  rules. knowledgebase's 105 measured page loads contain none of the three, and a test
  enforces it (W15.4).
- **W13.3** **No `eval` and no evaluated configuration.** A vendored library
  is configured to evaluate nothing and to run no script tags it receives.
- **W13.4** **Templates escape by default, and nothing bypasses them.** The
  one exception is HTML the server itself produced from Markdown with raw
  HTML disabled and destinations filtered to relative links and known
  schemes. A value from a record, a client, a scanner or a backend is never
  marked safe.
- **W13.5** **Every unsafe request is a POST with a CSRF token** in the form
  and in the header a script sends, and the handler rejects a request without
  it. A form from the UI carries a marker saying so, so the handler can tell
  a browser form from an API call and answer each the way it expects.
- **W13.6** **Session cookies are `HttpOnly`, `SameSite=Lax`, path-scoped,
  and `Secure` wherever the deployment is HTTPS,** which is a setting, not a
  guess.
- **W13.7** **A secret is shown once, or not at all** (S4.14, S10.1): a new
  token on the page that created it, with a copy surface and a warning that
  it will not be shown again; everywhere else a preview or a hash.
- **W13.8** **Authorisation is checked in the handler,** and the template only
  decides what to draw. A hidden button is not a permission.
- **W13.9** **An error page says what happened and nothing more:** no stack
  trace, no path, no SQL, no internal host name. The detail goes to the log.

## 14. Wording

- **W14.1** **Sentence case everywhere** except the uppercase label style
  (W4.4). Titles are not capitalised word by word.
- **W14.2** **Say what will happen, in the reader's words:** "Nothing is
  deleted until the change is approved." A label names the thing; a button
  names the act.
- **W14.3** **An action that opens something before doing it ends in "…"** —
  "Remove…", "Revoke…", "Force this change…" — so a destructive word is never
  also the point of no return.
- **W14.4** **Counts are count-aware.** "1 change", "3 changes", "no
  changes"; never "1 change(s)" or "1 op(s)". The singular and the plural are
  written out, as the terminal's totals line does it (T3.5). (Review W10.)
- **W14.5** **The same thing has the same name** on a terminal, in a record
  and on a page. The shared glossary wins (style.md §14; `docs/glossary.md`
  is written in step 3.9 of the rebuild plan).
- **W14.6** **A message about a problem names the rule and the field** and
  says what to do (W10.1). It does not apologise, and it does not say
  "unexpected error" where it knows what happened.
- **W14.7** **Times are shown short and absolute,** with the full value in a
  `title` where the short one is ambiguous; records keep RFC 3339 UTC
  (P1.12).
- **W14.8** **No marketing, no exclamation marks, no emoji** in the
  interface's own text.

## 15. Testing a web view

- **W15.1** **Every page is rendered in a test** from fixtures, in both
  themes, and checked for the structure these rules require: one `h1`, a
  skip link, landmarks, a label for every control, a widget section tied to
  its title.
- **W15.2** **Golden HTML for the partials,** so a change to the widget, the
  status, the problem list or a table shows up as a diff. Goldens are
  fixtures, never real data (S10.2).
- **W15.3** **Contrast is computed in the test, not eyeballed:** every token
  pair this page gives a ratio for has a test that recomputes it, so a palette
  change that breaks AA fails the build.
- **W15.4** **A hygiene test asserts W13.2 over every page:** no inline
  `style` attribute, no `<style>`, no inline `<script>`, no `on*` attribute,
  no `javascript:` URL, and no external asset reference.
- **W15.5** **Pages are also loaded in a headless browser** at a few widths
  in both themes, with the console watched: no CSP violation, no JavaScript
  error, no horizontal overflow of the page itself, and a tab walk that finds
  no backward jump and no invisible stop. Step 2.7's
  `tools/handoff/2.7-cdp.py` does this over the DevTools protocol with the
  standard library only.
- **W15.6** **Every page is tested with JavaScript off,** because W1.4 is the
  rule that is easiest to break by accident: every action reachable, every
  form submitting, nothing shown that cannot be used.

## 16. What is knowledgebase's own

These are knowledgebase's, not shared rules. Another tool's web view copies the shape
where the shape is useful and leaves the vocabulary behind. Each is an
example of a rule above, so the rule is the thing to follow.

- **The review pipeline** — a queue with status tabs, a change page with its
  diff, structure, checks and decision, approve, reject, withdraw and
  recheck, the force disclosure, and the forced badge that follows a change
  into the changelog and the audit log. The shape generalises: an object page
  with the evidence in the main column and the decision beside it (W5.2,
  W7.15, W7.16). The vocabulary does not.
- **Typed entries** — the type editor's basics, fields, keys, relations,
  renderers, emits, checks, preview and YAML, as repeatable rows with section
  links. It is an example of a long configuration form (W6.5, W8.4, W8.9).
- **Emits and records** — copy surfaces for a JSON record and for each
  rendered format, because knowledgebase is a link in a pipeline rather than a
  destination. A web view for a chain tool wants this; a view that only
  administers something does not (W1.3, W7.21).
- **Checks as external processes** — per-run status, exit code, duration,
  stage and stderr, with a poll while a change is checking (W7.22, W10.3,
  W11.5).
- **The key registry and its collisions** — a warning inside the widget that
  holds the data it is about (W7.6).
- **Single-binary operations** — backups with checksums and downloads, export
  and import with a dry run and a staged confirmation, an append-only audit
  log, tokens shown once, account approval (W7.3, W8.13, W13.7).
- **Assisted drafting** — the provider, the model, what will be sent, a
  consent box, a receipt, and a change that can neither be forced nor applied
  automatically. Nothing else in the ecosystem has this yet; as a pattern it
  is a disclosure that must be read before it is used (W1.8, W7.16).
- **The look itself** — the three-column dashboard of titled widgets, the
  sand accent and the monospace face for everything. The widget, status,
  problem, form and table patterns above generalise; this is knowledgebase's taste, and
  it is §17.1.

## 17. Suggested changes, for the user to decide

These are not rules. They are the choices the review left open, for step 12.3
of the rebuild plan. Nothing in this section is implemented, and knowledgebase is not
changed by any of it.

1. **Whether every tool's web view takes knowledgebase's look** — the dashboard of
   titled widgets, the sand accent, and JetBrains Mono for all text (review
   K8, W4.1). It suits knowledgebase, whose content is slugs, keys and records. A tool
   whose web view is mostly prose might want a proportional face for body
   text and the monospace face for data only.
2. **Whether `--color-warning` becomes the severity yellow** (W3.8). Today
   the web's needs-attention amber (hue 25–28) sits between the severity
   orange and the severity yellow, so `high` and `warned` look alike.
   Unifying them — moving `--color-warning` to `hsl(48 80% 58%)` dark and
   `hsl(45 95% 27%)` light — would give the web exactly the terminal's five
   colours with no near-duplicate, at the cost of repainting every existing
   alert, state and stat value in knowledgebase. The alternative is to keep knowledgebase's amber
   and rely on the words, which is what this page does today.
3. **Whether dark stays the default with no automatic theme** (review A11,
   knowledgebase ADR 0013 and 0018). A machine set to light still opens dark, and there
   is no Auto. ADR 0018 proposes Auto/Dark/Light after v1; W2.6 would then
   gain a third state and `prefers-color-scheme` would decide the first paint.
4. **Whether a risky confirmation becomes a real modal** (review A5, W7.15).
   knowledgebase's force step is a `details` disclosure, which works with no JavaScript
   but has no focus trap and no Escape, while `.design/12-admin-ui.md` calls
   it a dialog. The options are to keep the disclosure and stop calling it a
   dialog, or to move the step to its own page (W7.13), or to add a real
   `dialog` as an enhancement with the disclosure as the fallback.
5. **Whether an editor repeats its primary action at the top** (review W6).
   knowledgebase's edit pages put a submit button in the page head and again at the end
   of the form; on the entry editor the top one always says "Submit for
   review" even when the box below it changes what submitting does. The
   options are one button at the end, or two with the same text, kept in step
   with the form's state.
6. **Whether a side column sticks** (review W13). On a long editor the
   preview and validation widgets scroll out of sight, although watching the
   preview change is the point. A sticky side column would need W5.9's layer
   order and a maximum height.

## Files

| File | What it is |
| --- | --- |
| `web/dashboard-dark-1440.png` | the dashboard, dark, 1440 px: the three-column grid, widgets, header |
| `web/entries-light-1440.png` | the entries table, light, 1440 px: toolbar, table, paging |
| `web/entries-light-390.png` | the same page at 390 px, scrolling inside its card |
| `web/change-dark-1440.png` | an object page: evidence in the main column, the decision beside it |
| `web/entry-editor-dark-1440.png` | the editor: form fields, preview and validation in the side column |
| `web/focus-ring-entries-1440.png` | the focus ring after a tab walk |

The screenshots are from step 2.7's throwaway server, seeded with knowledgebase's own
demo entries and four invented proposals: documentation addresses and
`example.test` names only, no scan, report or client data (S10.2). The other
106 shots, the measurements and the review itself are in `tools/handoff/`,
outside this repository.
