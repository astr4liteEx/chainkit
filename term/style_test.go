package term

import (
	"strings"
	"testing"
)

func TestSeverityAndProblemStyles(t *testing.T) {
	tests := []struct {
		word string
		code string
	}{
		{"critical", "1;31"}, {"high", "1;38;5;208"},
		{"medium", "33"}, {"low", "34"}, {"info", "90"},
		{"error", "1;31"}, {"warning", "1;33"},
	}
	for _, tt := range tests {
		t.Run(tt.word, func(t *testing.T) {
			s := Style{Mode: Color}
			var got string
			if tt.word == "error" || tt.word == "warning" {
				got = s.ProblemLevel(tt.word)
			} else {
				got = s.Severity(tt.word)
			}
			want := "\x1b[" + tt.code + "m" + tt.word + "\x1b[m"
			if got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestExportedColoursMatchTheDrawing(t *testing.T) {
	want := map[string]struct {
		colour string
		bold   bool
	}{
		"critical": {"1", true}, "high": {"208", true}, "medium": {"3", false},
		"low": {"4", false}, "info": {"8", false},
	}
	for word, w := range want {
		colour, bold, ok := SeverityColour(word)
		if !ok || colour != w.colour || bold != w.bold {
			t.Errorf("SeverityColour(%q) = %q, %v, %v; want %q, %v", word, colour, bold, ok, w.colour, w.bold)
		}
	}
	if _, _, ok := SeverityColour("custom"); ok {
		t.Error("SeverityColour accepted an unknown word")
	}
	if colour, ok := StateColour("ready"); !ok || colour != "2" {
		t.Errorf("StateColour(ready) = %q, %v", colour, ok)
	}
	if _, ok := StateColour("custom"); ok {
		t.Error("StateColour accepted an unknown word")
	}
}

func TestStateStyles(t *testing.T) {
	groups := map[string][]string{
		"32": {"ready", "passed", "applied", "published", "ok", "supported", "fixed"},
		"34": {"pending", "checking", "approved", "announced"},
		"33": {"blocked", "warned", "end_of_sale", "legacy", "host-missing"},
		"31": {"failed", "rejected", "stale", "deleted", "forced", "unreachable", "end_of_life", "new"},
		"90": {"withdrawn", "skipped", "unknown", "unverified"},
	}
	for code, words := range groups {
		for _, word := range words {
			want := "\x1b[" + code + "m" + word + "\x1b[m"
			if got := (Style{Mode: Color}).State(word); got != want {
				t.Errorf("State(%q) = %q, want %q", word, got, want)
			}
		}
	}
}

func TestStyleModes(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("NO_COLOR", "1")
	tests := []struct {
		name     string
		style    Style
		severity string
		state    string
		bold     string
		faint    string
	}{
		{"pipe or dumb", Style{Mode: Plain}, "critical", "ready", "title", "note"},
		{"NO_COLOR", Style{Mode: Attributes}, "\x1b[1mcritical\x1b[m", "ready", "\x1b[1mtitle\x1b[m", "\x1b[2mnote\x1b[m"},
		{"colour", Style{Mode: Color}, "\x1b[1;31mcritical\x1b[m", "\x1b[32mready\x1b[m", "\x1b[1mtitle\x1b[m", "\x1b[2mnote\x1b[m"},
		{"unknown mode", Style{Mode: 255}, "critical", "ready", "title", "note"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.style.Severity("critical"); got != tt.severity {
				t.Errorf("Severity = %q, want %q", got, tt.severity)
			}
			if got := tt.style.State("ready"); got != tt.state {
				t.Errorf("State = %q, want %q", got, tt.state)
			}
			if got := tt.style.Bold("title"); got != tt.bold {
				t.Errorf("Bold = %q, want %q", got, tt.bold)
			}
			if got := tt.style.Faint("note"); got != tt.faint {
				t.Errorf("Faint = %q, want %q", got, tt.faint)
			}
		})
	}
}

func TestStylesCleanDataAndEndAtLineBreaks(t *testing.T) {
	s := Style{Mode: Color}
	if got, want := s.Bold("one\x1b[2J\nnext"), "\x1b[1mone\\x1b[2J\x1b[m\n\x1b[1mnext\x1b[m"; got != want {
		t.Errorf("Bold = %q, want %q", got, want)
	}
	for _, got := range []string{
		s.Severity("\x1b[31mhigh"), s.ProblemLevel("\nwarning"), s.State("\x1b[2J"),
	} {
		if strings.Contains(got, "\x1b") {
			t.Errorf("unknown word contains terminal escape: %q", got)
		}
	}
	if got := s.Rule(3); got != "\x1b[90m───\x1b[m" {
		t.Errorf("Rule = %q", got)
	}
}

func TestFactsAndDiff(t *testing.T) {
	color := Style{Mode: Color}
	if got, want := color.Facts("", "first", "\x1b[2J", "last"), "first\x1b[2m  ·  \x1b[m\\x1b[2J\x1b[2m  ·  \x1b[mlast"; got != want {
		t.Errorf("Facts = %q, want %q", got, want)
	}
	if got := color.Facts("", ""); got != "" {
		t.Errorf("empty Facts = %q", got)
	}
	input := "+added\x1b[2J\n-removed\n context\n"
	if got, want := color.Diff(input), "\x1b[32m+added\\x1b[2J\x1b[m\n\x1b[31m-removed\x1b[m\n context\n"; got != want {
		t.Errorf("Diff = %q, want %q", got, want)
	}
	if got, want := (Style{Mode: Attributes}).Diff(input), "+added\\x1b[2J\n-removed\n context\n"; got != want {
		t.Errorf("NO_COLOR Diff = %q, want %q", got, want)
	}
}
