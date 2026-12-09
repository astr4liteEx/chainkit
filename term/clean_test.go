package term

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestClean(t *testing.T) {
	text := "a\r\nb\nc\rd\te\x1b[31m\x7f\u0085\u061c\u200e\u200f\u202a\u202e\u2066\u2069\u2028\u2029\xff\ufffd"
	tests := []struct {
		name string
		got  string
		want string
	}{
		{"line", CleanLine(text), `a b c d e\x1b[31m\x7f\x85\u061c\u200e\u200f\u202a\u202e\u2066\u2069\u2028\u2029\xff�`},
		{"block", CleanBlock(text), "a\nb\nc\\x0dd\te\\x1b[31m\\x7f\\x85\\u061c\\u200e\\u200f\\u202a\\u202e\\u2066\\u2069\\u2028\\u2029\\xff�"},
		{"empty", CleanLine(""), ""},
		{"safe", CleanBlock("日本語\n\tnaïve e\u0301"), "日本語\n\tnaïve e\u0301"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestCleanEveryControl(t *testing.T) {
	for r := rune(0); r <= 0x9f; r++ {
		if r >= 0x20 && r < 0x7f {
			continue
		}
		t.Run(fmt.Sprintf("U+%04X", r), func(t *testing.T) {
			in := string(r)
			want := fmt.Sprintf(`\x%02x`, r)
			if r == '\r' || r == '\n' || r == '\t' {
				want = " "
			}
			if got := CleanLine(in); got != want {
				t.Errorf("CleanLine(%q) = %q, want %q", in, got, want)
			}
			if r == '\n' || r == '\t' {
				want = in
			} else if r == '\r' {
				want = `\x0d`
			}
			if got := CleanBlock(in); got != want {
				t.Errorf("CleanBlock(%q) = %q, want %q", in, got, want)
			}
		})
	}
}

func FuzzClean(f *testing.F) {
	f.Add("line\r\n\x1b[2J\u202e\xff")
	f.Add("日本 e\u0301")
	f.Fuzz(func(t *testing.T, input string) {
		for _, block := range []bool{false, true} {
			got := clean(input, block)
			if !utf8.ValidString(got) {
				t.Fatalf("not UTF-8: %q", got)
			}
			if again := clean(got, block); again != got {
				t.Fatalf("cleaning twice changed %q to %q", got, again)
			}
			for _, r := range got {
				if unsafeRune(r) && !(block && (r == '\n' || r == '\t')) {
					t.Fatalf("unsafe U+%04X in %q", r, got)
				}
			}
			if !block && strings.ContainsAny(got, "\r\n\t") {
				t.Fatalf("line break in %q", got)
			}
		}
	})
}
