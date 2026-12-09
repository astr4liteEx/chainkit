package term

import "strings"

const readingWidth = 80

// Markdown shows a cleaned document as written: headings and fences are
// styled, prose wraps at the reading width, and fenced code and indented lines
// remain unwrapped and unindented (T4.1, T6.4). Unknown width does not wrap.
func (s Style) Markdown(text string) string {
	width := s.proseWidth()
	lines := strings.Split(CleanBlock(text), "\n")
	var fenceChar byte
	var fenceLength int
	for i, line := range lines {
		marker, count, rest := fence(line)
		switch {
		case fenceChar == 0 && count >= 3:
			fenceChar, fenceLength = marker, count
			lines[i] = s.render(paintFaint, line)
		case fenceChar != 0 && marker == fenceChar && count >= fenceLength && strings.TrimSpace(rest) == "":
			fenceChar, fenceLength = 0, 0
			lines[i] = s.render(paintFaint, line)
		case fenceChar != 0:
			// Code is left exactly as written after terminal cleaning.
		case heading(line):
			lines[i] = s.render(paintHeading, line)
		case width > 0 && line != "" && line[0] != ' ' && line[0] != '\t':
			lines[i] = wrapLine(line, width)
		}
	}
	return strings.Join(lines, "\n")
}

// Prose cleans and wraps a block at the reading width (T4.1).
func (s Style) Prose(text string) string {
	return Wrap(text, s.proseWidth())
}

func (s Style) proseWidth() int {
	if s.Width > readingWidth {
		return readingWidth
	}
	return s.Width
}

// fence recognizes a Markdown fence after up to three spaces. Its rest is
// checked separately because only a closing fence must have no info string.
func fence(line string) (marker byte, count int, rest string) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || len(trimmed) == 0 || trimmed[0] != '`' && trimmed[0] != '~' {
		return 0, 0, ""
	}
	marker = trimmed[0]
	for count < len(trimmed) && trimmed[count] == marker {
		count++
	}
	return marker, count, trimmed[count:]
}

func heading(line string) bool {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == '#' {
		n++
	}
	return n > 0 && n <= 6 && (n == len(trimmed) || trimmed[n] == ' ' || trimmed[n] == '\t')
}
