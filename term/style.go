package term

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Mode is selected by main for a particular output stream. Plain is for
// pipes and TERM=dumb, Attributes for a terminal with NO_COLOR, and Color
// for a terminal that allows colours (T1.3, T10.1–T10.3).
type Mode uint8

const (
	Plain Mode = iota
	Attributes
	Color
)

// Style carries the already-decided drawing policy. Width is in terminal
// cells; zero means unknown. Neither styling nor layout queries a terminal.
type Style struct {
	Mode  Mode
	Width int
}

type paint struct {
	color       string
	bold, faint bool
}

var (
	paintBold      = paint{bold: true}
	paintFaint     = paint{faint: true}
	paintGrey      = paint{color: "8"}
	paintHeading   = paint{color: "5", bold: true}
	severityPaints = map[string]paint{
		"critical": {color: "1", bold: true},
		"high":     {color: "208", bold: true},
		"medium":   {color: "3"},
		"low":      {color: "4"},
		"info":     {color: "8"},
	}
	problemPaints = map[string]paint{
		"error":   {color: "1", bold: true},
		"warning": {color: "3", bold: true},
	}
	statePaints = map[string]paint{
		"ready": {color: "2"}, "passed": {color: "2"}, "applied": {color: "2"},
		"published": {color: "2"}, "ok": {color: "2"}, "supported": {color: "2"}, "fixed": {color: "2"},
		"pending": {color: "4"}, "checking": {color: "4"}, "approved": {color: "4"}, "announced": {color: "4"},
		"blocked": {color: "3"}, "warned": {color: "3"}, "end_of_sale": {color: "3"},
		"legacy": {color: "3"}, "host-missing": {color: "3"},
		"failed": {color: "1"}, "rejected": {color: "1"}, "stale": {color: "1"},
		"deleted": {color: "1"}, "forced": {color: "1"}, "unreachable": {color: "1"},
		"end_of_life": {color: "1"}, "new": {color: "1"},
		"withdrawn": {color: "8"}, "skipped": {color: "8"}, "unknown": {color: "8"}, "unverified": {color: "8"},
	}
)

// Bold emphasizes cleaned text. Each line is styled separately.
func (s Style) Bold(text string) string { return s.render(paintBold, CleanBlock(text)) }

// Faint marks cleaned secondary text. Each line is styled separately.
func (s Style) Faint(text string) string { return s.render(paintFaint, CleanBlock(text)) }

// Severity draws one of the standard severity words, or an unknown word
// unchanged except for cleaning (T3.1–T3.2).
func (s Style) Severity(level string) string {
	return s.render(severityPaints[level], CleanLine(level))
}

// SeverityColour reports the colour and bold flag used for a standard
// severity word (T3.1). It lets an interactive view reuse the same palette
// without copying it. An unknown word has no colour.
func SeverityColour(level string) (colour string, bold, ok bool) {
	p, ok := severityPaints[level]
	return p.color, p.bold, ok
}

// StateColour reports the colour used for a standard state word (T3.4).
// An unknown word has no colour.
func StateColour(state string) (colour string, ok bool) {
	p, ok := statePaints[state]
	return p.color, ok
}

// ProblemLevel draws error or warning, or an unknown word plain (T3.3).
func (s Style) ProblemLevel(level string) string {
	return s.render(problemPaints[level], CleanLine(level))
}

// State draws a standard state word in its semantic colour (T3.4).
func (s Style) State(state string) string {
	return s.render(statePaints[state], CleanLine(state))
}

// Rule draws a grey rule of width cells (T6.3).
func (s Style) Rule(width int) string {
	if width <= 0 {
		return ""
	}
	return s.render(paintGrey, strings.Repeat("─", width))
}

// Facts joins nonempty, cleaned values with a faint separator (T6.2).
func (s Style) Facts(parts ...string) string {
	var values []string
	for _, part := range parts {
		if part != "" {
			values = append(values, CleanLine(part))
		}
	}
	return strings.Join(values, s.render(paintFaint, "  ·  "))
}

// Diff keeps the diff markers while colouring added and removed lines (T6.5).
func (s Style) Diff(text string) string {
	lines := strings.Split(CleanBlock(text), "\n")
	for i, line := range lines {
		switch {
		case strings.HasPrefix(line, "+"):
			lines[i] = s.render(paint{color: "2"}, line)
		case strings.HasPrefix(line, "-"):
			lines[i] = s.render(paint{color: "1"}, line)
		}
	}
	return strings.Join(lines, "\n")
}

// render accepts only text that has already been cleaned. Separating lines
// before applying lipgloss prevents a style from crossing a newline (T2.13).
func (s Style) render(p paint, text string) string {
	if s.Mode != Attributes && s.Mode != Color {
		return text
	}
	style := lipgloss.NewStyle().Bold(p.bold).Faint(p.faint)
	if s.Mode == Color && p.color != "" {
		style = style.Foreground(lipgloss.Color(p.color))
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		if line != "" {
			lines[i] = style.Render(line)
		}
	}
	return strings.Join(lines, "\n")
}
