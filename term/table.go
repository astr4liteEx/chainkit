package term

import (
	"fmt"
	"strings"
)

// Column describes one table column for a kind. Field names a member; Value,
// when set, computes the cell from plain data instead. Prose columns are
// narrowed first (priority 1 before 2) and wrapped inside their row;
// identifier columns are cut with … (T4.3–T4.4). Right aligns counts (T5.7).
type Column struct {
	Header   string
	Field    string
	Value    func(map[string]any) string
	Severity bool
	State    bool
	Problem  bool
	Prose    int
	Right    bool
}

// KindTable is how one kind of record is drawn. Kinds print in the order
// given to Output (T5.3). Noun names the rows in a count line; it defaults
// to the kind. Detail, when set, draws one record instead of a one-row
// table (T6.1).
type KindTable struct {
	Kind    string
	Noun    string
	Columns []Column
	Detail  func(rec map[string]any, st Style) string
}

// SharedKinds is the table definition for the kinds chainkit owns. Tools
// append their own kinds to it and pass the result to NewOutput.
func SharedKinds() []KindTable {
	return []KindTable{
		{Kind: "command", Noun: "command", Columns: []Column{
			{Header: "NAME", Field: "name"},
			{Header: "SOURCE", Value: commandSource},
			{Header: "SUMMARY", Field: "summary", Prose: 1},
			{Header: "PATH", Field: "path"},
		}},
		{Kind: "version", Noun: "version", Columns: []Column{
			{Header: "VERSION", Field: "version"},
			{Header: "SCHEMA", Field: "schema_version"},
			{Header: "FORMAT", Field: "format"},
		}},
		{Kind: "problem", Noun: "problem", Columns: []Column{
			{Header: "PATH", Field: "path"},
			{Header: "LINE", Field: "line", Right: true},
			{Header: "LEVEL", Field: "level", Problem: true},
			{Header: "RULE", Field: "rule"},
			{Header: "MESSAGE", Field: "message", Prose: 1},
		}},
	}
}

// commandSource is where a command comes from, and whether this tool can run
// it as it asks.
func commandSource(m map[string]any) string {
	source, _ := m["source"].(string)
	if bad, _ := m["incompatible"].(bool); bad {
		source += " (incompatible)"
	}
	return source
}

// drawTable returns one kind's table, without a trailing newline.
func (s Style) drawTable(k KindTable, rows []tableRow) string {
	n := len(k.Columns)
	widths := make([]int, n)
	for i, c := range k.Columns {
		widths[i] = CellWidth(c.Header)
	}
	for _, row := range rows {
		for i, text := range row.cells {
			if w := CellWidth(text); w > widths[i] {
				widths[i] = w
			}
		}
	}
	var cuts []int
	for pass := 1; pass <= 2; pass++ {
		for i, c := range k.Columns {
			if c.Prose == pass {
				cuts = append(cuts, i)
			}
		}
	}
	fitWidths(widths, cuts, s.Width)

	var b strings.Builder
	b.WriteString(s.border(widths, "╭", "┬", "╮"))
	b.WriteString(s.borderBar())
	for i, c := range k.Columns {
		text := Cut(c.Header, widths[i])
		b.WriteString(" " + s.render(paintBold, text) + strings.Repeat(" ", max(widths[i]-CellWidth(text), 0)) + " " + s.borderBar())
	}
	b.WriteString("\n" + s.border(widths, "├", "┼", "┤"))
	for _, row := range rows {
		lines := make([][]string, n)
		height := 1
		for i, text := range row.cells {
			if k.Columns[i].Prose > 0 {
				lines[i] = wrapCell(text, widths[i])
			} else {
				lines[i] = []string{Cut(text, widths[i])}
			}
			height = max(height, len(lines[i]))
		}
		for line := 0; line < height; line++ {
			b.WriteString(s.borderBar())
			for i, c := range k.Columns {
				text := ""
				if line < len(lines[i]) {
					text = lines[i][line]
				}
				painted := s.paintCell(c, text, row.cells[i])
				gap := strings.Repeat(" ", max(widths[i]-CellWidth(text), 0))
				if c.Right {
					b.WriteString(" " + gap + painted + " " + s.borderBar())
				} else {
					b.WriteString(" " + painted + gap + " " + s.borderBar())
				}
			}
			b.WriteString("\n")
		}
	}
	b.WriteString(s.border(widths, "╰", "┴", "╯"))
	return b.String()
}

// paintCell applies a column's semantic style to already-aligned text. The
// original cell value chooses the style, so a cut severity or state word
// keeps its colour even though the visible text no longer matches (T3.1,
// T4.5).
func (s Style) paintCell(c Column, text, original string) string {
	if text == "" {
		return ""
	}
	switch {
	case c.Severity:
		if paint, ok := severityPaints[original]; ok {
			return s.render(paint, text)
		}
	case c.State:
		if paint, ok := statePaints[original]; ok {
			return s.render(paint, text)
		}
	case c.Problem:
		if paint, ok := problemPaints[original]; ok {
			return s.render(paint, text)
		}
	}
	return text
}

// border draws one horizontal table rule.
func (s Style) border(widths []int, left, middle, right string) string {
	segs := make([]string, len(widths))
	for i, w := range widths {
		segs[i] = strings.Repeat("─", w+2)
	}
	return s.render(paintGrey, left+strings.Join(segs, middle)+right) + "\n"
}

// borderBar is the table's vertical rule.
func (s Style) borderBar() string { return s.render(paintGrey, "│") }

// minCut is the narrowest a prose column is taken to in its first pass;
// minCell is the narrowest any column gets (T4.3).
const (
	minCut  = 12
	minCell = 4
)

// fitWidths narrows columns until the table fits limit cells: the prose
// columns in their marked order, each down to minCut, then the widest
// remaining column one cell at a time down to minCell. A limit of 0 means
// unknown width, so nothing is narrowed (T4.2–T4.3).
func fitWidths(widths []int, cuts []int, limit int) {
	total := 1
	for _, w := range widths {
		total += w + 3
	}
	over := total - limit
	if limit <= 0 || over <= 0 {
		return
	}
	prose := map[int]bool{}
	for _, i := range cuts {
		prose[i] = true
		take := min(widths[i]-min(minCut, widths[i]), over)
		widths[i] -= take
		if over -= take; over == 0 {
			return
		}
	}
	// The second pass narrows the columns that are not prose first: an
	// identifier gives way only after the prose is at its narrowest.
	for ; over > 0; over-- {
		widest := -1
		for i, w := range widths {
			if prose[i] || w <= minCell {
				continue
			}
			if widest < 0 || w > widths[widest] {
				widest = i
			}
		}
		if widest < 0 {
			return
		}
		widths[widest]--
	}
}

// wrapCell wraps one already-cleaned prose cell at spaces. A word wider than
// the column is cut with … rather than broken (T4.4–T4.5).
func wrapCell(text string, width int) []string {
	if width <= 0 || text == "" {
		return []string{text}
	}
	var lines []string
	var line string
	for _, word := range strings.Split(text, " ") {
		if word == "" {
			continue
		}
		switch {
		case line == "" && CellWidth(word) <= width:
			line = word
		case line != "" && CellWidth(line)+1+CellWidth(word) <= width:
			line += " " + word
		case line != "":
			lines = append(lines, line)
			line = ""
			if CellWidth(word) <= width {
				line = word
			} else {
				lines = append(lines, Cut(word, width))
			}
		default:
			lines = append(lines, Cut(word, width))
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = []string{""}
	}
	return lines
}

// standardSeverities is the totals order when there is no report (T3.6).
var standardSeverities = []string{"critical", "high", "medium", "low", "info"}

// severityTotals is the faint count plus each level present, in the report's
// order and then the order seen (T3.5–T3.6).
func (s Style) severityTotals(table KindTable, rows []tableRow, order []string) string {
	if order == nil {
		order = standardSeverities
	}
	counts := map[string]int{}
	var extra []string
	seen := map[string]bool{}
	for _, row := range rows {
		level := row.severity
		if level == "" {
			continue
		}
		if counts[level] == 0 && !contains(order, level) && !seen[level] {
			seen[level] = true
			extra = append(extra, level)
		}
		counts[level]++
	}
	noun := table.Noun
	if noun == "" {
		noun = table.Kind
	}
	parts := []string{s.Faint(fmt.Sprintf("%d %s", len(rows), plural(noun, len(rows))))}
	for _, level := range append(append([]string(nil), order...), extra...) {
		if counts[level] > 0 {
			parts = append(parts, s.Severity(level)+s.Faint(" "+fmt.Sprint(counts[level])))
		}
	}
	return strings.Join(parts, s.Faint(" · "))
}

// countLine is a table's faint row count (T3.7).
func (s Style) countLine(table KindTable, n int) string {
	noun := table.Noun
	if noun == "" {
		noun = table.Kind
	}
	return s.Faint(fmt.Sprintf("%d %s", n, plural(noun, n)))
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

// plural adds an English plural to a kind's noun.
func plural(noun string, n int) string {
	if n == 1 {
		return noun
	}
	switch {
	case strings.HasSuffix(noun, "y") && !strings.HasSuffix(noun, "ey"):
		return noun[:len(noun)-1] + "ies"
	case strings.HasSuffix(noun, "s"):
		return noun + "es"
	}
	return noun + "s"
}
