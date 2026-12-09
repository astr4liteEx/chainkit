package term

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGolden = flag.Bool("update", false, "update terminal golden files")

func TestMarkdown(t *testing.T) {
	input := "# A heading\none two three four\n  indented text is preserved\n````go\none two three four five\n```\n# still code\n````\nafter \x1b[2J text\n"
	want := "# A heading\none two\nthree four\n  indented text is preserved\n````go\none two three four five\n```\n# still code\n````\nafter\n\\x1b[2J\ntext\n"
	if got := (Style{Mode: Plain, Width: 10}).Markdown(input); got != want {
		t.Errorf("Markdown = %q, want %q", got, want)
	}
	colored := (Style{Mode: Color, Width: 10}).Markdown(input)
	if !strings.HasPrefix(colored, "\x1b[1;35m# A heading\x1b[m\n") {
		t.Errorf("heading = %q", colored)
	}
	if !strings.Contains(colored, "\x1b[2m````go\x1b[m\none two three four five\n```\n# still code\n\x1b[2m````\x1b[m") {
		t.Errorf("fence or code = %q", colored)
	}
	if strings.Contains(colored, "\x1b[2J") {
		t.Errorf("untrusted escape was not cleaned: %q", colored)
	}
}

func TestProseWidth(t *testing.T) {
	input := strings.Repeat("x", 40) + " " + strings.Repeat("y", 40)
	if got := (Style{Width: 0}).Prose(input); got != input {
		t.Errorf("unknown width = %q", got)
	}
	want := strings.Repeat("x", 40) + "\n" + strings.Repeat("y", 40)
	if got := (Style{Width: 100}).Prose(input); got != want {
		t.Errorf("reading width = %q, want %q", got, want)
	}
}

func TestMarkdownGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/markdown.json")
	if err != nil {
		t.Fatal(err)
	}
	var record struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	for _, width := range []int{0, 40, 60, 80, 100} {
		for _, variant := range []struct {
			name string
			mode Mode
		}{{"plain", Plain}, {"color", Color}} {
			name := fmt.Sprintf("markdown-%d-%s.golden", width, variant.name)
			t.Run(name, func(t *testing.T) {
				path := filepath.Join("testdata", name)
				got := []byte((Style{Mode: variant.mode, Width: width}).Markdown(record.Body))
				if *updateGolden {
					if err := os.WriteFile(path, got, 0o644); err != nil {
						t.Fatal(err)
					}
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				if string(got) != string(want) {
					t.Errorf("golden mismatch:\ngot  %q\nwant %q", got, want)
				}
			})
		}
	}
}
