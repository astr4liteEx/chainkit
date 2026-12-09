package term

import (
	"io"
	"strings"
)

// Detail builds a detail view from the parts the design allows: a title, a
// facts line, fields, sections, prose, a document, list items and a diff
// (T6.2). Values from data are cleaned; prose and documents wrap at the
// reading width (T4.1, T6.4).
type Detail struct {
	st Style
	b  strings.Builder
}

// NewDetail starts a detail view drawn with st.
func NewDetail(st Style) *Detail { return &Detail{st: st} }

// Title writes the view's first line in bold.
func (d *Detail) Title(text string) { d.b.WriteString(d.st.Bold(text) + "\n") }

// Facts writes short values joined by a faint wide dot, leaving empty ones
// out (T6.2).
func (d *Detail) Facts(parts ...string) {
	if facts := d.st.Facts(parts...); facts != "" {
		d.b.WriteString(facts + "\n")
	}
}

// Field writes a faint label and its cleaned value. An empty value is left
// out.
func (d *Detail) Field(label, value string) {
	label, value = CleanLine(label), CleanLine(value)
	if value == "" {
		return
	}
	d.b.WriteString(d.st.Faint(label+":") + " " + value + "\n")
}

// Section writes a bold section heading.
func (d *Detail) Section(name string) { d.b.WriteString(d.st.Bold(name) + "\n") }

// Text writes prose, cleaned and wrapped at the reading width.
func (d *Detail) Text(text string) {
	text = strings.TrimRight(CleanBlock(text), "\n")
	if text != "" {
		d.b.WriteString(d.st.Prose(text) + "\n")
	}
}

// Document writes a Markdown document as it is, for reading (T6.4).
func (d *Detail) Document(text string) {
	text = strings.TrimRight(CleanBlock(text), "\n")
	if text != "" {
		d.b.WriteString(d.st.Markdown(text) + "\n")
	}
}

// Items writes a list with "  - " markers and a hanging indent (T6.2).
func (d *Detail) Items(items ...string) {
	for _, item := range items {
		item = CleanLine(item)
		if item == "" {
			continue
		}
		width := d.st.proseWidth()
		lines := []string{item}
		if width > 4 {
			lines = wrapCell(item, width-4)
		}
		for i, line := range lines {
			if i == 0 {
				d.b.WriteString("  - " + line + "\n")
			} else {
				d.b.WriteString("    " + line + "\n")
			}
		}
	}
}

// Diff writes added and removed lines, keeping their markers so the diff
// reads without colour (T6.5).
func (d *Detail) Diff(text string) {
	text = strings.TrimRight(CleanBlock(text), "\n")
	if text != "" {
		d.b.WriteString(d.st.Diff(text) + "\n")
	}
}

// Check writes one check run: a padded name, a state word in its colour and
// a faint note (T6.6).
func (d *Detail) Check(name, state, note string) {
	name = CleanLine(name)
	state = CleanLine(state)
	gap := strings.Repeat(" ", max(9-CellWidth(state), 0))
	line := "  " + pad(name, 12) + " " + d.st.State(state) + gap + " " + d.st.Faint(note)
	d.b.WriteString(strings.TrimRight(line, " ") + "\n")
}

// CheckProblem writes a check's problem message faint and indented under it
// (T6.6).
func (d *Detail) CheckProblem(message string) {
	d.b.WriteString("    " + d.st.Faint(message) + "\n")
}

// Line writes a prepared line unchanged; a caller that adds styled text is
// responsible for cleaning the data in it.
func (d *Detail) Line(text string) { d.b.WriteString(text + "\n") }

// Blank writes an empty line between parts.
func (d *Detail) Blank() { d.b.WriteString("\n") }

// String is the finished view, without a trailing newline.
func (d *Detail) String() string { return strings.TrimRight(d.b.String(), "\n") }

// pad right-pads text to width screen cells.
func pad(text string, width int) string {
	return text + strings.Repeat(" ", max(width-CellWidth(text), 0))
}

// ReadingView draws records for reading, separated by grey rules: one above
// the first, one under each header and one after each body (T6.3).
type ReadingView struct {
	w     io.Writer
	st    Style
	count int
}

// NewReadingView draws reading views on w.
func NewReadingView(w io.Writer, st Style) *ReadingView {
	return &ReadingView{w: w, st: st}
}

// Record writes one record: its ID and title, an optional facts line and an
// optional Markdown body. Facts are drawn as given; clean any data in them
// first.
func (v *ReadingView) Record(id, title, facts, body string) error {
	header := CleanLine(id + "  " + title)
	head := v.st.Bold(header)
	if facts != "" {
		head += "\n" + facts
	}
	width := v.st.proseWidth()
	if w := CellWidth(header); w > width {
		width = w
	}
	rule := v.st.Rule(width)
	var b strings.Builder
	if v.count == 0 {
		b.WriteString(rule + "\n")
	}
	b.WriteString(head + "\n" + rule + "\n")
	if body = strings.TrimSpace(body); body != "" {
		b.WriteString("\n" + v.st.Markdown(body) + "\n\n")
	}
	b.WriteString(rule + "\n")
	v.count++
	_, err := io.WriteString(v.w, b.String())
	return err
}

// Box draws a question in a rounded yellow box, so a confirmation cannot be
// mistaken for output (T6.8). The layout is kept without colour.
func (s Style) Box(text string) string {
	lines := strings.Split(CleanBlock(text), "\n")
	width := 0
	for _, line := range lines {
		width = max(width, CellWidth(line))
	}
	border := paint{color: "3"}
	top := "╭" + strings.Repeat("─", width+2) + "╮"
	bottom := "╰" + strings.Repeat("─", width+2) + "╯"
	var b strings.Builder
	b.WriteString(s.render(border, top) + "\n")
	for _, line := range lines {
		b.WriteString(s.render(border, "│") + " " + pad(line, width) + " " + s.render(border, "│") + "\n")
	}
	b.WriteString(s.render(border, bottom))
	return b.String()
}

// HomePath shows a path under the user's home as ~/… (T6.7). Paths elsewhere
// and an unknown home are returned unchanged.
func HomePath(path, home string) string {
	home = strings.TrimRight(home, "/")
	switch {
	case home == "" || path == "":
		return path
	case path == home:
		return "~"
	case strings.HasPrefix(path, home+"/"):
		return "~" + path[len(home):]
	}
	return path
}
