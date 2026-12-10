package tui

import (
	"strings"

	"github.com/astr4liteEx/chainkit/term"
)

// Column is one table column. Width is the preferred cell width in terminal
// cells; Min is the smallest width worth drawing. Priority chooses what to
// drop on a narrow terminal: 0 is kept longest, larger numbers go first.
// AlignRight puts the heading and cells at the right.
type Column struct {
	Title      string
	Width      int
	Min        int
	Priority   int
	DropBelow  int
	AlignRight bool
}

// Row is one selectable table row. Group names the row's group; consecutive
// rows with the same non-empty group share one folded group heading. Data is
// the caller's record and is never inspected here.
type TableRow struct {
	ID           string
	Cells        []string
	Group        string
	Depth        int
	Severity     string
	SeverityRank int
	State        string
	Disabled     bool
	Data         any
}

// Table is a full-width table with group headings, a cursor, a selection and
// sort indicators. Sorting and filtering are the caller's job: the table
// shows the rows in the order it is given, and SetSort only records what the
// header should mark.
type Table struct {
	columns []Column
	rows    []TableRow

	cursor  int
	offset  int
	anchor  int
	sel     map[string]bool
	folded  map[string]bool
	sortCol int
	sortAsc bool
	dim     bool

	layout tableLayout
}

// tableLayout records the last drawn geometry for mouse hit testing.
type tableLayout struct {
	rowLine    map[int]int // line offset inside the panel -> row index
	colStart   []int       // first cell offset of each drawn column
	colWidth   []int       // width of each drawn column
	colIndex   []int       // column index for each drawn column
	innerWidth int
}

type columnChoice struct {
	index int
	col   Column
}

// NewTable starts a table with its cursor on the first row.
func NewTable(columns []Column) *Table {
	return &Table{
		columns: append([]Column(nil), columns...),
		sel:     map[string]bool{},
		folded:  map[string]bool{},
		sortCol: -1,
		anchor:  -1,
	}
}

// Columns returns a copy of the column definitions.
func (t *Table) Columns() []Column { return append([]Column(nil), t.columns...) }

// SetColumns replaces the columns, keeping the cursor and selection.
func (t *Table) SetColumns(columns []Column) {
	t.columns = append([]Column(nil), columns...)
	t.ensureVisibleCursor()
}

// Rows returns a copy of the rows.
func (t *Table) Rows() []TableRow { return append([]TableRow(nil), t.rows...) }

// SetRows replaces the rows, keeping the cursor on the same ID when it is
// still present and the selection on the IDs that remain.
func (t *Table) SetRows(rows []TableRow) {
	id := t.currentID()
	t.rows = append([]TableRow(nil), rows...)
	for group := range t.folded {
		found := false
		for _, row := range t.rows {
			if row.Group == group {
				found = true
				break
			}
		}
		if !found {
			delete(t.folded, group)
		}
	}
	t.cursor = 0
	if id != "" {
		for i, row := range t.rows {
			if row.ID == id {
				t.cursor = i
				break
			}
		}
	}
	t.ensureVisibleCursor()
	t.offset = 0
}

// Len is the number of data rows, folded or not.
func (t *Table) Len() int { return len(t.rows) }

// Cursor is the highlighted row, or -1 when empty.
func (t *Table) Cursor() int {
	if len(t.rows) == 0 || t.cursor < 0 || t.cursor >= len(t.rows) {
		return -1
	}
	return t.cursor
}

// Selected returns the highlighted row.
func (t *Table) Selected() (int, TableRow, bool) {
	i := t.Cursor()
	if i < 0 {
		return -1, TableRow{}, false
	}
	return i, t.rows[i], true
}

// Select puts the cursor on row i when it exists and is visible.
func (t *Table) Select(i int) bool {
	if i < 0 || i >= len(t.rows) || !t.visible(i) {
		return false
	}
	changed := i != t.cursor
	t.cursor = i
	return changed
}

// SetAnchor remembers where a range selection starts.
func (t *Table) SetAnchor(i int) {
	if i >= 0 && i < len(t.rows) {
		t.anchor = i
	}
}

// Anchor is the row the last selection started at, or -1.
func (t *Table) Anchor() int { return t.anchor }

// Move moves the cursor by delta over the visible rows and reports whether it
// changed.
func (t *Table) Move(delta int) bool {
	if len(t.rows) == 0 || delta == 0 {
		return false
	}
	before := t.cursor
	step := 1
	if delta < 0 {
		step, delta = -1, -delta
	}
	for range delta {
		t.cursor = t.neighbour(t.cursor, step)
	}
	return t.cursor != before
}

// Top selects the first visible row.
func (t *Table) Top() bool { return t.Move(-len(t.rows)) }

// Bottom selects the last visible row.
func (t *Table) Bottom() bool { return t.Move(len(t.rows)) }

// Page moves a screenful of data rows, using height as the panel height.
func (t *Table) Page(delta, height int) bool {
	n := max(height-3, 1)
	return t.Move(delta * n)
}

// HandleAction applies the shared table navigation actions and reports
// whether the action was one of them.
func (t *Table) HandleAction(a Action) bool {
	switch a {
	case ActionDown:
		t.Move(1)
	case ActionUp:
		t.Move(-1)
	case ActionTop:
		t.Top()
	case ActionBottom:
		t.Bottom()
	default:
		return false
	}
	return true
}

func (t *Table) neighbour(from, delta int) int {
	if delta >= 0 {
		for i := from + 1; i < len(t.rows); i++ {
			if t.visible(i) {
				return i
			}
		}
		if t.visible(from) {
			return from
		}
		for i := len(t.rows) - 1; i >= 0; i-- {
			if t.visible(i) {
				return i
			}
		}
		return from
	}
	for i := from - 1; i >= 0; i-- {
		if t.visible(i) {
			return i
		}
	}
	if t.visible(from) {
		return from
	}
	for i := 0; i < len(t.rows); i++ {
		if t.visible(i) {
			return i
		}
	}
	return from
}

// ToggleSelect selects or deselects the cursor row and moves down one row.
func (t *Table) ToggleSelect() bool {
	i := t.Cursor()
	if i < 0 {
		return false
	}
	id := t.rows[i].ID
	if t.sel[id] {
		delete(t.sel, id)
	} else {
		t.sel[id] = true
	}
	t.anchor = i
	t.Move(1)
	return t.sel[id]
}

// SelectRow selects or deselects row i without moving the cursor.
func (t *Table) SelectRow(i int, on bool) {
	if i < 0 || i >= len(t.rows) {
		return
	}
	if on {
		t.sel[t.rows[i].ID] = true
	} else {
		delete(t.sel, t.rows[i].ID)
	}
}

// SelectRange selects every visible row between the anchor and row i.
func (t *Table) SelectRange(i int) int {
	if i < 0 || i >= len(t.rows) {
		return 0
	}
	from, to := t.anchor, i
	if from < 0 {
		from = t.cursor
	}
	if from > to {
		from, to = to, from
	}
	n := 0
	for j := from; j <= to; j++ {
		if !t.visible(j) {
			continue
		}
		t.sel[t.rows[j].ID] = true
		n++
	}
	t.anchor = i
	t.cursor = i
	return n
}

// SelectVisible selects every visible row and returns how many it selected.
func (t *Table) SelectVisible() int {
	n := 0
	for i := range t.rows {
		if t.visible(i) {
			t.sel[t.rows[i].ID] = true
			n++
		}
	}
	if n > 0 {
		t.anchor = t.Cursor()
	}
	return n
}

// ClearSelection empties the selection and the range anchor.
func (t *Table) ClearSelection() {
	t.sel = map[string]bool{}
	t.anchor = -1
}

// SelectionCount is the number of selected IDs, including ones a filter has
// hidden from the current rows.
func (t *Table) SelectionCount() int { return len(t.sel) }

// HiddenSelectionCount is how many selected IDs are not in the current rows.
func (t *Table) HiddenSelectionCount() int {
	present := map[string]bool{}
	for _, row := range t.rows {
		present[row.ID] = true
	}
	n := 0
	for id := range t.sel {
		if !present[id] {
			n++
		}
	}
	return n
}

// PruneSelection drops selected IDs the caller says no longer exist. A
// filter must not call this: a hidden selection stays until the record is
// really gone or the person clears it.
func (t *Table) PruneSelection(valid map[string]bool) {
	for id := range t.sel {
		if !valid[id] {
			delete(t.sel, id)
		}
	}
}

// IsSelected reports whether a row is selected.
func (t *Table) IsSelected(id string) bool { return t.sel[id] }

// SelectedIDs returns the selected row IDs in table order.
func (t *Table) SelectedIDs() []string {
	var out []string
	for _, row := range t.rows {
		if t.sel[row.ID] {
			out = append(out, row.ID)
		}
	}
	return out
}

// SetSort records which column the header marks and its direction. A negative
// column clears the marker.
func (t *Table) SetSort(column int, ascending bool) {
	t.sortCol, t.sortAsc = column, ascending
}

// SortColumn and SortAscending report the header marker.
func (t *Table) SortColumn() int     { return t.sortCol }
func (t *Table) SortAscending() bool { return t.sortAsc }

// SetDim draws the table faint, for a refresh that keeps the old rows.
func (t *Table) SetDim(dim bool) { t.dim = dim }

// ToggleFold folds or unfolds the group containing the cursor row. Folding
// the last visible group is refused so the table always has a cursor. It
// reports whether a group changed.
func (t *Table) ToggleFold() bool {
	i := t.Cursor()
	if i < 0 || t.rows[i].Group == "" {
		return false
	}
	group := t.rows[i].Group
	if !t.folded[group] && !t.anyVisibleOutside(group) {
		return false
	}
	t.folded[group] = !t.folded[group]
	if t.folded[group] {
		t.cursor = t.neighbour(i, 1)
	}
	t.ensureVisibleCursor()
	return true
}

// Unfold expands a group by name.
func (t *Table) Unfold(group string) bool {
	if !t.folded[group] {
		return false
	}
	delete(t.folded, group)
	return true
}

func (t *Table) anyVisibleOutside(group string) bool {
	for i, row := range t.rows {
		if row.Group != group && t.visible(i) {
			return true
		}
	}
	return false
}

// Folded reports whether a group is folded.
func (t *Table) Folded(group string) bool { return t.folded[group] }

func (t *Table) currentID() string {
	if i := t.Cursor(); i >= 0 {
		return t.rows[i].ID
	}
	return ""
}

func (t *Table) visible(i int) bool {
	if i < 0 || i >= len(t.rows) {
		return false
	}
	group := t.rows[i].Group
	return group == "" || !t.folded[group]
}

func (t *Table) ensureVisibleCursor() {
	if len(t.rows) == 0 {
		t.cursor = 0
		return
	}
	if t.cursor >= len(t.rows) {
		t.cursor = len(t.rows) - 1
	}
	if t.cursor < 0 {
		t.cursor = 0
	}
	if !t.visible(t.cursor) {
		t.cursor = t.neighbour(t.cursor, 1)
	}
}

// tableLine is one drawn body line: a group heading or a data row.
type tableLine struct {
	group string
	count int
	row   int
}

func (t *Table) displayLines() []tableLine {
	var out []tableLine
	last := ""
	for i, row := range t.rows {
		if row.Group != "" && row.Group != last {
			n := 1
			for j := i + 1; j < len(t.rows) && t.rows[j].Group == row.Group; j++ {
				n++
			}
			out = append(out, tableLine{group: row.Group, count: n, row: -1})
			last = row.Group
		}
		if row.Group != "" && t.folded[row.Group] {
			continue
		}
		out = append(out, tableLine{row: i})
	}
	return out
}

// View draws the table in a rounded panel. Width and height include the
// border. The empty message is shown in the middle when there are no rows.
func (t *Table) View(theme Theme, title string, focused bool, width, height int, empty string) string {
	inner := max(width-2, 0)
	t.layout = tableLayout{rowLine: map[int]int{}, innerWidth: inner}
	widths, shown := t.columnLayout(inner)
	start := 0
	for k, ci := range shown {
		t.layout.colIndex = append(t.layout.colIndex, ci)
		t.layout.colStart = append(t.layout.colStart, start)
		t.layout.colWidth = append(t.layout.colWidth, widths[k])
		start += widths[k] + 2
	}

	lines := make([]string, 0, max(height-2, 0))
	lines = append(lines, t.headerLine(theme, widths, shown))
	if inner > 0 {
		lines = append(lines, theme.Faint(strings.Repeat("─", inner)))
	}

	display := t.displayLines()
	rows := max(height-4, 0)
	if len(t.rows) == 0 && empty != "" {
		lines = append(lines, theme.Faint(term.Cut(term.CleanLine(empty), inner)))
	} else {
		t.scrollToCursor(display, rows)
		for i := t.offset; i < len(display) && len(lines) < max(height-2, 0); i++ {
			line := display[i]
			t.layout.rowLine[len(lines)] = line.row
			if line.row < 0 {
				lines = append(lines, t.groupLine(theme, line.group, line.count))
				continue
			}
			lines = append(lines, t.rowLine(theme, line.row, widths, shown, inner))
		}
	}
	if height > 0 {
		for len(lines) < height-2 {
			lines = append(lines, "")
		}
	}
	return t.frame(theme, title, focused, inner, lines)
}

func (t *Table) scrollToCursor(display []tableLine, rows int) {
	if rows <= 0 || t.Cursor() < 0 {
		return
	}
	at := 0
	for i, line := range display {
		if line.row == t.cursor {
			at = i
			break
		}
	}
	if at < t.offset {
		t.offset = at
	}
	if at >= t.offset+rows {
		t.offset = at - rows + 1
	}
	if t.offset > max(len(display)-rows, 0) {
		t.offset = max(len(display)-rows, 0)
	}
	if t.offset < 0 {
		t.offset = 0
	}
}

func (t *Table) headerLine(theme Theme, widths, shown []int) string {
	cells := make([]string, len(shown))
	for k, ci := range shown {
		title := term.CleanLine(t.columns[ci].Title)
		if ci == t.sortCol {
			if t.sortAsc {
				title += " ▲"
			} else {
				title += " ▼"
			}
		}
		cells[k] = align(title, widths[k], t.columns[ci].AlignRight)
	}
	return theme.Bold(strings.Join(cells, "  "))
}

func (t *Table) groupLine(theme Theme, group string, count int) string {
	marker := "▾"
	if t.folded[group] {
		marker = "▸"
	}
	label := marker + " " + term.CleanLine(group)
	if count > 0 {
		label += " (" + itoa(count) + ")"
	}
	return theme.Accent(theme.Bold(label))
}

func (t *Table) rowLine(theme Theme, i int, widths, shown []int, inner int) string {
	row := t.rows[i]
	cells := make([]string, len(shown))
	for k, ci := range shown {
		cell := ""
		if ci < len(row.Cells) {
			cell = term.CleanLine(row.Cells[ci])
		}
		if ci == 0 {
			mark := "    "
			if t.sel[row.ID] {
				mark = "[x] "
			}
			cell = mark + strings.Repeat("  ", max(row.Depth, 0)) + cell
		}
		if k == 0 && row.Severity != "" {
			cell = theme.SeverityStyle(row.Severity, row.SeverityRank).Render(cell)
		}
		cells[k] = align(cell, widths[k], t.columns[ci].AlignRight)
	}
	line := cutStyled(strings.Join(cells, "  "), max(inner, 0))
	if t.dim || row.Disabled {
		line = theme.Faint(line)
	}
	if i == t.cursor {
		return theme.Selected().Width(max(inner, 0)).Render(cutStyled(line, max(inner, 0)))
	}
	return line
}

func align(text string, width int, right bool) string {
	text = cutStyled(text, width)
	gap := max(width-widthStyled(text), 0)
	if right {
		return strings.Repeat(" ", gap) + text
	}
	return text + strings.Repeat(" ", gap)
}

func (t *Table) columnLayout(inner int) ([]int, []int) {
	var keep []columnChoice
	for i, col := range t.columns {
		if col.DropBelow > 0 && inner < col.DropBelow {
			continue
		}
		keep = append(keep, columnChoice{i, col})
	}
	if len(keep) == 0 {
		return []int{inner}, []int{0}
	}
	for {
		widths, total := minimumWidths(keep)
		if total <= inner || !droppable(keep) {
			return expandWidths(keep, widths, inner)
		}
		drop := 0
		for i := 1; i < len(keep); i++ {
			if keep[i].col.Priority > keep[drop].col.Priority {
				drop = i
			}
		}
		keep = append(keep[:drop], keep[drop+1:]...)
	}
}

func minimumWidths(cols []columnChoice) ([]int, int) {
	widths := make([]int, len(cols))
	total := 0
	for i, c := range cols {
		w := c.col.Min
		if w <= 0 {
			w = max(min(c.col.Width, 8), 3)
		}
		widths[i] = w
		total += w
	}
	if len(cols) > 1 {
		total += 2 * (len(cols) - 1)
	}
	return widths, total
}

func droppable(cols []columnChoice) bool {
	for _, c := range cols {
		if c.col.Priority > 0 {
			return true
		}
	}
	return false
}

func expandWidths(cols []columnChoice, widths []int, inner int) ([]int, []int) {
	shown := make([]int, len(cols))
	for i, c := range cols {
		shown[i] = c.index
	}
	used := 2 * max(len(widths)-1, 0)
	for _, w := range widths {
		used += w
	}
	extra := inner - used
	weight := 0
	for i, c := range cols {
		weight += max(c.col.Width-widths[i], 0)
	}
	if extra > 0 && weight > 0 {
		total := extra
		added := 0
		for i, c := range cols {
			share := total * max(c.col.Width-widths[i], 0) / weight
			widths[i] += share
			added += share
		}
		for left := extra - added; left > 0; {
			grew := false
			for i, c := range cols {
				if widths[i] < c.col.Width {
					widths[i]++
					left--
					grew = true
					if left == 0 {
						break
					}
				}
			}
			if !grew {
				break
			}
		}
		extra = 0
	}
	if extra > 0 && len(widths) > 0 {
		widths[0] += extra
	}
	return widths, shown
}

func (t *Table) frame(theme Theme, title string, focused bool, inner int, lines []string) string {
	return InspectorFrame(theme, title, focused, inner+2, len(lines)+2, lines)
}

// HitRow maps a y offset inside the table's inner area (0 is the column
// heading, 1 is its rule) to a data row. It reports false on a group heading
// or a blank line.
func (t *Table) HitRow(y int) (int, bool) {
	i, ok := t.layout.rowLine[y]
	if !ok || i < 0 {
		return 0, false
	}
	return i, true
}

// HitColumn maps an x offset inside the table's inner area to a column
// definition index, or -1 when it is between cells.
func (t *Table) HitColumn(x int) int {
	for i, start := range t.layout.colStart {
		if x >= start && x < start+t.layout.colWidth[i] {
			return t.layout.colIndex[i]
		}
	}
	return -1
}

// VisibleRows is the number of data rows not hidden by a folded group.
func (t *Table) VisibleRows() int {
	n := 0
	for i := range t.rows {
		if t.visible(i) {
			n++
		}
	}
	return n
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
