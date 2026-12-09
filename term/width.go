package term

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// CellWidth counts the screen cells occupied by one cleaned line (T4.6).
// Input is cleaned first, so terminal escapes from data cannot hide a width.
func CellWidth(text string) int {
	return ansi.StringWidth(CleanLine(text))
}

// Cut cleans and shortens a line to width cells, marking any cut with ….
// A nonpositive width is unknown, so nothing is cut (T4.2, T4.5).
func Cut(text string, width int) string {
	text = CleanLine(text)
	if width <= 0 || ansi.StringWidth(text) <= width {
		return text
	}
	return ansi.Truncate(text, width, "…")
}

// Wrap cleans prose and wraps at spaces, preserving existing line breaks.
// Indented lines and words without spaces are left intact. A nonpositive
// width is unknown and does not wrap (T4.1–T4.2).
func Wrap(text string, width int) string {
	text = CleanBlock(text)
	if width <= 0 {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			continue
		}
		lines[i] = wrapLine(line, width)
	}
	return strings.Join(lines, "\n")
}

// wrapLine receives a cleaned, non-indented line. Only spaces at an
// introduced break are discarded; other whitespace is left as written.
func wrapLine(line string, width int) string {
	var lines []string
	for ansi.StringWidth(line) > width {
		last := -1
		first := -1
		for pos := 0; pos < len(line); {
			next := strings.IndexByte(line[pos:], ' ')
			if next < 0 {
				break
			}
			pos += next
			if first < 0 {
				first = pos
			}
			if ansi.StringWidth(line[:pos]) <= width {
				last = pos
			} else {
				break
			}
			pos++
		}
		if last < 0 {
			last = first // Do not break an overlong word.
		}
		if last < 0 {
			break
		}
		lines = append(lines, strings.TrimRight(line[:last], " "))
		line = strings.TrimLeft(line[last:], " ")
		if line == "" {
			return strings.Join(lines, "\n")
		}
	}
	return strings.Join(append(lines, line), "\n")
}
