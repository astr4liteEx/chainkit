package term

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/astr4liteEx/chainkit/record"
)

// Diagnostics prints problems compiler-style on a terminal, and one line
// each off one (T8.1–T8.6). Source, when set, replaces reading the line from
// Root; either way a missing source leaves the source block out.
type Diagnostics struct {
	w        io.Writer
	st       Style
	Tool     string
	Terminal bool
	Root     string
	Source   func(path string, line int) (string, bool)
	errors   int
	warnings int
}

// NewDiagnostics prints problems on w. Root is the folder problem paths are
// relative to, for the source-line block (T8.4).
func NewDiagnostics(w io.Writer, st Style, root string) *Diagnostics {
	return &Diagnostics{w: w, st: st, Root: root}
}

// Print prints one problem and counts it for Totals.
func (d *Diagnostics) Print(p record.Problem) error {
	if d.w == nil {
		return nil
	}
	if !d.Terminal {
		_, err := io.WriteString(d.w, PlainProblem(d.Tool, p))
		return err
	}
	switch p.Level {
	case record.Error:
		d.errors++
	case record.Warning:
		d.warnings++
	}
	level := CleanLine(string(p.Level))
	if p.Rule != "" {
		level += "[" + CleanLine(p.Rule) + "]"
	}
	var b strings.Builder
	if paint, ok := problemPaints[string(p.Level)]; ok {
		b.WriteString(d.st.render(paint, level))
	} else {
		b.WriteString(level)
	}
	b.WriteString(" " + d.st.Bold(p.Message) + "\n")
	location := location(p)
	if location != "" {
		b.WriteString("  " + d.gutter("-->") + " " + location + "\n")
	}
	if src, ok := d.sourceLine(p.Path, p.Line); ok {
		b.WriteString(d.sourceBlock(p, src))
	}
	b.WriteString("\n")
	_, err := io.WriteString(d.w, b.String())
	return err
}

// Totals prints "N errors, M warnings" once, when something was printed
// (T8.5). Off a terminal there is no totals line (T8.6).
func (d *Diagnostics) Totals() error {
	if d.w == nil || !d.Terminal || d.errors+d.warnings == 0 {
		return nil
	}
	var parts []string
	if d.errors > 0 {
		parts = append(parts, d.st.ProblemLevel(fmt.Sprintf("%d %s", d.errors, plural("error", d.errors))))
	}
	if d.warnings > 0 {
		parts = append(parts, d.st.ProblemLevel(fmt.Sprintf("%d %s", d.warnings, plural("warning", d.warnings))))
	}
	_, err := io.WriteString(d.w, strings.Join(parts, ", ")+"\n")
	return err
}

// Reset forgets the counts, so a streaming command's next batch has its own
// totals.
func (d *Diagnostics) Reset() { d.errors, d.warnings = 0, 0 }

// Counts is the number of errors and warnings printed since the last Reset.
func (d *Diagnostics) Counts() (errors, warnings int) { return d.errors, d.warnings }

// PlainProblem is the single stderr line for a problem off a terminal
// (T8.6): tool: path:line:column: [warning: ]message, leaving out what is
// not known.
func PlainProblem(tool string, p record.Problem) string {
	if tool == "" {
		tool = p.Command
	}
	if tool == "" {
		tool = "tool"
	}
	var b strings.Builder
	b.WriteString(CleanLine(tool) + ": ")
	if p.Path != "" {
		b.WriteString(CleanLine(p.Path))
		if p.Line > 0 {
			fmt.Fprintf(&b, ":%d", p.Line)
			if p.Column > 0 {
				fmt.Fprintf(&b, ":%d", p.Column)
			}
		}
		b.WriteString(": ")
	}
	if p.Level == record.Warning {
		b.WriteString("warning: ")
	}
	b.WriteString(CleanLine(p.Message) + "\n")
	return b.String()
}

// sourceBlock draws the gutter, the source line and its carets (T8.4).
func (d *Diagnostics) sourceBlock(p record.Problem, src string) string {
	num := strconv.Itoa(p.Line)
	gutter := d.gutter("|")
	pad := strings.Repeat(" ", len(num))
	var b strings.Builder
	b.WriteString(pad + "  " + gutter + "\n")
	b.WriteString(" " + d.gutter(num) + " " + gutter + " " + CleanLine(src) + "\n")
	if start, width, ok := caretSpan(src, p.Column, p.EndColumn); ok {
		b.WriteString(pad + "  " + gutter + " " + strings.Repeat(" ", start) + d.caret(p.Level, strings.Repeat("^", width)) + "\n")
	}
	return b.String()
}

// location is the path:line:column part of the second line, leaving out what
// is not known (T8.3).
func location(p record.Problem) string {
	if p.Path == "" {
		return ""
	}
	loc := CleanLine(p.Path)
	if p.Line > 0 {
		loc += fmt.Sprintf(":%d", p.Line)
		if p.Column > 0 {
			loc += fmt.Sprintf(":%d", p.Column)
		}
	}
	return loc
}

// sourceLine reads the line to show. There is no source for stdin, an
// absolute path, an empty root or a line the file does not have.
func (d *Diagnostics) sourceLine(path string, line int) (string, bool) {
	if d.Source != nil {
		return d.Source(path, line)
	}
	if d.Root == "" || path == "" || path == "-" || line < 1 || filepath.IsAbs(path) {
		return "", false
	}
	rel := filepath.Clean(filepath.FromSlash(path))
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(d.Root, rel))
	if err != nil {
		return "", false
	}
	lines := strings.Split(string(data), "\n")
	if line > len(lines) {
		return "", false
	}
	return strings.TrimSuffix(lines[line-1], "\r"), true
}

// caretSpan works out the caret start in screen cells and its width. Plugin
// columns are byte offsets; a column in the middle of a rune moves to its
// start. The source is shown cleaned, so the width is of the cleaned text
// (T4.6, T8.4).
func caretSpan(line string, column, end int) (int, int, bool) {
	if column < 1 || column > len(line)+1 {
		return 0, 0, false
	}
	start := column - 1
	for start > 0 && start < len(line) && !utf8.RuneStart(line[start]) {
		start--
	}
	endByte := end
	if endByte < column {
		endByte = column
	}
	if endByte > len(line) {
		endByte = len(line)
	}
	for endByte < len(line) && !utf8.RuneStart(line[endByte]) {
		endByte++
	}
	if start >= len(line) {
		return CellWidth(CleanLine(line)), 1, true
	}
	span := line[start:endByte]
	if span == "" {
		span = line[start : start+1]
	}
	width := CellWidth(CleanLine(span))
	if width < 1 {
		width = 1
	}
	return CellWidth(CleanLine(line[:start])), width, true
}

// gutter draws a blue gutter mark.
func (d *Diagnostics) gutter(text string) string {
	return d.st.render(paint{color: "4"}, text)
}

// caret draws carets in the problem level's colour (T8.4).
func (d *Diagnostics) caret(level record.Level, carets string) string {
	if level == record.Error {
		return d.st.render(problemPaints["error"], carets)
	}
	return d.st.render(problemPaints["warning"], carets)
}
