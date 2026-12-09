package tui

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/astr4liteEx/chainkit/term"
)

// MaxCopy is the most text one OSC 52 copy sends. Terminals and tmux cap it;
// a longer transcript belongs in a file.
const MaxCopy = 1024 * 1024

// ErrTooBig is returned when the selected text is over MaxCopy.
var ErrTooBig = errors.New("too big to copy")

// ErrNothing is returned when there is no selection.
var ErrNothing = errors.New("nothing to copy")

// OSC52 returns the escape sequence that sets the terminal's clipboard. The
// terminal performs the write, so it works over SSH too.
func OSC52(text string) []byte {
	return []byte("\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\a")
}

// CopyTarget is the selected item in its two copy forms: its clean text for
// copy (y), and its ID or path for copy_ref (Y).
type CopyTarget struct {
	// What names the copied thing in the toast: "F-003's file".
	What string
	// Text is what copy sends.
	Text string
	// Ref is what copy_ref sends. It defaults to Text when empty.
	Ref string
}

// Select returns the label and text for one of the two copy actions.
func (c CopyTarget) Select(reference bool) (string, string) {
	if reference && c.Ref != "" {
		return c.What, c.Ref
	}
	if !reference && c.Text != "" {
		return c.What, c.Text
	}
	if c.Ref != "" {
		return c.What, c.Ref
	}
	return c.What, c.Text
}

// CopyTo writes one OSC 52 sequence to w. It returns the toast line. A target
// over MaxCopy is refused rather than truncated.
func CopyTo(w io.Writer, target CopyTarget, reference bool) (string, error) {
	if target.Text == "" && target.Ref == "" {
		return "", ErrNothing
	}
	what, text := target.Select(reference)
	if text == "" {
		return "", ErrNothing
	}
	if len(text) > MaxCopy {
		return fmt.Sprintf("%s is too big to copy (%d KiB)", what, len(text)/1024), ErrTooBig
	}
	if _, err := w.Write(OSC52(text)); err != nil {
		return "", err
	}
	if n := strings.Count(strings.TrimRight(text, "\n"), "\n") + 1; n > 1 {
		return fmt.Sprintf("copied %s (%d lines)", what, n), nil
	}
	return "copied " + what, nil
}

// FileTarget is a finding or page file: copy its contents, or its ID.
func FileTarget(id, idOrPath, contents string) CopyTarget {
	return CopyTarget{What: id + "'s file", Text: contents, Ref: idOrPath}
}

// ProblemTarget is one problem: copy "path:line: level rule: message", or
// "path:line".
func ProblemTarget(path string, line int, level, rule, message string) CopyTarget {
	path = term.CleanLine(path)
	at := path
	if line > 0 {
		at = fmt.Sprintf("%s:%d", path, line)
	}
	text := at + ": " + term.CleanLine(level)
	if rule != "" {
		text += " " + term.CleanLine(rule)
	}
	text += ": " + term.CleanLine(message)
	return CopyTarget{What: "the problem", Text: text, Ref: at}
}

// LineTarget is a row with its own line and identifier: a scope row's CSV
// line, or an inventory asset's record line.
func LineTarget(id, line string) CopyTarget {
	if line == "" {
		line = id
	}
	return CopyTarget{What: id, Text: line, Ref: id}
}
