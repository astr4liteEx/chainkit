# chainkit/tui

The parts two Bubble Tea interfaces share: themes, key bindings, lists, forms,
the command palette and copying. It is a **separate Go module**
(`github.com/astr4liteEx/chainkit/tui`) so the command-line tools that import
`chainkit` do not depend on Bubble Tea.

It knows nothing about reports or inventories. A view passes in its own data,
and `Item.Data` keeps the caller's record. Terminal text is cleaned and
measured through `chainkit/term`; severities and states use the same words and
colours as the command line (T2.11, T3.1–T3.4).

A consuming module requires both released modules, since `tui` is nested in
`chainkit` and tagged separately (`v0.1.0` and `tui/v0.1.0`):

```
go get github.com/astr4liteEx/chainkit@v0.1.0
go get github.com/astr4liteEx/chainkit/tui@v0.1.0
```

To develop against a sibling checkout instead, add local replaces:

```
replace github.com/astr4liteEx/chainkit => ../chainkit
replace github.com/astr4liteEx/chainkit/tui => ../chainkit/tui
```

## Layout

| File | What it provides |
| --- | --- |
| `theme.go` | `Theme`, `Colour`, 11 tokens, `Profile`, built-ins `charm`/`terminal`/`light`, severity names/globs/scale, selected and badge styles |
| `theme_file.go` | `ThemeSpec`, `ParseThemeSpec`, `LoadThemeFile`, `ThemeNames`; a bad part falls back and is reported, never fatal |
| `keys.go` | `Key` notation, `KeyFrom(tea.KeyPressMsg)`, the generic action names, scopes, `CommonCatalog`, `NewBindings` with rebinding and clash resolution |
| `list.go` | `List` cursor, selection that survives `SetItems`, scrolling, `Row`, panel `View`, `CountLine` |
| `table.go` | `Table`/`Column`/`TableRow`: full-width columns, sort marker, grouped and foldable rows, caller-managed tree indentation by `TableRow.Depth`, selection and range APIs, pinned first column, responsive dropping by `Column.Priority`, empty/loading look |
| `inspector.go` | `InspectorPlacementFor`/`InspectorWidth`/`InspectorHeight` and `InspectorFrame`: the on-demand right dock, bottom split or full-screen frame |
| `form.go` | text/file/choice/flag/scope fields, defaults, required fields, paste, `Env`, `Label`, `View` |
| `palette.go` | `Entry`/`Kind` (including a kind that shows the loading row), recents, ranking, folds, `Row`, `ArgLine`, `Palette` state and `View`, `PaletteSpacingRows` |
| `copy.go` | OSC 52, the 1 MiB limit, `CopyTarget` and problem/file/line helpers |
| `styled.go` | ANSI-aware cutting and measuring for already-styled text |

## Using it in a view

```go
theme, problems := tui.ThemeByName(themeName, configDir, tui.ProfileFromEnv(os.Getenv))
bindings := tui.NewBindings(append(tui.CommonCatalog(), myActions...), keySettings, hotkeys)
list := tui.NewList(tui.Item{ID: "A-1", Title: "Gateway"})
form := tui.NewForm([]tui.Field{{Name: "NOTE", Label: "Note", Kind: tui.FieldText, Required: true}})
palette := &tui.Palette{Entries: entries, Kinds: myKinds, Prefix: "assetlist"}
```

Key messages go through `bindings.ActionMsg(msg, panel)`; the shared list
actions can then go to `list.HandleAction(action)`. A form returns
`OutcomeRun`, `OutcomeBack` or `OutcomePick`; its `Env` values are ready for
the command. A palette returns an entry and either runs it at once or an
`ArgLine` to edit. `CopyTo(w, target, reference)` writes the OSC 52 sequence
and returns the toast text.

The palette's `View` keeps one blank row under the query line and one before
every group heading after the first, so a heading never touches the query or
the group above it. Blank rows and headings are drawn rows only: `Move`,
`Selected`, `ToggleFold` and the highlight count entries alone, and a scrolled
window keeps the highlight in view without opening on a blank row. A palette
shorter than `PaletteSpacingRows` (12 rows, the query line included) drops the
blank rows before it gives up a command row; the headings stay. Set
`RecentInGroups` to keep a recent entry in its group as well as under
"recent"; by default it moves out of its group. A caller that maps a mouse row
to an entry must skip the blank rows and headings as `View` draws them; the
shared package does not hit-test the palette.

Panel names are strings, so an application names its own views. The shared
module defines no application's panels, action catalog or palette kinds: a
consumer starts from `CommonCatalog()`, adds its own `Action` values, and
defines its own `Panel` and `Kind` values. `TUIActionKind` is the generic kind
for an application's own actions.

## Testing

```sh
go test ./...
```

The tests are headless. They cover notation round-trips, every default binding,
rebinding and clash cases, theme files and profiles, list scrolling, form
keyboard behaviour, palette ranking and folds, copying, and byte-exact
`testdata/*.golden` layouts. No test needs a terminal or tmux. `go test` from
the parent module does not include this one because it is a separate module;
`scripts/check.sh` runs it explicitly.
