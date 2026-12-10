package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/astr4liteEx/chainkit/term"
)

// FieldKind is how a form field takes a value.
type FieldKind uint8

const (
	FieldText FieldKind = iota
	FieldFile
	FieldChoice
	FieldFlag
	FieldScope
)

// Field is one value a form asks for. Choice lists its options; Flag is yes
// or no; File and Scope also accept ctrl-f for a picker.
type Field struct {
	Name     string
	Label    string
	Kind     FieldKind
	Options  []string
	Default  string
	Required bool
}

// Outcome is what a key in a form asks the caller to do.
type Outcome uint8

const (
	OutcomeStay Outcome = iota
	OutcomeBack
	OutcomeRun
	OutcomePick
)

// KeyValue is one form value as an environment variable.
type KeyValue struct {
	Name  string
	Value string
}

// Form is one value per field, with the cursor on one of them.
type Form struct {
	Fields []Field
	values []string
	field  int
	Err    string
}

// NewForm starts each field at its default. A flag without one starts at no.
func NewForm(fields []Field) *Form {
	f := &Form{Fields: append([]Field(nil), fields...)}
	f.values = make([]string, len(fields))
	for i, field := range fields {
		switch {
		case field.Default != "":
			f.values[i] = field.Default
		case field.Kind == FieldFlag:
			f.values[i] = "no"
		}
	}
	return f
}

// Field returns the field with the cursor.
func (f *Form) Field() int { return f.field }

// Value returns one field's current value.
func (f *Form) Value(i int) string {
	if i < 0 || i >= len(f.values) {
		return ""
	}
	return f.values[i]
}

// Values returns all values in field order.
func (f *Form) Values() []string { return append([]string(nil), f.values...) }

// SetValue changes one field's value, as a remembered value or a test does.
func (f *Form) SetValue(i int, value string) {
	if i >= 0 && i < len(f.values) {
		f.values[i] = value
	}
}

// Name returns a field's name, falling back to its label.
func (f *Form) Name(i int) string {
	if i < 0 || i >= len(f.Fields) {
		return ""
	}
	if f.Fields[i].Name != "" {
		return f.Fields[i].Name
	}
	return f.Fields[i].Label
}

// Update handles one key. Any key but enter clears the last error.
func (f *Form) Update(msg tea.KeyPressMsg) Outcome {
	if len(f.Fields) == 0 {
		if msg.Code == tea.KeyEnter {
			return OutcomeRun
		}
		if msg.Code == tea.KeyEsc {
			return OutcomeBack
		}
		return OutcomeStay
	}
	if msg.Code != tea.KeyEnter {
		f.Err = ""
	}
	ctrl := msg.Mod&tea.ModCtrl != 0
	n := len(f.Fields)
	field := f.Fields[f.field]
	if msg.Code == tea.KeyTab && msg.Mod&tea.ModShift != 0 {
		f.field = (f.field + n - 1) % n
		return OutcomeStay
	}
	switch msg.Code {
	case tea.KeyEsc:
		return OutcomeBack
	case tea.KeyEnter:
		return f.submit()
	case tea.KeyTab, tea.KeyDown:
		f.field = (f.field + 1) % n
	case tea.KeyUp:
		f.field = (f.field + n - 1) % n
	case tea.KeyBackspace:
		if takesTyping(field.Kind) {
			r := []rune(f.values[f.field])
			if len(r) > 0 {
				f.values[f.field] = string(r[:len(r)-1])
			}
		}
	case tea.KeyLeft:
		if field.Kind == FieldChoice {
			f.cycle(-1)
		}
	case tea.KeyRight:
		if field.Kind == FieldChoice {
			f.cycle(1)
		}
	default:
		switch {
		case ctrl && msg.Code == 'f' && (field.Kind == FieldFile || field.Kind == FieldScope):
			return OutcomePick
		case ctrl && msg.Code == 'u':
			if takesTyping(field.Kind) {
				f.values[f.field] = ""
			}
		case field.Kind == FieldFlag && msg.Code == tea.KeySpace:
			if f.values[f.field] == "yes" {
				f.values[f.field] = "no"
			} else {
				f.values[f.field] = "yes"
			}
		case takesTyping(field.Kind) && !ctrl && msg.Mod&tea.ModAlt == 0 && msg.Text != "":
			f.values[f.field] += msg.Text
		}
	}
	return OutcomeStay
}

// UpdateKey is Update for an already parsed key.
func (f *Form) UpdateKey(k Key) Outcome {
	return f.Update(tea.KeyPressMsg{Code: k.Code, Text: k.Text, Mod: mods(k)})
}

func mods(k Key) tea.KeyMod {
	var m tea.KeyMod
	if k.Ctrl {
		m |= tea.ModCtrl
	}
	if k.Alt {
		m |= tea.ModAlt
	}
	if k.Shift {
		m |= tea.ModShift
	}
	return m
}

func takesTyping(kind FieldKind) bool {
	return kind == FieldText || kind == FieldFile || kind == FieldScope
}

func (f *Form) cycle(delta int) {
	options := f.Fields[f.field].Options
	if len(options) == 0 {
		return
	}
	at := -1
	for i, o := range options {
		if o == f.values[f.field] {
			at = i
			break
		}
	}
	switch {
	case at < 0 && delta > 0:
		at = 0
	case at < 0:
		at = len(options) - 1
	default:
		at = (at + delta + len(options)) % len(options)
	}
	f.values[f.field] = options[at]
}

func (f *Form) submit() Outcome {
	for i, field := range f.Fields {
		if field.Required && f.values[i] == "" {
			f.field = i
			f.Err = fmt.Sprintf("%s is required", f.Name(i))
			return OutcomeStay
		}
	}
	return OutcomeRun
}

// Paste appends text to the current field when it takes typing. A pasted
// line break becomes a space and never submits the form.
func (f *Form) Paste(text string) {
	if len(f.Fields) == 0 || !takesTyping(f.Fields[f.field].Kind) {
		return
	}
	f.Err = ""
	text = strings.ReplaceAll(text, "\r\n", " ")
	text = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(text)
	f.values[f.field] += text
}

// Env returns the values as environment variables; an empty optional value is
// still set, as report-tui does.
func (f *Form) Env() []KeyValue {
	out := make([]KeyValue, len(f.Fields))
	for i := range f.Fields {
		out[i] = KeyValue{Name: f.Name(i), Value: f.values[i]}
	}
	return out
}

// Label names the run: the name, then each value given as NAME=value.
func (f *Form) Label(name string) string {
	for i := range f.Fields {
		if f.values[i] != "" {
			name += " " + f.Name(i) + "=" + f.values[i]
		}
	}
	return name
}

// View draws the form at width cells. The focused field has a › marker, and
// an error is drawn below it.
func (f *Form) View(t Theme, width int) string {
	var b strings.Builder
	for i, field := range f.Fields {
		marker := "  "
		if i == f.field {
			marker = "› "
		}
		label := term.CleanLine(f.LabelAt(i)) + ":"
		value := term.CleanLine(f.values[i])
		if field.Kind == FieldFlag && value == "" {
			value = "no"
		}
		line := marker + label + " " + value
		if i == f.field {
			line = t.Paint(TokenAccent, marker) + t.Faint(label) + " " + value
		} else {
			line = marker + t.Faint(label) + " " + value
		}
		b.WriteString(cutStyled(line, width) + "\n")
	}
	if f.Err != "" {
		b.WriteString(cutStyled(t.Paint(TokenErr, term.CleanLine(f.Err)), width) + "\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

// Label returns a field's display label.
func (f *Form) LabelAt(i int) string {
	if i < 0 || i >= len(f.Fields) {
		return ""
	}
	if f.Fields[i].Label != "" {
		return f.Fields[i].Label
	}
	return f.Fields[i].Name
}
