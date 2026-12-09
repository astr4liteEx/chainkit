package tui

import (
	"strings"
	"testing"
)

func listOf(ids ...string) *List {
	items := make([]Item, len(ids))
	for i, id := range ids {
		items[i] = Item{ID: id, Title: "title " + id}
	}
	return NewList(items...)
}

func TestListMovement(t *testing.T) {
	l := listOf("a", "b", "c")
	if _, item, ok := l.Selected(); !ok || item.ID != "a" {
		t.Fatalf("selected = %v", item)
	}
	if !l.Move(1) || l.Cursor() != 1 {
		t.Errorf("down cursor = %d", l.Cursor())
	}
	l.Move(100)
	if l.Cursor() != 2 {
		t.Errorf("bottom cursor = %d", l.Cursor())
	}
	l.Move(-100)
	if l.Cursor() != 0 {
		t.Errorf("top cursor = %d", l.Cursor())
	}
	l.Page(1, 1)
	if l.Cursor() != 1 {
		t.Errorf("page cursor = %d", l.Cursor())
	}
	if !l.Select(2) || l.Cursor() != 2 {
		t.Errorf("select cursor = %d", l.Cursor())
	}
	if l.Select(9) {
		t.Error("select chose a missing row")
	}
	for _, action := range []Action{ActionDown, ActionUp, ActionTop, ActionBottom} {
		if !l.HandleAction(action) {
			t.Errorf("%s not handled", action)
		}
	}
	if l.HandleAction(ActionCopy) {
		t.Error("copy handled as navigation")
	}
	empty := NewList()
	if empty.Cursor() != -1 {
		t.Errorf("empty cursor = %d", empty.Cursor())
	}
	empty.Move(1)
	empty.Top()
	empty.Bottom()
}

func TestListSetItemsKeepsSelection(t *testing.T) {
	l := listOf("a", "b", "c")
	l.Select(1)
	l.SetItems([]Item{{ID: "c"}, {ID: "b"}, {ID: "d"}})
	if _, item, _ := l.Selected(); item.ID != "b" {
		t.Errorf("selection = %q", item.ID)
	}
	l.SetItems([]Item{{ID: "x"}})
	if _, item, _ := l.Selected(); item.ID != "x" {
		t.Errorf("clamped selection = %q", item.ID)
	}
}

func TestListRow(t *testing.T) {
	theme, _ := BuiltinTheme("terminal")
	l := NewList(
		Item{ID: "F-003", Title: "Unauthenticated", Severity: "critical", SeverityRank: 0},
		Item{ID: "H-01", Title: "host", State: "ready", Meta: "10.0.0.1"},
	)
	first := strings.TrimRight(stripANSI(l.Row(theme, 0, 40)), " ")
	if first != "critical  F-003  Unauthenticated" {
		t.Errorf("row 0 = %q", first)
	}
	second := stripANSI(l.Row(theme, 1, 40))
	if !strings.Contains(second, "H-01  host  ready  10.0.0.1") {
		t.Errorf("row 1 = %q", second)
	}
	cut := stripANSI(l.Row(theme, 1, 12))
	if cellWidth(cut) > 12 || !strings.Contains(cut, "…") {
		t.Errorf("cut row = %q (%d cells)", cut, cellWidth(cut))
	}
}

func TestListView(t *testing.T) {
	theme, _ := BuiltinTheme("terminal")
	l := listOf("a", "b", "c", "d", "e", "f", "g", "h", "i", "j")
	view := l.View(theme, "Findings", true, 30, 6, "")
	lines := plainLines(view)
	if len(lines) != 6 {
		t.Fatalf("got %d lines:\n%s", len(lines), view)
	}
	for i, line := range lines {
		if cellWidth(line) != 30 {
			t.Errorf("line %d is %d cells: %q", i, cellWidth(line), line)
		}
	}
	if !strings.HasPrefix(lines[0], "╭─ Findings ") {
		t.Errorf("top border = %q", lines[0])
	}
	l.Bottom()
	view = l.View(theme, "Findings", true, 30, 6, "")
	lines = plainLines(view)
	if strings.Contains(view, "title a") || !strings.Contains(view, "title j") || !strings.Contains(lines[len(lines)-2], "title j") {
		t.Errorf("list did not scroll:\n%s", view)
	}
	unknown := l.View(theme, "", false, 0, 0, "")
	if !strings.Contains(unknown, "title j") {
		t.Errorf("unknown width/height dropped rows:\n%s", unknown)
	}
	empty := NewList().View(theme, "Assets", false, 24, 4, "nothing here")
	if !strings.Contains(stripANSI(empty), "nothing here") {
		t.Errorf("empty message missing:\n%s", empty)
	}
}

func TestCountLine(t *testing.T) {
	theme, _ := BuiltinTheme("terminal")
	cases := map[string]string{"asset": "2 assets", "entry": "2 entries", "finding": "1 finding", "category": "2 categories"}
	for noun, want := range cases {
		n := 2
		if strings.HasPrefix(want, "1 ") {
			n = 1
		}
		if got := stripANSI(CountLine(theme, n, noun)); got != want {
			t.Errorf("CountLine(%d, %s) = %q, want %q", n, noun, got, want)
		}
	}
}
