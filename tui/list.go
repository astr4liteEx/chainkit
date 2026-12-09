package tui

import (
	"fmt"
	"strings"

	"github.com/astr4liteEx/chainkit/term"
)

// Item is one row a list can draw. Data is the caller's own value; the list
// never inspects it. SeverityRank is the level's place in the report's own
// severity order, for a severity the theme does not name.
type Item struct {
	ID           string
	Title        string
	Meta         string
	Severity     string
	SeverityRank int
	State        string
	Disabled     bool
	Data         any
}

// List is the cursor, selection and scrolling every view shares. Drawing is
// separate from the caller's data, so a view can keep its own records.
type List struct {
	items  []Item
	cursor int
	offset int
}

// NewList starts a list with its cursor on the first item.
func NewList(items ...Item) *List { return &List{items: append([]Item(nil), items...)} }

// Items returns a copy of the rows.
func (l *List) Items() []Item { return append([]Item(nil), l.items...) }

// Len is the number of rows.
func (l *List) Len() int { return len(l.items) }

// SetItems replaces the rows, keeping the selected item when its ID is still
// present. An empty list has no selection.
func (l *List) SetItems(items []Item) {
	id := ""
	if _, item, ok := l.Selected(); ok {
		id = item.ID
	}
	l.items = append([]Item(nil), items...)
	if id != "" {
		for i, item := range l.items {
			if item.ID == id {
				l.cursor = i
				l.clamp()
				return
			}
		}
	}
	l.clamp()
}

// Cursor is the highlighted row, or -1 when empty.
func (l *List) Cursor() int {
	if len(l.items) == 0 {
		return -1
	}
	return l.cursor
}

// Selected returns the highlighted row.
func (l *List) Selected() (int, Item, bool) {
	if len(l.items) == 0 {
		return -1, Item{}, false
	}
	return l.cursor, l.items[l.cursor], true
}

// Move moves the cursor by delta and stops at the ends. It reports whether
// the selection changed.
func (l *List) Move(delta int) bool {
	if len(l.items) == 0 || delta == 0 {
		return false
	}
	before := l.cursor
	l.cursor += delta
	l.clamp()
	return l.cursor != before
}

// Top selects the first row.
func (l *List) Top() bool { return l.Move(-len(l.items)) }

// Bottom selects the last row.
func (l *List) Bottom() bool { return l.Move(len(l.items)) }

// Page moves a screenful, using height as the number of visible rows. A
// nonpositive height moves one row.
func (l *List) Page(delta, height int) bool {
	n := max(height, 1)
	return l.Move(delta * n)
}

// Select puts the cursor on row i when it exists.
func (l *List) Select(i int) bool {
	if i < 0 || i >= len(l.items) || i == l.cursor {
		return false
	}
	l.cursor = i
	l.clamp()
	return true
}

// HandleAction applies the shared list navigation actions and reports whether
// the action was one of them.
func (l *List) HandleAction(a Action) bool {
	switch a {
	case ActionDown:
		l.Move(1)
	case ActionUp:
		l.Move(-1)
	case ActionTop:
		l.Top()
	case ActionBottom:
		l.Bottom()
	default:
		return false
	}
	return true
}

func (l *List) clamp() {
	if len(l.items) == 0 {
		l.cursor, l.offset = 0, 0
		return
	}
	l.cursor = min(max(l.cursor, 0), len(l.items)-1)
	l.offset = min(max(l.offset, 0), l.cursor)
}

// Row draws one item at width cells, without a newline. Severity and state
// words keep their meaning without colour (T2.11); data is cleaned first.
func (l *List) Row(t Theme, i, width int) string {
	if i < 0 || i >= len(l.items) {
		return ""
	}
	item := l.items[i]
	var b strings.Builder
	if item.Severity != "" {
		b.WriteString(t.SeverityWord(item.Severity, item.SeverityRank))
		b.WriteString("  ")
	}
	id := term.CleanLine(item.ID)
	title := term.CleanLine(item.Title)
	switch {
	case id != "" && title != "":
		b.WriteString(id + "  " + title)
	case title != "":
		b.WriteString(title)
	default:
		b.WriteString(id)
	}
	if item.State != "" {
		b.WriteString("  " + t.StateWord(item.State))
	}
	if item.Meta != "" {
		b.WriteString("  " + term.CleanLine(item.Meta))
	}
	line := b.String()
	line = cutStyled(line, max(width, 0))
	if item.Disabled {
		line = t.Faint(line)
	}
	if i == l.cursor {
		return t.Selected().Width(max(width, 0)).Render(line)
	}
	return line
}

// View draws the list in a rounded panel. Width and height include the
// border; a zero height draws every row, and a zero width is unknown. The
// empty message is shown in the middle when there are no rows.
func (l *List) View(t Theme, title string, focused bool, width, height int, empty string) string {
	inner := max(width-2, 0)
	if n := l.visible(height); height > 2 && n > 0 {
		if l.cursor < l.offset {
			l.offset = l.cursor
		}
		if l.cursor >= l.offset+n {
			l.offset = l.cursor - n + 1
		}
	}
	rows := l.visible(height)
	lines := make([]string, 0, rows)
	for i := 0; i < rows; i++ {
		at := l.offset + i
		if at >= len(l.items) {
			lines = append(lines, "")
			continue
		}
		lines = append(lines, l.Row(t, at, inner))
	}
	if len(l.items) == 0 && empty != "" {
		lines = nil
		lines = append(lines, t.Faint(term.Cut(term.CleanLine(empty), inner)))
	}
	if height > 0 {
		for len(lines) < height-2 {
			lines = append(lines, "")
		}
	}
	return l.frame(t, title, focused, inner, lines)
}

func (l *List) visible(height int) int {
	if height <= 0 {
		l.offset = 0
		return len(l.items)
	}
	if height <= 2 {
		return 0
	}
	return height - 2
}

// frame draws the border and pads each row to the panel's inner width.
func (l *List) frame(t Theme, title string, focused bool, inner int, lines []string) string {
	border := t.Style(TokenBorder)
	if focused {
		border = t.Style(TokenBorderFocus)
	}
	bar := border.Render("│")
	title = term.CleanLine(title)
	if inner > 0 {
		title = term.Cut(title, max(inner-3, 0))
	}
	top := "╭"
	if title != "" {
		top += "─ " + title + " "
		if inner > 0 {
			top += strings.Repeat("─", max(inner-term.CellWidth(title)-3, 0))
		}
	} else if inner > 0 {
		top += strings.Repeat("─", inner)
	}
	top += "╮"
	bottom := "╰" + strings.Repeat("─", max(inner, 0)) + "╯"
	var b strings.Builder
	b.WriteString(border.Render(top) + "\n")
	for _, line := range lines {
		line = padCells(line, inner)
		b.WriteString(bar + line + bar + "\n")
	}
	b.WriteString(border.Render(bottom))
	return b.String()
}

// padCells right-pads a line to width screen cells, counting escapes the way
// the terminal does.
func padCells(line string, width int) string {
	if width <= 0 {
		return line
	}
	w := widthStyled(line)
	if w >= width {
		return cutStyled(line, width)
	}
	return line + strings.Repeat(" ", width-w)
}

// CountLine is the faint "N noun" line under a table or list (T3.7). The
// noun is singular for one row.
func CountLine(t Theme, n int, noun string) string {
	if n == 1 {
		return t.Faint(fmt.Sprintf("1 %s", noun))
	}
	return t.Faint(fmt.Sprintf("%d %s", n, plural(noun)))
}

func plural(noun string) string {
	switch {
	case strings.HasSuffix(noun, "y"):
		return noun[:len(noun)-1] + "ies"
	case strings.HasSuffix(noun, "s"), strings.HasSuffix(noun, "x"), strings.HasSuffix(noun, "z"),
		strings.HasSuffix(noun, "ch"), strings.HasSuffix(noun, "sh"):
		return noun + "es"
	default:
		return noun + "s"
	}
}
