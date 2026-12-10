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
