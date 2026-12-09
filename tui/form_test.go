package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func formFixture() *Form {
	return NewForm([]Field{
		{Name: "TITLE", Label: "Title", Kind: FieldText, Required: true},
		{Name: "FILE", Label: "File", Kind: FieldFile},
		{Name: "KIND", Label: "Kind", Kind: FieldChoice, Options: []string{"a", "b", "c"}, Default: "b"},
		{Name: "STRICT", Label: "Strict", Kind: FieldFlag},
	})
}

func ctrl(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Mod: tea.ModCtrl}
}

func TestFormDefaultsAndMovement(t *testing.T) {
	f := formFixture()
	if got := f.Values(); got[0] != "" || got[2] != "b" || got[3] != "no" {
		t.Fatalf("defaults = %v", got)
	}
	if got := f.Update(msg(tea.KeyTab, "")); got != OutcomeStay || f.Field() != 1 {
		t.Fatalf("tab: %v, field %d", got, f.Field())
	}
	f.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if f.Field() != 0 {
		t.Errorf("shift-tab field = %d", f.Field())
	}
	f.Update(msg(tea.KeyUp, ""))
	if f.Field() != 3 {
		t.Errorf("up field = %d", f.Field())
	}
	f.Update(msg(tea.KeyDown, ""))
	if f.Field() != 0 {
		t.Errorf("down field = %d", f.Field())
	}
}

func TestFormTypingAndPaste(t *testing.T) {
	f := formFixture()
	f.Update(msg('H', "H"))
	f.Update(msg('i', "i"))
	if got := f.Value(0); got != "Hi" {
		t.Fatalf("text = %q", got)
	}
	f.Update(msg(tea.KeyBackspace, ""))
	if got := f.Value(0); got != "H" {
		t.Errorf("backspace = %q", got)
	}
	f.Update(ctrl('u'))
	if got := f.Value(0); got != "" {
		t.Errorf("ctrl-u = %q", got)
	}
	f.Paste("one\ntwo\r\nthree\ttab")
	if got := f.Value(0); got != "one two three tab" {
		t.Errorf("paste = %q", got)
	}
	f.Update(msg(tea.KeyTab, ""))
	f.Paste("path")
	if got := f.Value(1); got != "path" {
		t.Errorf("file paste = %q", got)
	}
	f.Update(msg(tea.KeyTab, ""))
	f.Paste("ignored")
	if got := f.Value(2); got != "b" {
		t.Errorf("choice paste = %q", got)
	}
}

func TestFormChoiceFlagAndPicker(t *testing.T) {
	f := formFixture()
	f.Update(msg(tea.KeyTab, ""))
	f.Update(msg(tea.KeyTab, ""))
	if f.Field() != 2 {
		t.Fatalf("field = %d", f.Field())
	}
	f.Update(msg(tea.KeyRight, ""))
	if got := f.Value(2); got != "c" {
		t.Errorf("right = %q", got)
	}
	f.Update(msg(tea.KeyRight, ""))
	if got := f.Value(2); got != "a" {
		t.Errorf("right wrapped = %q", got)
	}
	f.Update(msg(tea.KeyLeft, ""))
	if got := f.Value(2); got != "c" {
		t.Errorf("left = %q", got)
	}
	f.Update(msg(tea.KeyTab, ""))
	f.Update(msg(tea.KeySpace, " "))
	if got := f.Value(3); got != "yes" {
		t.Errorf("flag = %q", got)
	}
	f.Update(msg(tea.KeySpace, " "))
	if got := f.Value(3); got != "no" {
		t.Errorf("flag second = %q", got)
	}
	f.Update(msg(tea.KeyUp, ""))
	f.Update(msg(tea.KeyUp, ""))
	if f.Field() != 1 {
		t.Fatalf("file field = %d", f.Field())
	}
	if got := f.Update(ctrl('f')); got != OutcomePick {
		t.Errorf("ctrl-f = %v", got)
	}
	f.Update(msg(tea.KeyUp, ""))
	if got := f.Update(ctrl('f')); got == OutcomePick {
		t.Error("ctrl-f picked for a text field")
	}
}

func TestFormRequiredAndOutcomes(t *testing.T) {
	f := formFixture()
	if got := f.Update(msg(tea.KeyEnter, "")); got != OutcomeStay {
		t.Fatalf("empty submit = %v", got)
	}
	if f.Field() != 0 || !strings.Contains(f.Err, "TITLE is required") {
		t.Errorf("required error = %q, field %d", f.Err, f.Field())
	}
	f.Update(msg('x', "x"))
	if f.Err != "" {
		t.Errorf("typing left error %q", f.Err)
	}
	if got := f.Update(msg(tea.KeyEnter, "")); got != OutcomeRun {
		t.Errorf("submit = %v", got)
	}
	if got := f.Update(msg(tea.KeyEsc, "")); got != OutcomeBack {
		t.Errorf("esc = %v", got)
	}
	empty := NewForm(nil)
	if got := empty.Update(msg(tea.KeyEnter, "")); got != OutcomeRun {
		t.Errorf("empty form enter = %v", got)
	}
	if got := empty.Update(msg(tea.KeyEsc, "")); got != OutcomeBack {
		t.Errorf("empty form esc = %v", got)
	}
}

func TestFormEnvAndLabel(t *testing.T) {
	f := formFixture()
	f.SetValue(0, "Hello")
	f.Update(msg(tea.KeyTab, ""))
	f.SetValue(1, "a.txt")
	env := f.Env()
	if len(env) != 4 || env[0] != (KeyValue{"TITLE", "Hello"}) || env[3] != (KeyValue{"STRICT", "no"}) {
		t.Errorf("env = %v", env)
	}
	if got := f.Label("edit"); got != "edit TITLE=Hello FILE=a.txt KIND=b STRICT=no" {
		t.Errorf("label = %q", got)
	}
}

func TestFormView(t *testing.T) {
	f := formFixture()
	theme, _ := BuiltinTheme("terminal")
	got := f.View(theme, 40)
	for _, want := range []string{"›", "Title:", "Kind:", "b"} {
		if !strings.Contains(got, want) {
			t.Errorf("view does not contain %q:\n%s", want, got)
		}
	}
	f.Update(msg(tea.KeyEnter, ""))
	if !strings.Contains(f.View(theme, 40), "TITLE is required") {
		t.Error("view does not show the error")
	}
	if width := maxLineWidth(f.View(theme, 12)); width > 12 {
		t.Errorf("view is %d cells wide", width)
	}
}

func maxLineWidth(text string) int {
	w := 0
	for _, line := range strings.Split(text, "\n") {
		w = max(w, cellWidth(line))
	}
	return w
}

func cellWidth(text string) int {
	// Tests only need ASCII here; keeping the helper local avoids depending on
	// a terminal.
	return len([]rune(stripANSI(text)))
}
