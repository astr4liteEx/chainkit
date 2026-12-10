package tui

import (
	"strings"
	"testing"
)

func testTable() *Table {
	return NewTable([]Column{
		{Title: "COMPONENT", Width: 18, Min: 10, Priority: 0},
		{Title: "TYPE", Width: 8, Min: 4, Priority: 3},
		{Title: "STATUS", Width: 20, Min: 8, Priority: 1},
		{Title: "UPDATED", Width: 10, Min: 6, Priority: 2},
	})
}

func testRows() []TableRow {
	return []TableRow{
		{ID: "C-1", Cells: []string{"C-1", "software", "unverified", "2026-12-01"}, Group: "unverified", Severity: "high", SeverityRank: 1},
		{ID: "C-2", Cells: []string{"C-2", "os", "conflict", "2026-12-02"}, Group: "unverified"},
		{ID: "C-3", Cells: []string{"C-3", "software", "stale", "2026-12-03"}, Group: "stale"},
	}
}

func TestTableCursorSkipsFoldedGroups(t *testing.T) {
	table := testTable()
	table.SetRows(testRows())
	if table.Cursor() != 0 {
		t.Fatalf("cursor = %d", table.Cursor())
	}
	table.Move(1)
	if table.Cursor() != 1 {
		t.Fatalf("cursor = %d", table.Cursor())
	}
	if !table.ToggleFold() {
		t.Fatal("fold did nothing")
	}
	if !table.Folded("unverified") {
		t.Fatal("group is not folded")
	}
	if table.Cursor() != 2 {
		t.Fatalf("after folding the cursor = %d, want the next visible row", table.Cursor())
	}
	table.Top()
	if table.Cursor() != 2 {
		t.Fatalf("top = %d, want the first visible row", table.Cursor())
	}
	if table.ToggleFold() {
		t.Fatal("folding the last visible group was allowed")
	}
	if !table.Unfold("unverified") {
		t.Fatal("unfold did nothing")
	}
	table.Top()
	if table.Cursor() != 0 {
		t.Fatalf("top after unfolding = %d", table.Cursor())
	}
}

func TestTableSelectionRangeAndVisible(t *testing.T) {
	table := testTable()
	table.SetRows(testRows())
	if !table.ToggleSelect() {
		t.Fatal("toggle did not select")
	}
	if !table.IsSelected("C-1") || table.Cursor() != 1 {
		t.Fatalf("selection = %v, cursor = %d", table.SelectedIDs(), table.Cursor())
	}
	if n := table.SelectRange(2); n != 3 {
		t.Fatalf("range selected %d rows", n)
	}
	if got := strings.Join(table.SelectedIDs(), ","); got != "C-1,C-2,C-3" {
		t.Fatalf("selected = %s", got)
	}
	table.SetRows(testRows()[:2])
	if table.SelectionCount() != 3 || table.HiddenSelectionCount() != 1 {
		t.Fatalf("hidden selection = %d/%d", table.SelectionCount(), table.HiddenSelectionCount())
	}
	table.PruneSelection(map[string]bool{"C-1": true, "C-2": true, "C-3": true})
	table.ClearSelection()
	if table.SelectionCount() != 0 {
		t.Fatal("clear left a selection")
	}
	if n := table.SelectVisible(); n != 2 {
		t.Fatalf("select visible = %d", n)
	}
	if table.SelectionCount() != 2 {
		t.Fatal("selecting visible changed the total selection")
	}
}

func TestTableSortAndHitTesting(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	table := testTable()
	table.SetRows(testRows())
	table.SetSort(3, true)
	view := table.View(theme, "Review", true, 60, 10, "nothing")
	if !strings.Contains(stripANSI(view), "UPDATED ▲") {
		t.Fatalf("sort marker is missing:\n%s", stripANSI(view))
	}
	plain := strings.Split(stripANSI(view), "\n")
	// Border, heading, rule, group heading, then the first data row.
	if row, ok := table.HitRow(3); !ok || row != 0 {
		t.Fatalf("hit row 3 = %d, %v", row, ok)
	}
	if _, ok := table.HitRow(2); ok {
		t.Fatal("a group heading was reported as a row")
	}
	if col := table.HitColumn(1); col != 0 {
		t.Fatalf("hit column = %d", col)
	}
	if got := len(plain); got != 10 {
		t.Fatalf("table drew %d lines, want 10", got)
	}
}

func TestTableDropsColumnsBeforeData(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	table := testTable()
	table.SetRows(testRows())
	wide := stripANSI(table.View(theme, "", false, 90, 10, ""))
	if !strings.Contains(wide, "UPDATED") {
		t.Fatalf("wide table dropped a column:\n%s", wide)
	}
	narrow := stripANSI(table.View(theme, "", false, 30, 10, ""))
	if strings.Contains(narrow, "UPDATED") || strings.Contains(narrow, "TYPE") {
		t.Fatalf("narrow table kept a droppable column:\n%s", narrow)
	}
	if !strings.Contains(narrow, "COMPONENT") {
		t.Fatalf("narrow table dropped the pinned column:\n%s", narrow)
	}
}

func TestTableIndentsTreeRows(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	table := testTable()
	table.SetRows([]TableRow{
		{ID: "A-1", Cells: []string{"A-1", "server", "", ""}},
		{ID: "C-1", Cells: []string{"C-1", "software", "unverified", ""}, Depth: 1},
	})
	view := stripANSI(table.View(theme, "", false, 60, 8, ""))
	var root, child string
	for _, line := range strings.Split(view, "\n") {
		if strings.Contains(line, "A-1") {
			root = line
		}
		if strings.Contains(line, "C-1") {
			child = line
		}
	}
	if root == "" {
		t.Fatalf("tree root is missing:\n%s", view)
	}
	if strings.Index(child, "C-1")-strings.Index(root, "A-1") != 2 {
		t.Fatalf("tree child is not indented once:\n%s", view)
	}
}

func TestTableGolden(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	table := testTable()
	table.SetRows(testRows())
	table.SetSort(0, true)
	table.ToggleSelect()
	golden(t, "table-60.golden", table.View(theme, "Review", true, 60, 11, "nothing"))
}
