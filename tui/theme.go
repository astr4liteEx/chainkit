// Package tui holds the parts two Bubble Tea interfaces share: themes, keys,
// lists, forms, the command palette and OSC 52 copying.
//
// The package knows nothing about a report or an inventory. It draws only
// values a caller passes in, and reads terminal data through chainkit/term so
// the interactive and command-line looks cannot drift apart. It is a separate
// Go module so command-line tools never depend on Bubble Tea.
package tui

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/astr4liteEx/chainkit/term"
)

// Profile is what the terminal can show. It is decided once in the program
// from NO_COLOR, TERM and COLORTERM, as report-tui does.
type Profile uint8

const (
	// ProfileTrue is a true-colour terminal.
	ProfileTrue Profile = iota
	// ProfileIndexed is a 256-colour terminal: hex colours become the
	// nearest fixed palette colour (16-255), never the terminal's own 16.
	ProfileIndexed
	// ProfileNone is NO_COLOR or TERM=dumb: layout and emphasis stay, colour
	// goes, and the selection stays reverse video.
	ProfileNone
)

// ProfileFromEnv decides the colour profile from the environment.
func ProfileFromEnv(getenv func(string) string) Profile {
	if v := getenv("NO_COLOR"); v != "" || getenv("TERM") == "dumb" {
		return ProfileNone
	}
	switch getenv("COLORTERM") {
	case "truecolor", "24bit":
		return ProfileTrue
	}
	return ProfileIndexed
}

// Token names one of a theme's interface colours.
type Token string

const (
	TokenBg          Token = "bg"
	TokenSurface     Token = "surface"
	TokenText        Token = "text"
	TokenMuted       Token = "muted"
	TokenBorder      Token = "border"
	TokenBorderFocus Token = "border_focus"
	TokenBorderRun   Token = "border_run"
	TokenAccent      Token = "accent"
	TokenOK          Token = "ok"
	TokenWarn        Token = "warn"
	TokenErr         Token = "err"
)

// Tokens are the interface colours in documentation order.
var Tokens = []Token{
	TokenBg, TokenSurface, TokenText, TokenMuted, TokenBorder,
	TokenBorderFocus, TokenBorderRun, TokenAccent, TokenOK, TokenWarn, TokenErr,
}

// DefaultColour is the terminal's own colour.
const defaultColour = "default"

type colourKind uint8

const (
	colourDefault colourKind = iota
	colourIndex
	colourHex
)

// Colour is one theme colour: the terminal's default, an ANSI/256 index, or
// #rrggbb. Its zero value is the terminal's default.
type Colour struct {
	kind  colourKind
	value string
}

// DefaultColour returns the terminal's own colour.
func DefaultColour() Colour { return Colour{} }

// ParseColour reads #rrggbb, an ANSI name, an index 0-255, or default.
func ParseColour(s string) (Colour, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == defaultColour {
		return Colour{}, nil
	}
	if strings.HasPrefix(s, "#") {
		h := strings.TrimPrefix(s, "#")
		if len(h) != 6 {
			return Colour{}, fmt.Errorf("`%s` is not a colour (#rrggbb, a name like red, 0-255 or default)", s)
		}
		if _, err := strconv.ParseUint(h, 16, 24); err != nil {
			return Colour{}, fmt.Errorf("`%s` is not a colour (#rrggbb, a name like red, 0-255 or default)", s)
		}
		return Colour{kind: colourHex, value: "#" + h}, nil
	}
	if n, ok := ansiNames[s]; ok {
		return Colour{kind: colourIndex, value: strconv.Itoa(n)}, nil
	}
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n <= 255 {
		return Colour{kind: colourIndex, value: strconv.Itoa(n)}, nil
	}
	return Colour{}, fmt.Errorf("`%s` is not a colour (#rrggbb, a name like red, 0-255 or default)", s)
}

var ansiNames = map[string]int{
	"black": 0, "red": 1, "green": 2, "yellow": 3, "blue": 4, "magenta": 5, "cyan": 6, "white": 7,
	"bright-black": 8, "bright-red": 9, "bright-green": 10, "bright-yellow": 11,
	"bright-blue": 12, "bright-magenta": 13, "bright-cyan": 14, "bright-white": 15,
}

// IsDefault reports whether the terminal's own colour is used.
func (c Colour) IsDefault() bool { return c.kind == colourDefault }

// String returns the documented spelling.
func (c Colour) String() string {
	if c.kind == colourDefault {
		return defaultColour
	}
	return c.value
}

// Lipgloss returns the colour to draw with. A default colour is NoColor, so
// no escape sequence is emitted for it.
func (c Colour) Lipgloss() any {
	if c.kind == colourDefault {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(c.value)
}

// style renders a theme colour; a default colour leaves the text untouched.
func (c Colour) style() lipgloss.Style {
	s := lipgloss.NewStyle()
	if c.kind != colourDefault {
		s = s.Foreground(lipgloss.Color(c.value))
	}
	return s
}

// rgb returns the colour's RGB value when it has one.
func (c Colour) rgb() (r, g, b int, ok bool) {
	switch c.kind {
	case colourHex:
		var n uint64
		n, err := strconv.ParseUint(strings.TrimPrefix(c.value, "#"), 16, 24)
		if err != nil {
			return 0, 0, 0, false
		}
		return int(n >> 16), int(n >> 8 & 0xff), int(n & 0xff), true
	case colourIndex:
		i, err := strconv.Atoi(c.value)
		if err != nil {
			return 0, 0, 0, false
		}
		return indexRGB(i)
	}
	return 0, 0, 0, false
}

// indexRGB is xterm's colour for an ANSI or 256-colour index.
func indexRGB(i int) (int, int, int, bool) {
	if i < 0 || i > 255 {
		return 0, 0, 0, false
	}
	if i < 16 {
		h := xterm16[i]
		return int(h >> 16), int(h >> 8 & 0xff), int(h & 0xff), true
	}
	if i < 232 {
		n := i - 16
		level := func(x int) int { return []int{0, 95, 135, 175, 215, 255}[x] }
		return level(n / 36), level(n / 6 % 6), level(n % 6), true
	}
	g := 8 + 10*(i-232)
	return g, g, g, true
}

var xterm16 = [16]uint32{
	0x000000, 0xcd0000, 0x00cd00, 0xcdcd00, 0x0000ee, 0xcd00cd, 0x00cdcd, 0xe5e5e5,
	0x7f7f7f, 0xff0000, 0x00ff00, 0xffff00, 0x5c5cff, 0xff00ff, 0x00ffff, 0xffffff,
}

// nearest256 is the closest fixed palette colour (16-255), never 0-15.
func nearest256(c Colour) Colour {
	r, g, b, ok := c.rgb()
	if !ok || c.kind != colourHex {
		return c
	}
	best, bestDist := 16, 1<<62
	for i := 16; i <= 255; i++ {
		x, y, z, _ := indexRGB(i)
		d := sq(r-x) + sq(g-y) + sq(b-z)
		if d < bestDist {
			best, bestDist = i, d
		}
	}
	return Colour{kind: colourIndex, value: strconv.Itoa(best)}
}

func sq(n int) int { return n * n }

// severityRule is a severity colour by exact name or glob, or a place on the
// scale. Rules within a layer keep the order they were written in.
type severityRule struct {
	pattern string
	colour  *Colour
	scale   int
}

// Theme is the resolved look: 11 interface colours and the severity mapping.
// The zero value is not useful; use a built-in or resolve one.
type Theme struct {
	Name    string
	Colours map[Token]Colour

	layers      [][]severityRule
	scale       []Colour
	boldRanks   int
	profile     Profile
	useTerminal bool
}

var builtinNames = []string{"charm", "terminal", "light"}

// BuiltinNames lists the built-in themes in the picker's order.
func BuiltinNames() []string { return append([]string(nil), builtinNames...) }

// IsBuiltinName reports whether name is one of the built-in themes, ignoring
// case.
func IsBuiltinName(name string) bool {
	for _, b := range builtinNames {
		if strings.EqualFold(name, b) {
			return true
		}
	}
	return false
}

func hex(s string) Colour {
	c, _ := ParseColour(s)
	return c
}

func idx(i int) Colour { return Colour{kind: colourIndex, value: strconv.Itoa(i)} }

func newTheme(name string, colours map[Token]Colour, scale []Colour) Theme {
	names := []string{"critical", "high", "medium", "low", "info"}
	layer := make([]severityRule, 0, len(names))
	for i, n := range names {
		layer = append(layer, severityRule{pattern: n, scale: i})
	}
	return Theme{Name: name, Colours: colours, scale: scale, layers: [][]severityRule{layer}}
}

// BuiltinTheme returns a built-in theme by name, before a profile is applied.
func BuiltinTheme(name string) (Theme, bool) {
	switch strings.ToLower(name) {
	case "charm":
		return newTheme("charm", map[Token]Colour{
			TokenBg: hex("#1a1a24"), TokenSurface: hex("#2a2a3a"), TokenText: hex("#dddddd"),
			TokenMuted: hex("#7a7a8c"), TokenBorder: hex("#44445a"), TokenBorderFocus: hex("#7d56f4"),
			TokenBorderRun: hex("#f25d94"), TokenAccent: hex("#7d56f4"), TokenOK: hex("#04b575"),
			TokenWarn: hex("#ffd75f"), TokenErr: hex("#ff5f87"),
		}, []Colour{hex("#ff5f87"), hex("#ff875f"), hex("#ffd75f"), hex("#87afff"), hex("#8a8a8a")}), true
	case "terminal":
		// The severity colours are term's own T3.1 palette.
		scale := make([]Colour, 0, 5)
		for _, level := range []string{"critical", "high", "medium", "low", "info"} {
			if sgr, _, ok := term.SeverityColour(level); ok {
				scale = append(scale, idx(atoi(sgr)))
			}
		}
		t := newTheme("terminal", map[Token]Colour{
			TokenBg: DefaultColour(), TokenSurface: DefaultColour(), TokenText: DefaultColour(),
			TokenMuted: idx(8), TokenBorder: idx(8), TokenBorderFocus: idx(5),
			TokenBorderRun: idx(13), TokenAccent: idx(5), TokenOK: idx(2),
			TokenWarn: idx(3), TokenErr: idx(1),
		}, scale)
		t.boldRanks = 2
		t.useTerminal = true
		return t, true
	case "light":
		return newTheme("light", map[Token]Colour{
			TokenBg: hex("#fafafa"), TokenSurface: hex("#ececf2"), TokenText: hex("#2a2a3a"),
			TokenMuted: hex("#6c6c80"), TokenBorder: hex("#c6c6d4"), TokenBorderFocus: hex("#6a3fe0"),
			TokenBorderRun: hex("#d6336c"), TokenAccent: hex("#6a3fe0"), TokenOK: hex("#0a8a5a"),
			TokenWarn: hex("#b07800"), TokenErr: hex("#d6336c"),
		}, []Colour{hex("#d6336c"), hex("#d9622b"), hex("#b07800"), hex("#3a6fd8"), hex("#6c6c80")}), true
	}
	return Theme{}, false
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// ThemeSpec is an inline theme or a theme file: a base and overrides. A nil
// pointer means the default theme. Rules in Severity keep their written order.
type ThemeSpec struct {
	Base          string
	Colours       map[string]string
	Severity      []SeverityRule
	SeverityScale []string
}

// SeverityRule is one severity colour by exact name or glob.
type SeverityRule struct {
	Pattern string
	Colour  string
}

// ThemeByName resolves a built-in name or themes/<name>.yaml under dir. An
// empty name is charm. Problems are returned for a toast and each bad part
// falls back to its base value.
func ThemeByName(name, dir string, profile Profile) (Theme, []string) {
	if name == "" {
		t, _ := BuiltinTheme("charm")
		return applyProfile(t, profile), nil
	}
	if t, ok := BuiltinTheme(name); ok {
		return applyProfile(t, profile), nil
	}
	spec, problems, err := LoadThemeFile(dir, name)
	if err != nil {
		problems = append(problems, fmt.Sprintf("themes/%s.yaml: %v", name, err))
		t, _ := BuiltinTheme("charm")
		return applyProfile(t, profile), problems
	}
	t, more := ThemeFromSpec(&spec, dir, profile)
	return t, append(problems, more...)
}

// ThemeFromSpec resolves an inline spec, whose base defaults to charm.
func ThemeFromSpec(spec *ThemeSpec, dir string, profile Profile) (Theme, []string) {
	if spec == nil {
		t, _ := BuiltinTheme("charm")
		return applyProfile(t, profile), nil
	}
	t, problems := layerSpec(*spec, dir, nil)
	return applyProfile(t, profile), problems
}

func layerSpec(spec ThemeSpec, dir string, seen []string) (Theme, []string) {
	var t Theme
	var problems []string
	base := spec.Base
	if base == "" {
		base = "charm"
	}
	if b, ok := BuiltinTheme(base); ok {
		t = b
	} else {
		child, more, err := LoadThemeFile(dir, base)
		problems = append(problems, more...)
		if err != nil {
			problems = append(problems, fmt.Sprintf("theme %s: no such theme (%s, or a file in themes/)", base, strings.Join(builtinNames, ", ")))
			t, _ = BuiltinTheme("charm")
		} else {
			for _, s := range seen {
				if s == base {
					problems = append(problems, fmt.Sprintf("themes/%s.yaml: base: a loop (%s)", base, strings.Join(append(seen, base), " -> ")))
					t, _ = BuiltinTheme("charm")
					base = ""
					break
				}
			}
			if base != "" {
				t, more = layerSpec(child, dir, append(seen, base))
				problems = append(problems, more...)
			}
		}
	}
	for name, value := range spec.Colours {
		token := Token(strings.ToLower(name))
		if !knownToken(token) {
			problems = append(problems, fmt.Sprintf("colors.%s: unknown colour (one of %s)", name, tokenList()))
			continue
		}
		c, err := ParseColour(value)
		if err != nil {
			problems = append(problems, fmt.Sprintf("colors.%s: %v", name, err))
			continue
		}
		t.Colours[token] = c
	}
	if len(spec.Severity) > 0 {
		var layer []severityRule
		for _, rule := range spec.Severity {
			c, err := ParseColour(rule.Colour)
			if err != nil {
				problems = append(problems, fmt.Sprintf("severity.%s: %v", rule.Pattern, err))
				continue
			}
			cc := c
			layer = append(layer, severityRule{pattern: strings.ToLower(rule.Pattern), colour: &cc})
		}
		if len(layer) > 0 {
			t.layers = append([][]severityRule{layer}, t.layers...)
		}
	}
	if len(spec.SeverityScale) > 0 {
		scale := make([]Colour, 0, len(spec.SeverityScale))
		for _, s := range spec.SeverityScale {
			c, err := ParseColour(s)
			if err != nil {
				problems = append(problems, fmt.Sprintf("severity_scale: %v", err))
				scale = nil
				break
			}
			scale = append(scale, c)
		}
		if len(scale) > 0 {
			t.scale = scale
		}
	}
	return t, problems
}

func knownToken(t Token) bool {
	for _, x := range Tokens {
		if x == t {
			return true
		}
	}
	return false
}

func tokenList() string {
	names := make([]string, len(Tokens))
	for i, t := range Tokens {
		names[i] = string(t)
	}
	return strings.Join(names, ", ")
}

func applyProfile(t Theme, p Profile) Theme {
	t.profile = p
	switch p {
	case ProfileTrue:
		return t
	case ProfileIndexed:
		for k, c := range t.Colours {
			t.Colours[k] = nearest256(c)
		}
		for i := range t.scale {
			t.scale[i] = nearest256(t.scale[i])
		}
		for _, layer := range t.layers {
			for i := range layer {
				if layer[i].colour != nil {
					c := nearest256(*layer[i].colour)
					layer[i].colour = &c
				}
			}
		}
	case ProfileNone:
		for k := range t.Colours {
			t.Colours[k] = DefaultColour()
		}
		for i := range t.scale {
			t.scale[i] = DefaultColour()
		}
		for _, layer := range t.layers {
			for i := range layer {
				if layer[i].colour == nil {
					// A scale rule keeps its rank, so critical and high
					// keep their bold even without colour.
					continue
				}
				c := DefaultColour()
				layer[i].colour = &c
			}
		}
		if t.boldRanks < 2 {
			t.boldRanks = 2
		}
	}
	return t
}

// Colour returns a token's resolved colour.
func (t Theme) Colour(token Token) Colour { return t.Colours[token] }

// Style returns a token's colour as a style.
func (t Theme) Style(token Token) lipgloss.Style { return t.Colour(token).style() }

// Paint paints text with a token's colour. Callers clean data first.
func (t Theme) Paint(token Token, text string) string { return t.Style(token).Render(text) }

// Bold renders bold text.
func (t Theme) Bold(text string) string { return lipgloss.NewStyle().Bold(true).Render(text) }

// Faint renders secondary text.
func (t Theme) Faint(text string) string { return lipgloss.NewStyle().Faint(true).Render(text) }

// Accent renders highlighted text.
func (t Theme) Accent(text string) string { return t.Paint(TokenAccent, text) }

// Muted renders secondary text in the muted colour.
func (t Theme) Muted(text string) string { return t.Paint(TokenMuted, text) }

// Error renders an error in the theme's error colour.
func (t Theme) Error(text string) string { return t.Paint(TokenErr, text) }

// SeverityStyle finds a severity's style: the theme's exact names, then its
// globs in order, then the base layers the same way, then the level's rank on
// severity_scale. The last scale colour repeats.
func (t Theme) SeverityStyle(level string, rank int) lipgloss.Style {
	level = strings.ToLower(term.CleanLine(level))
	for _, layer := range t.layers {
		for _, r := range layer {
			if r.pattern == level && !isGlob(r.pattern) {
				return t.ruleStyle(r)
			}
		}
		for _, r := range layer {
			if isGlob(r.pattern) && glob(r.pattern, level) {
				return t.ruleStyle(r)
			}
		}
	}
	if len(t.scale) == 0 {
		return lipgloss.NewStyle()
	}
	i := rank
	if i < 0 {
		i = 0
	}
	if i >= len(t.scale) {
		i = len(t.scale) - 1
	}
	s := t.scale[i].style()
	return s
}

func (t Theme) ruleStyle(r severityRule) lipgloss.Style {
	if r.colour != nil {
		return r.colour.style()
	}
	if len(t.scale) == 0 {
		return lipgloss.NewStyle()
	}
	i := r.scale
	if i >= len(t.scale) {
		i = len(t.scale) - 1
	}
	s := t.scale[i].style()
	if i < t.boldRanks {
		s = s.Bold(true)
	}
	return s
}

// SeverityWord draws a severity word in its colour. The word is still there
// with no colour, so it remains the signal (T2.11).
func (t Theme) SeverityWord(level string, rank int) string {
	return t.SeverityStyle(level, rank).Render(term.CleanLine(level))
}

// StateStyle draws a standard state word in term's semantic colour (T3.4).
// An unknown state is plain.
func (t Theme) StateStyle(state string) lipgloss.Style {
	if t.profile == ProfileNone {
		return lipgloss.NewStyle()
	}
	if sgr, ok := term.StateColour(state); ok {
		return idx(atoi(sgr)).style()
	}
	return lipgloss.NewStyle()
}

// StateWord draws a standard state word, or an unknown one plain.
func (t Theme) StateWord(state string) string {
	return t.StateStyle(state).Render(term.CleanLine(state))
}

// Selected is the selected row: the surface colour, or reverse video when the
// theme has no surface (terminal or no-colour profiles).
func (t Theme) Selected() lipgloss.Style {
	surface := t.Colour(TokenSurface)
	if surface.IsDefault() {
		return lipgloss.NewStyle().Reverse(true)
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(surface.value))
}

// SelectedOnPopup is the selected row in a popup, which is on surface.
func (t Theme) SelectedOnPopup() lipgloss.Style {
	if t.Colour(TokenBg) == t.Colour(TokenSurface) {
		return lipgloss.NewStyle().Reverse(true)
	}
	if t.Colour(TokenBg).IsDefault() {
		return lipgloss.NewStyle().Reverse(true)
	}
	return lipgloss.NewStyle().Background(lipgloss.Color(t.Colour(TokenBg).value))
}

// Badge draws a filled label, or reverse video when the theme has no bg.
func (t Theme) Badge(c Colour) lipgloss.Style {
	bg := t.Colour(TokenBg)
	s := lipgloss.NewStyle()
	if bg.IsDefault() || c.IsDefault() {
		if !c.IsDefault() {
			s = s.Foreground(lipgloss.Color(c.value))
		}
		return s.Reverse(true).Bold(true)
	}
	return s.Foreground(lipgloss.Color(bg.value)).Background(lipgloss.Color(c.value)).Bold(true)
}

// Border returns a rounded panel border in the focused or normal colour.
func (t Theme) Border(focused bool) lipgloss.Style {
	token := TokenBorder
	if focused {
		token = TokenBorderFocus
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(t.Colour(token).value))
}

func isGlob(p string) bool { return strings.ContainsAny(p, "*?") }

func glob(pattern, name string) bool {
	p, n := []rune(pattern), []rune(name)
	var goMatch func(p, n []rune) bool
	goMatch = func(p, n []rune) bool {
		if len(p) == 0 {
			return len(n) == 0
		}
		switch p[0] {
		case '*':
			for i := 0; i <= len(n); i++ {
				if goMatch(p[1:], n[i:]) {
					return true
				}
			}
			return false
		case '?':
			return len(n) > 0 && goMatch(p[1:], n[1:])
		default:
			return len(n) > 0 && p[0] == n[0] && goMatch(p[1:], n[1:])
		}
	}
	return goMatch(p, n)
}
