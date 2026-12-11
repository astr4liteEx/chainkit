package tui

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
)

// Panel is a place keys can be scoped to. An application names its own
// panels; the shared package defines no application's names.
type Panel string

// Key is one key as the notation writes it: g, G, enter, ctrl-n. Text holds a
// printable key exactly as typed, so case is preserved.
type Key struct {
	Text  string
	Code  rune
	Ctrl  bool
	Alt   bool
	Shift bool
}

var namedKeys = map[string]rune{
	"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab,
	"space": tea.KeySpace, "backspace": tea.KeyBackspace,
	"up": tea.KeyUp, "down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight,
	"home": tea.KeyHome, "end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdn": tea.KeyPgDown,
}

var keyNames = func() map[rune]string {
	m := map[rune]string{}
	for name, code := range namedKeys {
		m[code] = name
	}
	return m
}()

// ParseKey reads the notation shared by keys: and hotkeys.
func ParseKey(s string) (Key, error) {
	bad := func(why string) (Key, error) { return Key{}, fmt.Errorf("`%s`: %s", s, why) }
	if s == "" {
		return bad("no key")
	}
	rest := s
	var ctrl, alt bool
	for {
		switch {
		case strings.HasPrefix(rest, "ctrl-") && len(rest) > len("ctrl-"):
			ctrl = true
			rest = rest[len("ctrl-"):]
		case strings.HasPrefix(rest, "alt-") && len(rest) > len("alt-"):
			alt = true
			rest = rest[len("alt-"):]
		default:
			goto done
		}
	}
done:
	if rest == "" {
		return bad("no key after the modifier")
	}
	if rest == "shift-tab" {
		return Key{Code: tea.KeyTab, Shift: true}, nil
	}
	if code, ok := namedKeys[rest]; ok {
		k := Key{Code: code, Ctrl: ctrl, Alt: alt}
		if code == tea.KeySpace {
			k.Text = " "
		}
		return k, nil
	}
	if strings.HasPrefix(rest, "f") && len(rest) > 1 {
		var n int
		if _, err := fmt.Sscanf(rest[1:], "%d", &n); err == nil && n >= 1 && n <= 12 && fmt.Sprintf("f%d", n) == rest {
			return Key{Code: tea.KeyF1 + rune(n-1), Ctrl: ctrl, Alt: alt}, nil
		}
	}
	if r, size := utf8.DecodeRuneInString(rest); size == len(rest) && r != utf8.RuneError {
		return Key{Text: string(r), Code: r, Ctrl: ctrl, Alt: alt}, nil
	}
	if strings.HasSuffix(rest, "-") {
		return bad("no key after the modifier")
	}
	if i := strings.IndexByte(rest, '-'); i > 0 {
		return bad(fmt.Sprintf("`%s` is not a modifier (ctrl, alt)", rest[:i]))
	}
	return bad(fmt.Sprintf("`%s` is not a key", rest))
}

// KeyFrom converts a Bubble Tea key press to the notation's key. Shift folds
// into the character, except for tab, which has its own name.
func KeyFrom(msg tea.KeyPressMsg) Key {
	k := Key{Code: msg.Code, Text: msg.Text, Ctrl: msg.Mod&tea.ModCtrl != 0, Alt: msg.Mod&tea.ModAlt != 0}
	if msg.Code == tea.KeyTab && msg.Mod&tea.ModShift != 0 {
		k.Shift = true
	}
	if k.Ctrl && k.Code >= 0x1c && k.Code <= 0x1f {
		k.Code = []rune{'\\', ']', '^', '_'}[k.Code-0x1c]
		k.Text = string(k.Code)
	}
	if k.Text == "" && k.Code >= 0x20 && k.Code < 0x7f {
		k.Text = string(k.Code)
	}
	// A shifted letter may arrive with Code 'a' and Text "A"; the notation
	// names the character, so the text is the code too.
	if r := []rune(k.Text); len(r) == 1 {
		k.Code = r[0]
	}
	return k
}

// String writes the key in the same notation.
func (k Key) String() string {
	var b strings.Builder
	if k.Ctrl {
		b.WriteString("ctrl-")
	}
	if k.Alt {
		b.WriteString("alt-")
	}
	switch {
	case k.Shift && k.Code == tea.KeyTab:
		b.WriteString("shift-tab")
	case k.Code == tea.KeySpace || k.Text == " ":
		b.WriteString("space")
	default:
		if name, ok := keyNames[k.Code]; ok {
			b.WriteString(name)
		} else if k.Code >= tea.KeyF1 && k.Code <= tea.KeyF12 {
			fmt.Fprintf(&b, "f%d", k.Code-tea.KeyF1+1)
		} else if k.Text != "" {
			b.WriteString(k.Text)
		} else {
			b.WriteRune(k.Code)
		}
	}
	return b.String()
}

// Byte returns the one byte a terminal sends for this key, when it is one
// byte: a plain ASCII character, or ctrl with a letter, space or @[\]^_.
func (k Key) Byte() (byte, bool) {
	if k.Alt {
		return 0, false
	}
	text := k.Text
	if text == "" && k.Code == tea.KeySpace {
		text = " "
	}
	if len(text) != 1 || text[0] >= utf8.RuneSelf {
		return 0, false
	}
	c := text[0]
	if !k.Ctrl {
		if c >= 0x20 && c < 0x7f {
			return c, true
		}
		return 0, false
	}
	switch {
	case c == ' ' || c == '@':
		return 0, true
	case c >= 'a' && c <= 'z':
		return c - 'a' + 1, true
	case strings.ContainsRune(`[\]^_`, rune(c)):
		return c - '@', true
	}
	return 0, false
}

// Scope is where an action's keys work.
type Scope struct {
	global, run, anyPanel bool
	panels                []Panel
}

// GlobalScope matches in every panel.
func GlobalScope() Scope { return Scope{global: true} }

// RunScope matches only while a run holds the keys.
func RunScope() Scope { return Scope{run: true} }

// ListScope matches in every list panel. An application need not name its
// panels for the shared list actions.
func ListScope() Scope { return Scope{anyPanel: true} }

// PanelsScope matches only in the named panels.
func PanelsScope(panels ...Panel) Scope { return Scope{panels: append([]Panel(nil), panels...)} }

// Overlaps reports whether one key could mean both actions.
func (s Scope) Overlaps(o Scope) bool {
	if s.run || o.run {
		return s.run && o.run
	}
	if s.global || o.global {
		return true
	}
	if s.anyPanel || o.anyPanel {
		return true
	}
	for _, a := range s.panels {
		for _, b := range o.panels {
			if a == b {
				return true
			}
		}
	}
	return false
}

// Label names the scope in help and key troubles.
func (s Scope) Label() string {
	switch {
	case s.global:
		return "global"
	case s.run:
		return "run"
	case s.anyPanel:
		return "lists"
	case len(s.panels) == 1:
		return string(s.panels[0])
	default:
		names := make([]string, len(s.panels))
		for i, p := range s.panels {
			names[i] = string(p)
		}
		return strings.Join(names, ", ")
	}
}

// Action is the name keys: and the palette use.
type Action string

// The shared action names. An application adds its own names of this type.
const (
	ActionPalette   Action = "palette"
	ActionQuit      Action = "quit"
	ActionHelp      Action = "help"
	ActionFocusNext Action = "focus_next"
	ActionFocusPrev Action = "focus_prev"
	ActionDown      Action = "down"
	ActionUp        Action = "up"
	ActionTop       Action = "top"
	ActionBottom    Action = "bottom"
	ActionOpen      Action = "open"
	ActionBack      Action = "back"
	ActionCopy      Action = "copy"
	ActionCopyRef   Action = "copy_ref"
)

// Definition is one named action: its defaults and where they work.
type Definition struct {
	Action   Action
	Summary  string
	Scope    Scope
	Defaults []string
	Works    bool
	// OneByte requires each key to be one terminal byte. An application uses
	// it for an action whose key is handed to a terminal, not for the palette.
	OneByte bool
}

// Catalog is a set of actions in the order help lists them.
type Catalog []Definition

// CommonCatalog holds the generic actions a TUI starts from. An application
// adds its own actions to this list.
func CommonCatalog() Catalog {
	return Catalog{
		{ActionPalette, "Open the command palette", GlobalScope(), []string{"/", "ctrl-p"}, true, false},
		{ActionQuit, "Quit", GlobalScope(), []string{"q", "ctrl-c"}, true, false},
		{ActionHelp, "List the keys", GlobalScope(), []string{"?"}, true, false},
		{ActionFocusNext, "Focus the next panel", GlobalScope(), []string{"tab"}, true, false},
		{ActionFocusPrev, "Focus the previous panel", GlobalScope(), []string{"shift-tab"}, true, false},
		{ActionDown, "Move down", ListScope(), []string{"j", "down"}, true, false},
		{ActionUp, "Move up", ListScope(), []string{"k", "up"}, true, false},
		{ActionTop, "Go to the top", ListScope(), []string{"g"}, true, false},
		{ActionBottom, "Go to the bottom", ListScope(), []string{"G"}, true, false},
		{ActionOpen, "Expand the item", ListScope(), []string{"enter"}, true, false},
		{ActionBack, "Leave the expanded item", ListScope(), []string{"esc"}, true, false},
		{ActionCopy, "Copy the selected item's text", ListScope(), []string{"y"}, true, false},
		{ActionCopyRef, "Copy the selected item's ID or path", ListScope(), []string{"Y"}, true, false},
	}
}

// Setting rebinds one action. An empty Keys unbinds it.
type Setting struct {
	Action Action
	Keys   []string
}

// Hotkey is a chain's or command's key, checked after the actions.
type Hotkey struct {
	Name string
	Key  string
}

// TroubleKind says what is wrong with a binding.
type TroubleKind uint8

const (
	TroubleClash TroubleKind = iota
	TroubleBadKey
	TroubleNotOneByte
	TroubleUnknownAction
	TroubleIncluded
)

// Trouble is a binding that could not be kept as written.
type Trouble struct {
	Kind       TroubleKind
	Action     Action
	Other      Action
	Chain      string
	OtherChain string
	Key        Key
	Written    string
	Why        string
	File       string
}

// Reason describes a trouble without its owner.
func (t Trouble) Reason() string {
	switch t.Kind {
	case TroubleClash:
		return "key " + t.Key.String() + " is taken by " + t.holder()
	case TroubleBadKey:
		return t.Why
	case TroubleNotOneByte:
		return t.Key.String() + " is not one byte (use a character or a ctrl- key)"
	case TroubleUnknownAction:
		return "unknown action `" + string(t.Action) + "`"
	}
	return ""
}

func (t Trouble) holder() string {
	if t.Other != "" {
		return string(t.Other)
	}
	return t.OtherChain
}

// String is the toast or key-guide line.
func (t Trouble) String() string {
	if t.Kind == TroubleIncluded {
		return fmt.Sprintf("%s: %s (rebind it with a command of the same name)", t.File, t.Reason())
	}
	at := "keys"
	if t.Action != "" {
		at = "keys: " + string(t.Action)
	}
	if t.Chain != "" {
		at = "chain " + t.Chain
	}
	s := at + ": " + t.Reason()
	switch t.Kind {
	case TroubleClash, TroubleBadKey:
		if t.Action != "" {
			return s + "; " + string(t.Action) + " keeps its default"
		}
		if t.Chain != "" {
			return s + "; loaded without its hotkey"
		}
	case TroubleNotOneByte:
		return s
	}
	return s
}

// Binding is one action with the keys that survived.
type Binding struct {
	Action Action
	Keys   []Key
}

// HotkeyBinding is a named hotkey that survived.
type HotkeyBinding struct {
	Name string
	Key  Key
}

// Bindings is the live key map.
type Bindings struct {
	catalog  Catalog
	keys     map[Action][]Key
	changed  map[Action]bool
	hotkeys  []HotkeyBinding
	Troubles []Trouble
}

// NewBindings builds the defaults, applies settings, then hotkeys, finding
// clashes. Defaults never clash.
func NewBindings(catalog Catalog, settings []Setting, hotkeys []Hotkey) *Bindings {
	b := &Bindings{catalog: catalog, keys: map[Action][]Key{}, changed: map[Action]bool{}}
	for _, d := range catalog {
		if _, exists := b.keys[d.Action]; exists {
			continue
		}
		var keys []Key
		for _, s := range d.Defaults {
			k, err := ParseKey(s)
			if err != nil {
				panic("tui: bad default key: " + err.Error())
			}
			keys = append(keys, k)
		}
		b.keys[d.Action] = keys
	}
	for _, s := range settings {
		d, ok := b.definition(s.Action)
		if !ok {
			b.Troubles = append(b.Troubles, Trouble{Kind: TroubleUnknownAction, Action: s.Action})
			continue
		}
		var keys []Key
		bad := false
		for _, written := range s.Keys {
			k, err := ParseKey(written)
			if err != nil {
				b.Troubles = append(b.Troubles, Trouble{Kind: TroubleBadKey, Action: s.Action, Written: written, Why: err.Error()})
				bad = true
				break
			}
			if d.OneByte {
				if _, ok := k.Byte(); !ok {
					b.Troubles = append(b.Troubles, Trouble{Kind: TroubleNotOneByte, Action: s.Action, Key: k})
					bad = true
					break
				}
			}
			keys = append(keys, k)
		}
		if bad {
			continue
		}
		b.keys[s.Action] = keys
		b.changed[s.Action] = true
	}
	for {
		clash, a, other, ok := b.firstClash()
		if !ok {
			break
		}
		losers := []Action{}
		if b.changed[a] {
			losers = append(losers, a)
		}
		if b.changed[other] {
			losers = append(losers, other)
		}
		for _, loser := range losers {
			b.revert(loser)
			b.Troubles = append(b.Troubles, Trouble{Kind: TroubleClash, Action: loser, Other: otherAction(loser, a, other), Key: clash})
		}
		if len(losers) == 0 {
			break
		}
	}
	for {
		var next []HotkeyBinding
		var troubles []Trouble
		restart := false
		for _, h := range hotkeys {
			k, err := ParseKey(h.Key)
			if err != nil {
				troubles = append(troubles, Trouble{Kind: TroubleBadKey, Chain: h.Name, Written: h.Key, Why: err.Error()})
				continue
			}
			if a, ok := b.changedActionOn(k, h.Name); ok {
				b.revert(a)
				troubles = append(troubles, Trouble{Kind: TroubleClash, Action: a, Chain: h.Name, Key: k})
				restart = true
				break
			}
			if other, ok := b.actionOn(k, h.Name); ok {
				troubles = append(troubles, Trouble{Kind: TroubleClash, Chain: h.Name, Other: other, Key: k})
				continue
			}
			taken := false
			for _, prev := range next {
				if prev.Key == k {
					troubles = append(troubles, Trouble{Kind: TroubleClash, Chain: h.Name, OtherChain: prev.Name, Key: k})
					taken = true
					break
				}
			}
			if !taken {
				next = append(next, HotkeyBinding{Name: h.Name, Key: k})
			}
		}
		if restart {
			b.Troubles = append(b.Troubles, troubles...)
			continue
		}
		b.hotkeys = next
		b.Troubles = append(b.Troubles, troubles...)
		break
	}
	return b
}

func otherAction(loser, a, other Action) Action {
	if loser == a {
		return other
	}
	return a
}

func (b *Bindings) definition(a Action) (Definition, bool) {
	for _, d := range b.catalog {
		if d.Action == a {
			return d, true
		}
	}
	return Definition{}, false
}

func (b *Bindings) firstClash() (Key, Action, Action, bool) {
	for i, a := range b.catalog {
		for _, other := range b.catalog[i+1:] {
			if !a.Scope.Overlaps(other.Scope) {
				continue
			}
			for _, k := range b.keys[a.Action] {
				if containsKey(b.keys[other.Action], k) {
					return k, a.Action, other.Action, true
				}
			}
		}
	}
	return Key{}, "", "", false
}

func (b *Bindings) changedActionOn(k Key, own string) (Action, bool) {
	for _, d := range b.catalog {
		if string(d.Action) == own || !b.changed[d.Action] || !d.Scope.Overlaps(GlobalScope()) {
			continue
		}
		if containsKey(b.keys[d.Action], k) {
			return d.Action, true
		}
	}
	return "", false
}

func (b *Bindings) actionOn(k Key, own string) (Action, bool) {
	for _, d := range b.catalog {
		if string(d.Action) == own || !d.Scope.Overlaps(GlobalScope()) {
			continue
		}
		if containsKey(b.keys[d.Action], k) {
			return d.Action, true
		}
	}
	return "", false
}

func (b *Bindings) revert(a Action) {
	d, ok := b.definition(a)
	if !ok {
		return
	}
	var keys []Key
	for _, s := range d.Defaults {
		k, _ := ParseKey(s)
		keys = append(keys, k)
	}
	b.keys[a] = keys
	delete(b.changed, a)
}

func containsKey(keys []Key, k Key) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}

// Action returns the action a key does with panel focused.
func (b *Bindings) Action(k Key, panel Panel) (Action, bool) {
	for _, d := range b.catalog {
		if !scopeMatches(d.Scope, panel) {
			continue
		}
		if containsKey(b.keys[d.Action], k) {
			return d.Action, true
		}
	}
	return "", false
}

// ActionMsg is Action for a Bubble Tea key press.
func (b *Bindings) ActionMsg(msg tea.KeyPressMsg, panel Panel) (Action, bool) {
	return b.Action(KeyFrom(msg), panel)
}

func scopeMatches(s Scope, panel Panel) bool {
	if s.run {
		return false
	}
	if s.global || s.anyPanel {
		return true
	}
	for _, p := range s.panels {
		if p == panel {
			return true
		}
	}
	return false
}

// RunAction returns the action a key does while a run has the keys.
func (b *Bindings) RunAction(k Key) (Action, bool) {
	for _, d := range b.catalog {
		if d.Scope.run && containsKey(b.keys[d.Action], k) {
			return d.Action, true
		}
	}
	return "", false
}

// Hotkey returns the hotkey a key fires.
func (b *Bindings) Hotkey(k Key) (string, bool) {
	for _, h := range b.hotkeys {
		if h.Key == k {
			return h.Name, true
		}
	}
	return "", false
}

// Keys returns an action's live keys.
func (b *Bindings) Keys(a Action) []Key { return b.keys[a] }

// Changed reports whether keys: rebound this action.
func (b *Bindings) Changed(a Action) bool { return b.changed[a] }

// Written writes an action's keys in notation, joined with commas.
func (b *Bindings) Written(a Action) string {
	keys := b.keys[a]
	names := make([]string, len(keys))
	for i, k := range keys {
		names[i] = k.String()
	}
	return strings.Join(names, ", ")
}

// Hotkeys returns the surviving hotkeys.
func (b *Bindings) Hotkeys() []HotkeyBinding { return append([]HotkeyBinding(nil), b.hotkeys...) }
