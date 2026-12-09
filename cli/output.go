package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/astr4liteEx/chainkit/record"
	"github.com/astr4liteEx/chainkit/term"
)

// Output writes a command's JSON Lines records. Terminals draw tables
// through term's renderer in a later layer; this type is the data path
// shared by every command, and the plain stderr form of problems.
type Output struct {
	w, diag io.Writer
	tool    string
	errors  int
	warns   int
}

// NewOutput writes records to w and problem lines to diag. A nil diag
// keeps problems off stderr.
func NewOutput(w, diag io.Writer, tool string) *Output {
	return &Output{w: w, diag: diag, tool: tool}
}

// Write emits one record with record.Emit: deterministic, one line, one
// write.
func (o *Output) Write(v any) error {
	if err := record.Emit(o.w, v); err != nil {
		return fmt.Errorf("write record: %w", err)
	}
	return nil
}

// WriteRaw passes a record through exactly as it arrived.
func (o *Output) WriteRaw(raw []byte) error {
	if _, err := o.w.Write(append(append([]byte(nil), raw...), '\n')); err != nil {
		return fmt.Errorf("write record: %w", err)
	}
	return nil
}

// Problem writes p both ways: a record on stdout and one line on stderr.
// It fills in the tool's name when the problem has none.
func (o *Output) Problem(p record.Problem) error {
	if p.Command == "" {
		p.Command = o.tool
	}
	if err := o.Write(p); err != nil {
		return err
	}
	switch p.Level {
	case record.Error:
		o.errors++
	case record.Warning:
		o.warns++
	}
	if o.diag != nil {
		var b strings.Builder
		b.WriteString(o.tool + ": ")
		if p.Path != "" {
			b.WriteString(term.CleanLine(p.Path))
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
		b.WriteString(term.CleanLine(p.Message))
		b.WriteByte('\n')
		if _, err := io.WriteString(o.diag, b.String()); err != nil {
			return fmt.Errorf("write problem: %w", err)
		}
	}
	return nil
}

// Errorf reports an error-level problem at path.
func (o *Output) Errorf(path, rule string, line int, format string, a ...any) error {
	return o.Problem(record.Problem{Path: path, Line: line, Rule: rule, Level: record.Error, Message: fmt.Sprintf(format, a...)})
}

// Warnf reports a warning at path.
func (o *Output) Warnf(path, rule string, line int, format string, a ...any) error {
	return o.Problem(record.Problem{Path: path, Line: line, Rule: rule, Level: record.Warning, Message: fmt.Sprintf(format, a...)})
}

// Errors is the number of error-level problems written.
func (o *Output) Errors() int { return o.errors }

// Warnings is the number of warnings written.
func (o *Output) Warnings() int { return o.warns }
