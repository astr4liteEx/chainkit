package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseColour(t *testing.T) {
	tests := map[string]string{
		"red": "1", "bright-red": "9", "208": "208", "#FF79C6": "#ff79c6",
		" default ": "default", "0": "0", "255": "255",
	}
	for in, want := range tests {
		c, err := ParseColour(in)
		if err != nil {
			t.Errorf("ParseColour(%q): %v", in, err)
			continue
		}
		if got := c.String(); got != want {
			t.Errorf("ParseColour(%q) = %q, want %q", in, got, want)
		}
	}
	for _, bad := range []string{"", "#123", "#gggggg", "256", "-1", "mauve", "38;5;208"} {
		if _, err := ParseColour(bad); err == nil {
			t.Errorf("ParseColour(%q) accepted an invalid colour", bad)
		}
	}
}

func TestColourProfile(t *testing.T) {
	env := func(values map[string]string) func(string) string {
		return func(k string) string { return values[k] }
	}
	cases := []struct {
		name string
		env  map[string]string
		want Profile
	}{
		{"true", map[string]string{"COLORTERM": "truecolor"}, ProfileTrue},
		{"24bit", map[string]string{"COLORTERM": "24bit"}, ProfileTrue},
		{"indexed", map[string]string{}, ProfileIndexed},
		{"no colour", map[string]string{"NO_COLOR": "1"}, ProfileNone},
		{"dumb", map[string]string{"TERM": "dumb"}, ProfileNone},
		{"empty no colour", map[string]string{"NO_COLOR": ""}, ProfileIndexed},
	}
	for _, tt := range cases {
		if got := ProfileFromEnv(env(tt.env)); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestBuiltinThemes(t *testing.T) {
	for _, name := range BuiltinNames() {
		theme, ok := BuiltinTheme(name)
		if !ok {
			t.Fatalf("BuiltinTheme(%q) missing", name)
		}
		if len(theme.Colours) != len(Tokens) {
			t.Errorf("%s has %d tokens, want %d", name, len(theme.Colours), len(Tokens))
		}
	}
	if _, ok := BuiltinTheme("nope"); ok {
		t.Error("BuiltinTheme accepted an unknown name")
	}
	if !IsBuiltinName("TERMINAL") || IsBuiltinName("custom") {
		t.Error("IsBuiltinName is wrong")
	}
}

func TestTerminalThemeUsesTermSeverities(t *testing.T) {
	theme, _ := BuiltinTheme("terminal")
	want := map[string]string{"critical": "31", "high": "38;5;208", "medium": "33", "low": "34", "info": "90"}
	for i, level := range []string{"critical", "high", "medium", "low", "info"} {
		got := theme.SeverityWord(level, i)
		if !strings.Contains(got, want[level]) {
			t.Errorf("SeverityWord(%q) = %q, want SGR %q", level, got, want[level])
		}
	}
	if !theme.SeverityStyle("critical", 0).GetBold() {
		t.Error("terminal critical is not bold")
	}
	if !theme.Selected().GetReverse() {
		t.Error("terminal selection is not reverse video")
	}
}

func TestSeverityResolution(t *testing.T) {
	spec := &ThemeSpec{
		Base: "charm",
		Severity: []SeverityRule{
			{Pattern: "*crit*", Colour: "red"},
			{Pattern: "p?", Colour: "green"},
		},
		SeverityScale: []string{"blue", "cyan"},
	}
	theme, problems := ThemeFromSpec(spec, "", ProfileTrue)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if got := theme.SeverityWord("critical", 0); !strings.Contains(got, "31") {
		t.Errorf("glob did not win: %q", got)
	}
	if got := theme.SeverityWord("p1", 4); !strings.Contains(got, "32") {
		t.Errorf("question-mark glob did not match: %q", got)
	}
	// An exact name beats a glob in the same layer.
	spec.Severity = append([]SeverityRule{{Pattern: "critical", Colour: "yellow"}}, spec.Severity...)
	theme, _ = ThemeFromSpec(spec, "", ProfileTrue)
	if got := theme.SeverityWord("critical", 0); !strings.Contains(got, "33") {
		t.Errorf("exact name did not beat the glob: %q", got)
	}
	// An unnamed level uses its rank on the scale, and the last colour repeats.
	if got := theme.SeverityWord("custom", 1); !strings.Contains(got, "36") {
		t.Errorf("scale did not colour rank 1: %q", got)
	}
	if got := theme.SeverityWord("custom", 99); !strings.Contains(got, "36") {
		t.Errorf("the last scale colour did not repeat: %q", got)
	}
}

func TestNoColourProfile(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	if !theme.Colour(TokenBorder).IsDefault() {
		t.Error("no-colour theme kept a border colour")
	}
	if got := theme.SeverityWord("critical", 0); strings.Contains(got, "\x1b[3") {
		t.Errorf("no-colour severity kept a colour: %q", got)
	} else if !strings.Contains(got, "\x1b[1m") {
		t.Errorf("no-colour critical lost its bold: %q", got)
	}
	if !theme.Selected().GetReverse() {
		t.Error("no-colour selection lost reverse video")
	}
}

func TestIndexedProfileUsesFixedPalette(t *testing.T) {
	theme, _ := ThemeByName("charm", "", ProfileIndexed)
	for name, c := range theme.Colours {
		if c.kind == colourHex {
			t.Errorf("%s is still hex: %s", name, c)
		}
		if c.kind == colourIndex && atoi(c.value) < 16 {
			t.Errorf("%s became terminal colour %s", name, c)
		}
	}
}

func TestThemeFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, "themes", name+".yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("base", "colors:\n  accent: red\nseverity_scale: [red, yellow]\n")
	write("child", "base: base\ncolors:\n  accent: green\nseverity:\n  \"*crit*\": blue\n")
	theme, problems := ThemeByName("child", dir, ProfileTrue)
	if len(problems) != 0 {
		t.Fatalf("problems: %v", problems)
	}
	if got := theme.Colour(TokenAccent).String(); got != "2" {
		t.Errorf("child accent = %s, want 2", got)
	}
	if got := theme.SeverityWord("critical", 0); !strings.Contains(got, "34") {
		t.Errorf("child severity = %q", got)
	}
	names, problems := ThemeNames(dir)
	if len(problems) != 0 {
		t.Errorf("ThemeNames problems: %v", problems)
	}
	if strings.Join(names, ",") != "charm,terminal,light,base,child" {
		t.Errorf("ThemeNames = %v", names)
	}
	// A missing theme falls back to charm with a reason.
	theme, problems = ThemeByName("missing", dir, ProfileTrue)
	if len(problems) != 1 || theme.Name != "charm" {
		t.Errorf("missing theme: %q, %v", theme.Name, problems)
	}
	// A file named like a built-in is ignored.
	write("light", "colors: {}\n")
	_, problems = ThemeNames(dir)
	if len(problems) != 1 || !strings.Contains(problems[0], "named like a built-in") {
		t.Errorf("reserved name: %v", problems)
	}
}

func TestThemeFileProblems(t *testing.T) {
	spec, problems, err := ParseThemeSpec([]byte(`
base: 7
unknown: yes
colors:
  accent: mauve
  nope: red
severity:
  critical: [bad]
severity_scale: []
`))
	if err != nil {
		t.Fatal(err)
	}
	if spec.Base != "" {
		t.Errorf("bad base accepted: %q", spec.Base)
	}
	text := strings.Join(problems, "\n")
	for _, want := range []string{"base: not a theme name", "unknown: unknown key", "colors.accent", "colors.nope", "severity.critical", "severity_scale"} {
		if !strings.Contains(text, want) {
			t.Errorf("problems %q do not mention %q", text, want)
		}
	}
	if _, _, err := ParseThemeSpec([]byte("just a string")); err == nil {
		t.Error("non-map theme parsed")
	}
}

func TestThemeBaseLoop(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "themes"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"a": "base: b\n",
		"b": "base: a\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, "themes", name+".yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, problems := ThemeByName("a", dir, ProfileTrue)
	if len(problems) == 0 || !strings.Contains(strings.Join(problems, "\n"), "loop") {
		t.Errorf("loop not reported: %v", problems)
	}
}
