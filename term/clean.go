package term

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// CleanLine makes data safe for one terminal line. Line endings and tabs
// become spaces; CRLF is one space. Controls, bidi controls, line separators,
// and invalid UTF-8 bytes are shown as visible escapes (T9.1–T9.4).
func CleanLine(text string) string {
	return clean(text, false)
}

// CleanBlock makes data safe for a multiline terminal view. Newlines and
// tabs stay, CRLF becomes a newline, and a standalone CR is escaped.
func CleanBlock(text string) string {
	return clean(text, true)
}

func clean(text string, block bool) string {
	var out strings.Builder
	for i := 0; i < len(text); {
		r, n := utf8.DecodeRuneInString(text[i:])
		switch {
		case r == utf8.RuneError && n == 1:
			fmt.Fprintf(&out, `\x%02x`, text[i])
		case r == '\r' && i+n < len(text) && text[i+n] == '\n':
			if block {
				out.WriteByte('\n')
			} else {
				out.WriteByte(' ')
			}
			n++
		case r == '\n' || r == '\t' || (r == '\r' && !block):
			if block {
				out.WriteRune(r)
			} else {
				out.WriteByte(' ')
			}
		case unsafeRune(r):
			if r < 0x100 {
				fmt.Fprintf(&out, `\x%02x`, r)
			} else {
				fmt.Fprintf(&out, `\u%04x`, r)
			}
		default:
			out.WriteString(text[i : i+n])
		}
		i += n
	}
	return out.String()
}

func unsafeRune(r rune) bool {
	return r < 0x20 || r >= 0x7f && r <= 0x9f ||
		r == 0x061c || r == 0x200e || r == 0x200f ||
		r >= 0x202a && r <= 0x202e || r >= 0x2066 && r <= 0x2069 ||
		r == 0x2028 || r == 0x2029
}
