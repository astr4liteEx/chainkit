package term

import (
	"strings"
	"testing"
)

func TestHomePath(t *testing.T) {
	tests := []struct{ path, home, want string }{
		{"/home/u/report.json", "/home/u", "~/report.json"},
		{"/home/u", "/home/u", "~"},
		{"/home/u2/report.json", "/home/u", "/home/u2/report.json"},
		{"report.json", "/home/u", "report.json"},
		{"/home/u/report.json", "/home/u/", "~/report.json"},
		{"/home/u/report.json", "", "/home/u/report.json"},
	}
	for _, tt := range tests {
		if got := HomePath(tt.path, tt.home); got != tt.want {
			t.Errorf("HomePath(%q, %q) = %q, want %q", tt.path, tt.home, got, tt.want)
		}
	}
}

func TestBoxKeepsLayoutWithoutColour(t *testing.T) {
	plain := (Style{Mode: Plain}).Box("Delete it?")
	want := "╭────────────╮\n│ Delete it? │\n╰────────────╯"
	if plain != want {
		t.Errorf("plain box = %q, want %q", plain, want)
	}
	color := (Style{Mode: Color}).Box("Delete it?")
	if !strings.HasPrefix(color, "\x1b[33m╭") {
		t.Errorf("box border is not yellow: %q", color)
	}
	attributes := (Style{Mode: Attributes}).Box("Delete it?")
	if strings.Contains(attributes, "\x1b[33m") || attributes != want {
		t.Errorf("NO_COLOR box = %q, want %q", attributes, want)
	}
}

func TestCheckHasNoTrailingSpace(t *testing.T) {
	d := NewDetail(Style{Mode: Plain})
	d.Check("schema", "passed", "")
	if got, want := d.String(), "  schema       passed"; got != want {
		t.Errorf("check = %q, want %q", got, want)
	}
}

func TestAttributesKeepsStructure(t *testing.T) {
	input := []byte("{\"kind\":\"command\",\"name\":\"echo\",\"source\":\"builtin\",\"summary\":\"Print it\"}\n")
	got := drawRecords(t, input, nil, Style{Mode: Attributes, Width: 60})
	if strings.Contains(got, "\x1b[90m") || strings.Contains(got, "\x1b[32m") {
		t.Errorf("NO_COLOR kept a colour: %q", got)
	}
	if !strings.Contains(got, "\x1b[1mNAME") {
		t.Errorf("NO_COLOR lost bold: %q", got)
	}
	if !strings.Contains(got, "╭") {
		t.Errorf("NO_COLOR lost the layout: %q", got)
	}
}
