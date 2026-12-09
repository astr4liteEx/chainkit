package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func msg(code rune, text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Text: text}
}

func TestKeyNotationRoundTrips(t *testing.T) {
	for _, written := range []string{
		"a", "G", "enter", "esc", "tab", "shift-tab", "space", "backspace",
		"up", "down", "left", "right", "home", "end", "pgup", "pgdn",
		"f1", "f12", "ctrl-n", "alt-i", "ctrl-alt-x", "ctrl-\\",
	} {
		k, err := ParseKey(written)
		if err != nil {
			t.Errorf("ParseKey(%q): %v", written, err)
			continue
		}
		if got := k.String(); got != written {
			t.Errorf("ParseKey(%q).String() = %q", written, got)
		}
	}
	for _, bad := range []string{"", "ctrl-", "shift-x", "m-x", "f13", "f0", "ab"} {
		if _, err := ParseKey(bad); err == nil {
			t.Errorf("ParseKey(%q) accepted a bad key", bad)
		}
	}
}

func TestKeyFromBubbleTea(t *testing.T) {
	cases := []struct {
		name string
		msg  tea.KeyPressMsg
		want Key
	}{
		{"letter", msg('j', "j"), Key{Code: 'j', Text: "j"}},
		{"shifted", msg('G', "G"), Key{Code: 'G', Text: "G"}},
		{"shifted from lower", tea.KeyPressMsg{Code: 'g', Text: "G", ShiftedCode: 'G'}, Key{Code: 'G', Text: "G"}},
		{"enter", msg(tea.KeyEnter, ""), Key{Code: tea.KeyEnter}},
		{"tab", msg(tea.KeyTab, ""), Key{Code: tea.KeyTab}},
		{"shift tab", tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, Key{Code: tea.KeyTab, Shift: true}},
		{"ctrl n", tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl}, Key{Code: 'n', Text: "n", Ctrl: true}},
		{"alt i", tea.KeyPressMsg{Code: 'i', Text: "i", Mod: tea.ModAlt}, Key{Code: 'i', Text: "i", Alt: true}},
		{"f5", msg(tea.KeyF5, ""), Key{Code: tea.KeyF5}},
		{"ctrl four", tea.KeyPressMsg{Code: 0x1c, Mod: tea.ModCtrl}, Key{Code: '\\', Text: "\\", Ctrl: true}},
		{"space", msg(tea.KeySpace, " "), Key{Code: tea.KeySpace, Text: " "}},
	}
	for _, tt := range cases {
		got := KeyFrom(tt.msg)
		if got != tt.want {
			t.Errorf("%s: got %+v, want %+v", tt.name, got, tt.want)
		}
		if rewritten, err := ParseKey(got.String()); err != nil || rewritten != got {
			t.Errorf("%s: %q does not round-trip: %v", tt.name, got.String(), err)
		}
	}
}

func TestKeyByte(t *testing.T) {
	tests := map[string]byte{"a": 'a', "G": 'G', "ctrl-t": 0x14, "ctrl-\\": 0x1c, "space": ' '}
	for written, want := range tests {
		k, _ := ParseKey(written)
		got, ok := k.Byte()
		if !ok || got != want {
			t.Errorf("%s.Byte() = %d, %v; want %d", written, got, ok, want)
		}
	}
	for _, written := range []string{"up", "enter", "alt-i", "é"} {
		k, _ := ParseKey(written)
		if _, ok := k.Byte(); ok {
			t.Errorf("%s.Byte() accepted a multi-byte key", written)
		}
	}
}

func TestDefaultBindings(t *testing.T) {
	b := NewBindings(RptTUICatalog(), nil, nil)
	if len(b.Troubles) != 0 {
		t.Fatalf("defaults have troubles: %v", b.Troubles)
	}
	cases := []struct {
		written string
		panel   Panel
		want    Action
	}{
		{"j", PanelFindings, ActionDown},
		{"down", PanelRuns, ActionDown},
		{"G", PanelPages, ActionBottom},
		{"?", PanelEvidence, ActionHelp},
		{"/", PanelRuns, ActionPalette},
		{"ctrl-p", PanelScope, ActionPalette},
		{"e", PanelPages, ActionEdit},
		{"c", PanelFindings, ActionCheck},
		{"P", PanelEvidence, ActionPruneEvidence},
	}
	for _, tt := range cases {
		k, _ := ParseKey(tt.written)
		got, ok := b.Action(k, tt.panel)
		if !ok || got != tt.want {
			t.Errorf("%s in %s = %q, %v; want %q", tt.written, tt.panel, got, ok, tt.want)
		}
	}
	if _, ok := b.Action(mustKey(t, "e"), PanelRuns); ok {
		t.Error("edit answered in Runs")
	}
	if _, ok := b.Action(mustKey(t, "n"), PanelFindings); !ok {
		t.Error("n does nothing in Findings")
	}
	if _, ok := b.Action(mustKey(t, "n"), PanelPages); !ok {
		t.Error("n does nothing in Pages")
	}
	if _, ok := b.Action(mustKey(t, "ctrl-g"), PanelFindings); ok {
		t.Error("a run key answered outside a run")
	}
	if got, ok := b.RunAction(mustKey(t, "ctrl-g")); !ok || got != ActionLeaveRun {
		t.Errorf("run action = %q, %v", got, ok)
	}
	if got := b.Written(ActionDown); got != "j, down" {
		t.Errorf("Written(down) = %q", got)
	}
}

func mustKey(t *testing.T, written string) Key {
	t.Helper()
	k, err := ParseKey(written)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func TestRebinding(t *testing.T) {
	b := NewBindings(CommonCatalog(), []Setting{
		{ActionDown, []string{"n"}},
		{ActionQuit, nil},
	}, nil)
	if got, ok := b.Action(mustKey(t, "n"), PanelFindings); !ok || got != ActionDown {
		t.Errorf("new down key = %q, %v", got, ok)
	}
	if _, ok := b.Action(mustKey(t, "j"), PanelFindings); ok {
		t.Error("old down key still works")
	}
	if _, ok := b.Action(mustKey(t, "q"), PanelFindings); ok {
		t.Error("unbound quit still works")
	}
	if !b.Changed(ActionDown) || b.Changed(ActionUp) {
		t.Error("Changed is wrong")
	}
	if got := b.Written(ActionQuit); got != "" {
		t.Errorf("written quit = %q", got)
	}
}

func TestBindingTroubles(t *testing.T) {
	b := NewBindings(RptTUICatalog(), []Setting{
		{Action("nope"), []string{"x"}},
		{ActionUp, []string{"ctrl-"}},
		{ActionToggleTakeover, []string{"up"}},
	}, nil)
	if len(b.Troubles) != 3 {
		t.Fatalf("got %d troubles: %v", len(b.Troubles), b.Troubles)
	}
	if b.Troubles[0].Kind != TroubleUnknownAction || b.Troubles[1].Kind != TroubleBadKey || b.Troubles[2].Kind != TroubleNotOneByte {
		t.Errorf("wrong trouble kinds: %+v", b.Troubles)
	}
	if _, ok := b.Action(mustKey(t, "k"), PanelFindings); !ok {
		t.Error("bad rebind lost the default")
	}
	if got := b.Written(ActionToggleTakeover); got != "ctrl-t" {
		t.Errorf("bad takeover key = %q", got)
	}
	for _, trouble := range b.Troubles {
		if trouble.String() == "" {
			t.Errorf("empty trouble string for %+v", trouble)
		}
	}
}

func TestActionClashes(t *testing.T) {
	// A rebound key taken by a default goes back to its default.
	b := NewBindings(CommonCatalog(), []Setting{{ActionDown, []string{"k"}}}, nil)
	if len(b.Troubles) != 1 || b.Troubles[0].Kind != TroubleClash {
		t.Fatalf("troubles: %v", b.Troubles)
	}
	if got := b.Written(ActionDown); got != "j, down" {
		t.Errorf("down kept %q", got)
	}
	// A swap is judged as a whole and allowed.
	b = NewBindings(CommonCatalog(), []Setting{
		{ActionDown, []string{"k"}},
		{ActionUp, []string{"j"}},
	}, nil)
	if len(b.Troubles) != 0 {
		t.Fatalf("swap troubles: %v", b.Troubles)
	}
	if got, _ := b.Action(mustKey(t, "k"), PanelFindings); got != ActionDown {
		t.Errorf("swap: k = %q", got)
	}
	if got, _ := b.Action(mustKey(t, "j"), PanelFindings); got != ActionUp {
		t.Errorf("swap: j = %q", got)
	}
	// Panel keys clash only within a panel they share.
	b = NewBindings(RptTUICatalog(), []Setting{{ActionNewPage, []string{"e"}}}, nil)
	if len(b.Troubles) != 1 {
		t.Errorf("page/edit clash not reported: %v", b.Troubles)
	}
	b = NewBindings(RptTUICatalog(), []Setting{{ActionNewPage, []string{"f"}}}, nil)
	if len(b.Troubles) != 0 {
		t.Errorf("pages/runs keys clashed: %v", b.Troubles)
	}
}

func TestChainHotkeys(t *testing.T) {
	b := NewBindings(RptTUICatalog(), nil, []Hotkey{
		{"jump", "ctrl-j"},
		{"taken", "j"},
		{"first", "ctrl-o"},
		{"second", "ctrl-o"},
	})
	if got, ok := b.Hotkey(mustKey(t, "ctrl-j")); !ok || got != "jump" {
		t.Errorf("hotkey = %q, %v", got, ok)
	}
	if got, ok := b.Hotkey(mustKey(t, "j")); ok {
		t.Errorf("panel key accepted as a hotkey: %q", got)
	}
	if len(b.Hotkeys()) != 2 {
		t.Errorf("hotkeys = %v", b.Hotkeys())
	}
	// A rebound action that clashes with a hotkey goes back to its default,
	// and the hotkey keeps the key.
	b = NewBindings(CommonCatalog(), []Setting{{ActionDown, []string{"ctrl-j"}}}, []Hotkey{{"jump", "ctrl-j"}})
	if got := b.Written(ActionDown); got != "j, down" {
		t.Errorf("down = %q", got)
	}
	if got, ok := b.Hotkey(mustKey(t, "ctrl-j")); !ok || got != "jump" {
		t.Errorf("hotkey lost: %q, %v", got, ok)
	}
	if len(b.Troubles) == 0 {
		t.Error("clash not reported")
	}
	// Rebinding the action frees its old key for a hotkey.
	b = NewBindings(CommonCatalog(), []Setting{{ActionDown, []string{"n"}}}, []Hotkey{{"jump", "j"}})
	if got, ok := b.Hotkey(mustKey(t, "j")); !ok || got != "jump" {
		t.Errorf("freed key not available: %q, %v", got, ok)
	}
	// A user command with the action's name may take its key.
	b = NewBindings(RptTUICatalog(), nil, []Hotkey{{"edit", "e"}})
	if got, ok := b.Hotkey(mustKey(t, "e")); !ok || got != "edit" {
		t.Errorf("edit replacement lost e: %q, %v", got, ok)
	}
}

func TestToggleBytes(t *testing.T) {
	b := NewBindings(RptTUICatalog(), nil, nil)
	if got := b.Keys(ActionToggleTakeover); len(got) != 1 || got[0].String() != "ctrl-t" {
		t.Fatalf("takeover keys: %v", got)
	}
	if b, ok := b.Keys(ActionToggleTakeover)[0].Byte(); !ok || b != 0x14 {
		t.Errorf("takeover byte = %d, %v", b, ok)
	}
	if !strings.Contains(NewBindings(CommonCatalog(), nil, nil).Written(ActionPalette), "ctrl-p") {
		t.Error("palette defaults missing")
	}
}
