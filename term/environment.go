package term

import (
	"io"
	"os"

	xterm "github.com/charmbracelet/x/term"
)

// Detect decides one stream's drawing policy once: a pipe is Plain with no
// width, TERM=dumb is Plain but keeps the layout and width, NO_COLOR is
// Attributes, and only a terminal with neither is Color (T1.3, T10.1–T10.4).
// It is called from main, never from a renderer. getenv is supplied so the
// decision can be tested without the process environment.
func Detect(w io.Writer, getenv func(string) string) Style {
	if !IsTerminal(w) {
		return Style{Mode: Plain}
	}
	width := Width(w)
	if getenv("TERM") == "dumb" {
		return Style{Mode: Plain, Width: width}
	}
	if getenv("NO_COLOR") != "" {
		return Style{Mode: Attributes, Width: width}
	}
	return Style{Mode: Color, Width: width}
}

// DetectOS is Detect with the process environment.
func DetectOS(w io.Writer) Style { return Detect(w, os.Getenv) }

// IsTerminal reports whether w is a terminal.
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && xterm.IsTerminal(f.Fd())
}

// Width is w's width in columns, or 0 when it is not a terminal (T4.2).
func Width(w io.Writer) int {
	f, ok := w.(*os.File)
	if !ok {
		return 0
	}
	width, _, err := xterm.GetSize(f.Fd())
	if err != nil {
		return 0
	}
	return width
}
