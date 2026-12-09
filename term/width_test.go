package term

import "testing"

func TestCellWidth(t *testing.T) {
	tests := []struct {
		text string
		want int
	}{
		{"ascii", 5},
		{"日本", 4},
		{"e\u0301", 1},
		{"a\u200bb", 2},
		{"\x1b[31m", 8}, // The literal \x1b escape remains visible.
		{"\xff", 4},
	}
	for _, tt := range tests {
		if got := CellWidth(tt.text); got != tt.want {
			t.Errorf("CellWidth(%q) = %d, want %d", tt.text, got, tt.want)
		}
	}
}

func TestCut(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"abcdef", 0, "abcdef"},
		{"abcdef", 1, "…"},
		{"abcdef", 4, "abc…"},
		{"abcdef", 6, "abcdef"},
		{"日本語", 5, "日本…"},
		{"e\u0301clair", 3, "e\u0301c…"},
		{"\x1b[2J", 5, `\x1b…`},
	}
	for _, tt := range tests {
		if got := Cut(tt.text, tt.width); got != tt.want {
			t.Errorf("Cut(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
		}
	}
}

func TestWrap(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"one two three four five", 9, "one two\nthree\nfour five"},
		{"one  two three", 8, "one  two\nthree"},
		{"longword next", 4, "longword\nnext"},
		{"longword", 4, "longword"},
		{"longword  ", 4, "longword"},
		{"日本 語文 abc", 5, "日本\n語文\nabc"},
		{"one two\n  one two three\n\tcode code", 4, "one\ntwo\n  one two three\n\tcode code"},
		{"one two", 0, "one two"},
		{"unsafe \x1b[2J", 7, "unsafe\n\\x1b[2J"},
		{"a\r\nb", 1, "a\nb"},
	}
	for _, tt := range tests {
		if got := Wrap(tt.text, tt.width); got != tt.want {
			t.Errorf("Wrap(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
		}
	}
}
