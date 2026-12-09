// Package cli provides the command tree, help, completion, --describe
// answers and extension dispatch shared by the tools.
//
// Tools build one cobra command per entry, recording its input, output,
// roles and kinds in annotations. NewTree turns those entries into the
// root command, adds help, version and completion when the tool has not
// supplied its own, lists <tool>-<name> extensions, and answers --describe
// for the tool and every built-in entry. Run executes it all with fang's
// help and error handling.
package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/x/term"
)

// Exit codes from docs/protocol.md: 2 is usage only, and 3 means the work
// could not be done, so the output says nothing about the input.
const (
	ExitOK              = 0
	ExitProblems        = 1
	ExitUsage           = 2
	ExitUnavailable     = 3
	ExitExtensionFailed = 126
)

// ErrProblems ends a command that has already reported its problems: the
// exit status is 1.
var ErrProblems = errors.New("problems reported")

// UsageError is a command called wrongly. Run prints it with the command's
// usage and exits 2.
type UsageError struct{ Message string }

func (e UsageError) Error() string { return e.Message }

// Usagef makes a UsageError.
func Usagef(format string, a ...any) error { return UsageError{Message: fmt.Sprintf(format, a...)} }

// ExitError ends a command with code.
type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("exit %d", e.Code)
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error { return e.Err }

// Exit ends a command with code, optionally explaining why on stderr.
func Exit(code int, err error) error { return &ExitError{Code: code, Err: err} }

// IsTerminal reports whether w is a terminal.
func IsTerminal(w any) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}
