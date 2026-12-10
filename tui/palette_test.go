package tui

import (
	"strings"
	"testing"
)

func paletteEntries() []Entry {
	return []Entry{
		{Kind: ChainKind, Name: "validate", Summary: "Check the report", Key: "v"},
		{Kind: RptKind, Name: "finding set", Summary: "Set a finding", Fold: "finding", Key: "s"},
		{Kind: RptKind, Name: "finding add", Summary: "Add a finding", Fold: "finding", Args: "report finding add <file>"},
		{Kind: RptKind, Name: "scope match", Summary: "Match scope"},
		{Kind: TUIActionKind, Name: "theme", Summary: "Switch the theme", Builtin: true},
	}
}

func headers(rows []Row) []string {
	var out []string
	for _, row := range rows {
		if row.Kind == RowHeader {
			out = append(out, row.Header)
		}
	}
	return out
}

func TestPaletteOrderGrouped(t *testing.T) {
	rows := Order(paletteEntries(), "", []string{"chain validate"}, false, nil, DefaultKinds())
	got := headers(rows)
	want := []string{"recent", "report", "TUI actions"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("headers = %v", got)
	}
	if rows[1].Kind != RowEntry || rows[1].Entry != 0 {
		t.Errorf("recent row = %+v", rows[1])
	}
	// Recent entries are not repeated in their group, except folded commands.
	var folds int
	for _, row := range rows {
		if row.Kind == RowFold {
			folds++
		}
		if row.Kind == RowEntry && row.Entry == 0 && row != rows[1] {
			t.Errorf("recent chain repeated: %+v", row)
		}
	}
	if folds != 1 {
		t.Errorf("folds = %d", folds)
	}
}

func TestPaletteOrderRanking(t *testing.T) {
	entries := []Entry{
		{Kind: ChainKind, Name: "asset list", Summary: "List assets"},
		{Kind: RptKind, Name: "asset show", Summary: "Show an asset"},
		{Kind: TUIActionKind, Name: "other", Summary: "contains asset in summary"},
		{Kind: PluginKind, Name: "x", Summary: "x"},
	}
	recent := []string{"report asset show", "chain asset list"}
	rows := Order(entries, "asset", recent, false, nil, nil)
	if len(rows) != 3 {
		t.Fatalf("got %d rows: %+v", len(rows), rows)
	}
	if rows[0].Entry != 1 || rows[1].Entry != 0 || rows[2].Entry != 2 {
		t.Errorf("ranking = %+v", rows)
	}
	// Letters in order match, but a substring match ranks higher.
	rows = Order(paletteEntries(), "fset", nil, false, nil, nil)
	if len(rows) != 1 || paletteEntries()[rows[0].Entry].Name != "finding set" {
		t.Errorf("fset = %+v", rows)
	}
	// Typing a kind tag lists that kind.
	rows = Order(entries, "plugin", nil, false, nil, nil)
	if len(rows) != 1 || rows[0].Entry != 3 {
		t.Errorf("kind search = %+v", rows)
	}
}

func TestPaletteOpenFold(t *testing.T) {
	rows := Order(paletteEntries(), "", nil, false, []string{"finding"}, DefaultKinds())
	var kinds []RowKind
	for _, row := range rows {
		if row.Kind == RowFold || row.Kind == RowMember {
			kinds = append(kinds, row.Kind)
		}
	}
	if len(kinds) != 3 || kinds[0] != RowFold || kinds[1] != RowMember || kinds[2] != RowMember {
		t.Errorf("open fold = %+v", rows)
	}
}

func TestPaletteState(t *testing.T) {
	p := &Palette{Entries: paletteEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	p.Move(1)
	e, ok := p.Selected()
	if !ok || e.Name != "finding set" {
		t.Fatalf("selected = %+v", e)
	}
	if !p.ToggleFold() {
		t.Fatal("toggle did not open the fold")
	}
	if len(p.Open) != 1 || p.Open[0] != "finding" {
		t.Errorf("open = %v", p.Open)
	}
	if !p.ToggleFold() || len(p.Open) != 0 {
		t.Errorf("toggle did not close: %v", p.Open)
	}
	p.Type("fset")
	if p.Query != "fset" || p.Sel != 0 {
		t.Errorf("query = %q, sel = %d", p.Query, p.Sel)
	}
	e, ok = p.Selected()
	if !ok || e.Name != "finding set" {
		t.Errorf("filtered = %+v", e)
	}
	p.Backspace()
	if p.Query != "fse" {
		t.Errorf("backspace = %q", p.Query)
	}
}

func TestPaletteChooseArgumentLine(t *testing.T) {
	entries := []Entry{
		{Kind: RptKind, Name: "finding add", Args: "report finding add <file>"},
		{Kind: RptKind, Name: "validate"},
	}
	p := &Palette{Entries: entries, Prefix: "report"}
	e, run := p.Choose()
	if run || p.Args == nil || e.Name != "finding add" {
		t.Fatalf("choose = %+v, %v, %+v", e, run, p.Args)
	}
	if p.Args.Hint != "<file>" {
		t.Errorf("hint = %q", p.Args.Hint)
	}
	p.Args.Text = "scan.jsonl"
	if got := p.Args.Command(); got != "report finding add scan.jsonl" {
		t.Errorf("command = %q", got)
	}
	p.Args = nil
	p.Sel = 1
	if e, run = p.Choose(); !run || e.Name != "validate" {
		t.Errorf("bare choose = %+v, %v", e, run)
	}
	if got := NewArgLine(Entry{Name: "x", Args: "custom <y>"}, "tool").Hint; got != "custom <y>" {
		t.Errorf("foreign usage hint = %q", got)
	}
	if got := NewArgLine(Entry{Name: "x", Args: "tool x"}, "tool").Hint; got != "" {
		t.Errorf("bare usage hint = %q", got)
	}
}

// spacedEntries has three groups, so two headings follow the first.
func spacedEntries() []Entry {
	return []Entry{
		{Kind: ChainKind, Name: "validate", Summary: "Check the report"},
		{Kind: ChainKind, Name: "jump", Summary: "Go somewhere"},
		{Kind: RptKind, Name: "finding set", Summary: "Set a finding", Fold: "finding"},
		{Kind: RptKind, Name: "finding add", Summary: "Add a finding", Fold: "finding"},
		{Kind: RptKind, Name: "version", Summary: "Show the version"},
		{Kind: TUIActionKind, Name: "theme", Summary: "Switch the theme"},
		{Kind: TUIActionKind, Name: "help", Summary: "List the keys"},
	}
}

func noColourTheme(t *testing.T) Theme {
	t.Helper()
	theme, problems := ThemeByName("terminal", "", ProfileNone)
	if len(problems) > 0 {
		t.Fatalf("theme problems: %v", problems)
	}
	return theme
}

// highlighted returns the index of the one reverse-video line, which is how
// the no-colour terminal theme shows the highlight.
func highlighted(t *testing.T, view string) int {
	t.Helper()
	at := -1
	for i, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "\x1b[7m") {
			if at >= 0 {
				t.Fatalf("two highlighted lines, %d and %d:\n%s", at, i, stripANSI(view))
			}
			at = i
		}
	}
	return at
}

// selectedName is the text the highlighted row should show: a fold's noun, an
// open fold's action or an entry's name.
func selectedName(t *testing.T, p *Palette) string {
	t.Helper()
	at := 0
	for _, row := range p.Rows() {
		if !row.Selectable() {
			continue
		}
		if at == p.Sel {
			i, _ := row.Index()
			e := p.Entries[i]
			switch row.Kind {
			case RowFold:
				return e.Fold
			case RowMember:
				return e.Action()
			}
			return e.Name
		}
		at++
	}
	t.Fatalf("no selectable row %d", p.Sel)
	return ""
}

func isHeading(line string) bool {
	switch strings.TrimSpace(line) {
	case "recent", "chains", "plugins", "report", "TUI actions":
		return true
	}
	return false
}

// TestPaletteViewSeparatesHeadings is the regression test for group headings
// that touched the query line and the previous group's last row.
func TestPaletteViewSeparatesHeadings(t *testing.T) {
	p := &Palette{Entries: spacedEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	view := p.View(noColourTheme(t), 50, 20)
	lines := plainLines(view)
	want := []string{
		"type to filter  /",
		"",
		"chains",
		"  validate  Check the report",
		"  jump  Go somewhere",
		"",
		"report",
		"▸ finding  Set a finding",
		"  version  Show the version",
		"",
		"TUI actions",
		"  theme  Switch the theme",
		"  help  List the keys",
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d:\n%s", len(lines), len(want), strings.Join(lines, "\n"))
	}
	for i := range want {
		if strings.TrimRight(lines[i], " ") != want[i] {
			t.Fatalf("line %d = %q, want %q:\n%s", i, lines[i], want[i], strings.Join(lines, "\n"))
		}
	}
	// Every heading has a blank row above it and nothing blank is doubled.
	for i, line := range lines {
		if isHeading(line) && strings.TrimSpace(lines[i-1]) != "" {
			t.Errorf("heading %q touches line %d: %q", line, i-1, lines[i-1])
		}
		if i > 0 && strings.TrimSpace(line) == "" && strings.TrimSpace(lines[i-1]) == "" {
			t.Errorf("two blank rows at %d", i)
		}
	}
	if got := highlighted(t, view); got != 3 {
		t.Errorf("highlight on line %d, want 3 (the first entry)", got)
	}
	// A zero height draws every row with the same spacing.
	if got := plainLines(p.View(noColourTheme(t), 50, 0)); strings.Join(got, "\n") != strings.Join(lines, "\n") {
		t.Errorf("height 0 differs:\n%s", strings.Join(got, "\n"))
	}
}

// TestPaletteCursorSkipsBlankRowsAndHeadings walks the highlight down and up:
// it only ever rests on an entry, and the entry drawn is the one that runs.
func TestPaletteCursorSkipsBlankRowsAndHeadings(t *testing.T) {
	theme := noColourTheme(t)
	p := &Palette{Entries: spacedEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	check := func(step string) {
		t.Helper()
		view := p.View(theme, 50, 0)
		lines := plainLines(view)
		at := highlighted(t, view)
		if at < 0 {
			t.Fatalf("%s: nothing highlighted:\n%s", step, strings.Join(lines, "\n"))
		}
		line := strings.TrimSpace(lines[at])
		if line == "" || isHeading(line) {
			t.Fatalf("%s: highlight on a non-entry row %d %q", step, at, line)
		}
		if _, ok := p.Selected(); !ok {
			t.Fatalf("%s: no selected entry", step)
		}
		if name := selectedName(t, p); !strings.HasPrefix(strings.TrimLeft(line, "▸▾ "), name+" ") {
			t.Fatalf("%s: highlight %q is not the selected entry %q", step, line, name)
		}
	}
	names := []string{"validate", "jump", "finding", "version", "theme", "help"}
	for i := range names {
		check("down " + names[i])
		p.Move(1)
	}
	if p.Sel != len(names)-1 {
		t.Fatalf("Move past the end: sel = %d", p.Sel)
	}
	for range names {
		check("up")
		p.Move(-1)
	}
	if p.Sel != 0 {
		t.Fatalf("Move past the top: sel = %d", p.Sel)
	}
	// Opening the fold adds member rows; they are entries too.
	p.Sel = 2
	if !p.ToggleFold() {
		t.Fatal("the fold did not open")
	}
	for i := 0; i < 4; i++ {
		check("through the open fold")
		p.Move(1)
	}
}

// TestPaletteShortHeightDropsSeparators keeps command rows on a short
// terminal: below PaletteSpacingRows the blank rows go, the headings stay.
func TestPaletteShortHeightDropsSeparators(t *testing.T) {
	theme := noColourTheme(t)
	p := &Palette{Entries: spacedEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	short := plainLines(p.View(theme, 50, PaletteSpacingRows-1))
	// Ten lines: the query and every row of the three groups, which would
	// not fit in eleven with their three blank rows.
	if len(short) != 10 {
		t.Fatalf("short view has %d lines, want 10:\n%s", len(short), strings.Join(short, "\n"))
	}
	for i, line := range short {
		if strings.TrimSpace(line) == "" {
			t.Fatalf("short view has a blank row at %d:\n%s", i, strings.Join(short, "\n"))
		}
	}
	if short[1] != "chains" {
		t.Fatalf("short view's first heading = %q", short[1])
	}
	tall := plainLines(p.View(theme, 50, PaletteSpacingRows))
	if len(tall) != PaletteSpacingRows || tall[1] != "" || tall[2] != "chains" {
		t.Fatalf("view at the threshold is not spaced:\n%s", strings.Join(tall, "\n"))
	}
}

// TestPaletteScrollKeepsTheHighlightInView scrolls a long list in a short
// window: the highlight stays visible, and the window never opens on a blank
// row under the query's own blank row.
func TestPaletteScrollKeepsTheHighlightInView(t *testing.T) {
	theme := noColourTheme(t)
	var entries []Entry
	for i := 0; i < 12; i++ {
		entries = append(entries, Entry{Kind: ChainKind, Name: "chain-" + string(rune('a'+i))})
	}
	for i := 0; i < 12; i++ {
		entries = append(entries, Entry{Kind: TUIActionKind, Name: "action-" + string(rune('a'+i))})
	}
	p := &Palette{Entries: entries, Kinds: DefaultKinds(), Prefix: "report"}
	height := PaletteSpacingRows
	for sel := 0; sel < len(entries); sel++ {
		p.Sel = sel
		view := p.View(theme, 40, height)
		lines := plainLines(view)
		if len(lines) > height {
			t.Fatalf("sel %d: %d lines in a %d-row view", sel, len(lines), height)
		}
		at := highlighted(t, view)
		if at < 0 || !strings.Contains(lines[at], entries[sel].Name) {
			t.Fatalf("sel %d: highlight %d is not %q:\n%s", sel, at, entries[sel].Name, strings.Join(lines, "\n"))
		}
		if lines[1] != "" || strings.TrimSpace(lines[2]) == "" {
			t.Fatalf("sel %d: the list does not start one blank row under the query:\n%s", sel, strings.Join(lines, "\n"))
		}
	}
	// The first action's window shows its heading above it.
	p.Sel = 12
	lines := plainLines(p.View(theme, 40, height))
	at := highlighted(t, p.View(theme, 40, height))
	if lines[at-1] != "TUI actions" {
		t.Fatalf("heading is not above the group's first entry:\n%s", strings.Join(lines, "\n"))
	}
}

// TestPaletteFilteredViewKeepsTheQueryGap: a typed query lists flat matches,
// still one blank row under the query, with nothing to separate after it.
func TestPaletteFilteredViewKeepsTheQueryGap(t *testing.T) {
	theme := noColourTheme(t)
	p := &Palette{Entries: spacedEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	p.Type("e")
	lines := plainLines(p.View(theme, 50, 20))
	if lines[0] != "> e" || lines[1] != "" || strings.TrimSpace(lines[2]) == "" {
		t.Fatalf("filtered view:\n%s", strings.Join(lines, "\n"))
	}
	for i, line := range lines[2:] {
		if strings.TrimSpace(line) == "" || isHeading(line) {
			t.Fatalf("filtered row %d is %q:\n%s", i+2, line, strings.Join(lines, "\n"))
		}
	}
	p.Type("zzz")
	lines = plainLines(p.View(theme, 50, 20))
	if len(lines) != 3 || lines[2] != "no matching commands" {
		t.Fatalf("no-match view:\n%s", strings.Join(lines, "\n"))
	}
}

// TestPaletteRecentInGroups keeps a used entry in its group too; the view,
// Selected and Move agree on every row.
func TestPaletteRecentInGroups(t *testing.T) {
	theme := noColourTheme(t)
	p := &Palette{Entries: spacedEntries(), Kinds: DefaultKinds(), Prefix: "report",
		Recent: []string{"tui help"}, RecentInGroups: true}
	rows := p.Rows()
	count := 0
	for _, row := range rows {
		if i, ok := row.Index(); ok && p.Entries[i].Name == "help" {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("help is listed %d times, want under recent and in its group: %+v", count, rows)
	}
	lines := plainLines(p.View(theme, 50, 0))
	if lines[2] != "recent" || !strings.Contains(lines[3], "help") || lines[4] != "" || lines[5] != "chains" {
		t.Fatalf("recent group:\n%s", strings.Join(lines, "\n"))
	}
	for i := 0; i < 8; i++ {
		view := p.View(theme, 50, 0)
		at := highlighted(t, view)
		line := strings.TrimLeft(plainLines(view)[at], "▸▾ ")
		if name := selectedName(t, p); !strings.HasPrefix(line, name+" ") {
			t.Fatalf("step %d: highlight %q, selected %q", i, line, name)
		}
		p.Move(1)
	}
	if p.Sel != 6 {
		t.Fatalf("Move stopped at %d, want the last of seven entries", p.Sel)
	}
	// Without the option chainkit's own order moves it out of its group.
	p.RecentInGroups = false
	count = 0
	for _, row := range p.Rows() {
		if i, ok := row.Index(); ok && p.Entries[i].Name == "help" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("default order lists help %d times", count)
	}
}

func TestPaletteView(t *testing.T) {
	theme, _ := BuiltinTheme("terminal")
	p := &Palette{Entries: paletteEntries(), Kinds: DefaultKinds(), Prefix: "report"}
	view := p.View(theme, 60, 20)
	for _, want := range []string{"type to filter", "chains", "report", "validate", "finding"} {
		if !strings.Contains(stripANSI(view), want) {
			t.Errorf("view does not contain %q:\n%s", want, view)
		}
	}
	p.Type("zzz")
	if !strings.Contains(stripANSI(p.View(theme, 60, 20)), "no matching commands") {
		t.Error("empty result message missing")
	}
	p.Query = ""
	p.Selected()
	p.Choose()
	if p.Args == nil {
		// The first selected row is the chain, which has no argument line.
		p.Sel = 1
		p.Choose()
	}
	if p.Args != nil && !strings.Contains(stripANSI(p.View(theme, 30, 0)), "<file>") {
		t.Error("argument hint missing from view")
	}
}
