package tui

import (
	"sort"
	"strings"

	"github.com/astr4liteEx/chainkit/term"
)

// Kind groups palette entries. An application can define its own; the four
// report-tui kinds are here with their tags and group headings.
type Kind struct {
	Tag   string
	Group string
}

var (
	ChainKind     = Kind{Tag: "chain", Group: "chains"}
	PluginKind    = Kind{Tag: "plugin", Group: "plugins"}
	RptKind       = Kind{Tag: "report", Group: "report"}
	TUIActionKind = Kind{Tag: "tui", Group: "TUI actions"}
)

// DefaultKinds is report-tui's group order.
func DefaultKinds() []Kind { return []Kind{ChainKind, PluginKind, RptKind, TUIActionKind} }

// Entry is one command in the palette.
type Entry struct {
	Kind     Kind
	Name     string
	Summary  string
	IO       string
	Key      string
	Disabled string
	Args     string
	Builtin  bool
	// Fold names a group of entries shown as one row, such as report's
	// "finding set" and "finding add" under "finding". Empty means no fold.
	Fold string
}

// ID names the entry in history and recents: "plugin parse-nuclei".
func (e Entry) ID() string { return e.Kind.Tag + " " + e.Name }

// Action is the part after a command's name, for a folded report noun.
func (e Entry) Action() string {
	if _, a, ok := strings.Cut(e.Name, " "); ok {
		return a
	}
	return e.Name
}

// Row is one line of the palette list.
type Row struct {
	Header  string
	Loading bool
	// Entry, Fold and Member hold an index into the palette's entries. Fold
	// is the index of the folded group's first entry; Member is an action
	// under an open fold.
	Entry, Fold, Member int
	Kind                RowKind
}

// RowKind is the kind of a Row.
type RowKind uint8

const (
	RowHeader RowKind = iota
	RowLoading
	RowEntry
	RowFold
	RowMember
)

// Index returns the entry a selectable row runs.
func (r Row) Index() (int, bool) {
	switch r.Kind {
	case RowEntry:
		return r.Entry, true
	case RowFold:
		return r.Fold, true
	case RowMember:
		return r.Member, true
	}
	return 0, false
}

// Selectable reports whether the highlight may rest on the row.
func (r Row) Selectable() bool { return r.Kind == RowEntry || r.Kind == RowFold || r.Kind == RowMember }

// Order builds the palette's rows. With an empty query it shows recents, then
// each kind in order; an report command with several actions is one fold row,
// with its actions under it when its name is in open. A typed query shows the
// matching entries, unfolded, ranked by name, letters in order, summary and
// kind. Ties go to the most recent, then to kind order and input order.
func Order(entries []Entry, query string, recent []string, loading bool, open []string, kinds []Kind) []Row {
	if kinds == nil {
		kinds = kindsIn(entries)
	}
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return grouped(entries, recent, loading, open, kinds, false)
	}
	recency := func(e Entry) int {
		for i, id := range recent {
			if id == e.ID() {
				return i
			}
		}
		return len(recent) + len(entries) + 1
	}
	kindAt := func(k Kind) int {
		for i, x := range kinds {
			if x == k {
				return i
			}
		}
		return len(kinds)
	}
	type ranked struct {
		tier int
		rec  int
		kind int
		at   int
	}
	var found []ranked
	for i, e := range entries {
		if t, ok := rank(e, q); ok {
			found = append(found, ranked{t, recency(e), kindAt(e.Kind), i})
		}
	}
	sort.SliceStable(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.rec != b.rec {
			return a.rec < b.rec
		}
		if a.kind != b.kind {
			return a.kind < b.kind
		}
		return a.at < b.at
	})
	rows := make([]Row, 0, len(found)+1)
	for _, f := range found {
		rows = append(rows, Row{Kind: RowEntry, Entry: f.at})
	}
	if loading {
		rows = append(rows, Row{Kind: RowLoading})
	}
	return rows
}

func kindsIn(entries []Entry) []Kind {
	var kinds []Kind
	seen := map[Kind]bool{}
	for _, e := range entries {
		if !seen[e.Kind] {
			seen[e.Kind] = true
			kinds = append(kinds, e.Kind)
		}
	}
	return kinds
}

// grouped is the empty-query order. A recent entry leaves its group unless
// keepRecent is set; a folded command always stays.
func grouped(entries []Entry, recent []string, loading bool, open []string, kinds []Kind, keepRecent bool) []Row {
	rows := []Row{}
	used := map[int]bool{}
	var recentRows []Row
	for _, id := range recent {
		for i, e := range entries {
			if e.ID() == id && !used[i] {
				used[i] = true
				recentRows = append(recentRows, Row{Kind: RowEntry, Entry: i})
				break
			}
		}
	}
	if len(recentRows) > 0 {
		rows = append(rows, Row{Kind: RowHeader, Header: "recent"})
		rows = append(rows, recentRows...)
	}
	folded := func(name string) bool {
		if name == "" {
			return false
		}
		n := 0
		for _, e := range entries {
			if e.Fold == name {
				n++
			}
		}
		return n > 1
	}
	for _, kind := range kinds {
		var members []Row
		folds := map[string]int{}
		for i, e := range entries {
			if e.Kind != kind {
				continue
			}
			if e.Fold != "" && folded(e.Fold) {
				if _, done := folds[e.Fold]; !done {
					folds[e.Fold] = i
					members = append(members, Row{Kind: RowFold, Fold: i})
					for _, o := range open {
						if o != e.Fold {
							continue
						}
						for j, a := range entries {
							if a.Kind == kind && a.Fold == e.Fold {
								members = append(members, Row{Kind: RowMember, Member: j})
							}
						}
						break
					}
				}
				continue
			}
			if used[i] && !keepRecent {
				continue
			}
			members = append(members, Row{Kind: RowEntry, Entry: i})
		}
		loadingHere := loading && kind == PluginKind
		if len(members) == 0 && !loadingHere {
			continue
		}
		rows = append(rows, Row{Kind: RowHeader, Header: kind.Group})
		rows = append(rows, members...)
		if loadingHere {
			rows = append(rows, Row{Kind: RowLoading})
		}
	}
	return rows
}

// rank is the match quality, lower is better; ok is false when it misses.
func rank(e Entry, q string) (int, bool) {
	name := strings.ToLower(e.Name)
	switch {
	case strings.Contains(name, q):
		return 1, true
	case inOrder(name, q):
		return 2, true
	case strings.Contains(strings.ToLower(e.Summary), q):
		return 3, true
	case strings.HasPrefix(strings.ToLower(e.Kind.Tag), q):
		return 4, true
	}
	return 0, false
}

func inOrder(s, q string) bool {
	at := 0
	for _, want := range q {
		found := false
		for at < len(s) {
			r := rune(s[at])
			at++
			if r == want {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// ArgLine is the free-text argument line a plugin or command opens. Text
// starts empty; Hint holds the usage left after the command name.
type ArgLine struct {
	Entry  Entry
	Prefix string
	Text   string
	Hint   string
}

// NewArgLine starts an empty line. Prefix is the program name, "report" for
// report-tui and "assetlist" for the asset list TUI.
func NewArgLine(entry Entry, prefix string) *ArgLine {
	usage := strings.TrimSpace(entry.Args)
	rest := usage
	full := prefix + " " + entry.Name
	if strings.HasPrefix(usage, full) {
		rest = strings.TrimSpace(strings.TrimPrefix(usage, full))
	}
	return &ArgLine{Entry: entry, Prefix: prefix, Hint: rest}
}

// Command is the line to run.
func (a *ArgLine) Command() string {
	line := strings.TrimSpace(a.Prefix + " " + a.Entry.Name + " " + a.Text)
	return line
}

// Palette is the open command palette's state. Entries, the query, the
// highlighted row, open folds and an argument line are kept here; running the
// chosen command belongs to the application.
type Palette struct {
	Entries []Entry
	Kinds   []Kind
	Query   string
	Sel     int
	Recent  []string
	Open    []string
	Loading bool
	Args    *ArgLine
	Prefix  string
	Err     string
	// RecentInGroups lists a recent entry in its group as well as under
	// "recent" while the query is empty, as report-tui's palette always has.
	RecentInGroups bool
}

// Rows returns the current rows. View, Selected, Move and ToggleFold all use
// them, so the highlight drawn is the entry that runs.
func (p *Palette) Rows() []Row {
	if p.RecentInGroups && strings.TrimSpace(p.Query) == "" {
		kinds := p.Kinds
		if kinds == nil {
			kinds = kindsIn(p.Entries)
		}
		return grouped(p.Entries, p.Recent, p.Loading, p.Open, kinds, true)
	}
	return Order(p.Entries, p.Query, p.Recent, p.Loading, p.Open, p.Kinds)
}

// Selected returns the highlighted entry.
func (p *Palette) Selected() (Entry, bool) {
	rows := p.Rows()
	at := 0
	for _, row := range rows {
		if !row.Selectable() {
			continue
		}
		if at == p.Sel {
			i, ok := row.Index()
			if !ok || i < 0 || i >= len(p.Entries) {
				return Entry{}, false
			}
			return p.Entries[i], true
		}
		at++
	}
	return Entry{}, false
}

// Move moves the highlight among selectable rows.
func (p *Palette) Move(delta int) {
	rows := p.Rows()
	var selectable []int
	for i, row := range rows {
		if row.Selectable() {
			selectable = append(selectable, i)
		}
	}
	if len(selectable) == 0 {
		p.Sel = 0
		return
	}
	// Sel counts selectable rows; rows with headers don't take part.
	p.Sel = min(max(p.Sel+delta, 0), len(selectable)-1)
}

// Type appends to the query and resets the highlight.
func (p *Palette) Type(text string) {
	p.Query += text
	p.Sel = 0
	p.Open = nil
}

// Backspace removes the query's last rune.
func (p *Palette) Backspace() {
	r := []rune(p.Query)
	if len(r) > 0 {
		p.Query = string(r[:len(r)-1])
	}
	p.Sel = 0
	p.Open = nil
}

// ToggleFold opens or closes the highlighted fold. It reports whether the
// highlighted row was a fold.
func (p *Palette) ToggleFold() bool {
	rows := p.Rows()
	at := 0
	for _, row := range rows {
		if !row.Selectable() {
			continue
		}
		if at == p.Sel {
			if row.Kind != RowFold {
				return false
			}
			i, _ := row.Index()
			name := p.Entries[i].Fold
			for j, open := range p.Open {
				if open == name {
					p.Open = append(p.Open[:j], p.Open[j+1:]...)
					return true
				}
			}
			p.Open = append(p.Open, name)
			return true
		}
		at++
	}
	return false
}

// Choose opens an argument line when the selected entry takes one. It returns
// the entry and true when the caller should run it at once.
func (p *Palette) Choose() (Entry, bool) {
	e, ok := p.Selected()
	if !ok || e.Disabled != "" {
		return Entry{}, false
	}
	// A folded command with actions runs nothing itself; its actions do.
	if e.Fold != "" && p.folded(e.Fold) {
		return Entry{}, false
	}
	if strings.TrimSpace(e.Args) != "" {
		p.Args = NewArgLine(e, p.Prefix)
		return e, false
	}
	return e, true
}

func (p *Palette) folded(name string) bool {
	n := 0
	for _, e := range p.Entries {
		if e.Fold == name {
			n++
		}
	}
	return n > 1
}

// PaletteSpacingRows is the smallest View height that keeps the palette's
// blank rows: one under the query line and one before every group heading
// after the first, so no heading touches the query or the group above it. A
// shorter palette, on a short terminal, drops them before it gives up a
// command row; headings stay. A zero height draws every row and keeps them.
const PaletteSpacingRows = 12

// paletteLine is one drawn row of the palette's list.
type paletteLine struct {
	text  string
	blank bool // a separator; never highlighted
}

// View draws the palette's query line, rows and argument line at width and
// height cells. A zero height draws every row. Blank separators and headings
// are drawn rows only: the highlight, Move and Selected count entries alone.
func (p *Palette) View(t Theme, width, height int) string {
	var lines []string
	query := term.CleanLine(p.Query)
	if query == "" {
		lines = append(lines, t.Faint("type to filter")+"  "+t.Accent("/"))
	} else {
		lines = append(lines, t.Accent("> ")+query)
	}
	if p.Args != nil {
		line := t.Accent("> ") + p.Args.Prefix + " " + p.Args.Entry.Name + " " + term.CleanLine(p.Args.Text)
		lines = append(lines, cutStyled(line, width))
		if p.Args.Hint != "" {
			lines = append(lines, "  "+t.Faint(term.Cut(p.Args.Hint, max(width-2, 0))))
		}
		if p.Err != "" {
			lines = append(lines, t.Paint(TokenErr, term.CleanLine(p.Err)))
		}
		return strings.Join(lines, "\n")
	}
	spaced := height <= 0 || height >= PaletteSpacingRows
	body, at := p.body(t, width, spaced)
	if spaced {
		lines = append(lines, "")
	}
	if height > 0 {
		room := max(height-len(lines), 1)
		// Keep the highlighted row in view.
		first := 0
		if at >= room {
			first = at - room + 1
		}
		// The query's blank row is above the list already, so a scrolled
		// window starts at the heading rather than on a second blank row.
		if first < len(body) && body[first].blank {
			first++
		}
		body = body[min(first, len(body)):]
		if len(body) > room {
			body = body[:room]
		}
	}
	for _, line := range body {
		lines = append(lines, line.text)
	}
	return strings.Join(lines, "\n")
}

// body draws the list under the query line and returns the index of the
// highlighted row in it, or -1. With spaced, every heading after the first
// row has a blank row above it.
func (p *Palette) body(t Theme, width int, spaced bool) ([]paletteLine, int) {
	var body []paletteLine
	at := -1
	selected := 0
	for _, row := range p.Rows() {
		switch row.Kind {
		case RowHeader:
			if spaced && len(body) > 0 {
				body = append(body, paletteLine{blank: true})
			}
			body = append(body, paletteLine{text: t.Faint(row.Header)})
		case RowLoading:
			body = append(body, paletteLine{text: t.Faint("loading…")})
		default:
			if !row.Selectable() {
				continue
			}
			highlighted := selected == p.Sel
			selected++
			i, _ := row.Index()
			if i < 0 || i >= len(p.Entries) {
				continue
			}
			line := p.rowLine(t, p.Entries[i], row, width)
			if highlighted {
				line = t.Selected().Width(max(width, 0)).Render(line)
				at = len(body)
			}
			body = append(body, paletteLine{text: line})
		}
	}
	if len(body) == 0 {
		body = append(body, paletteLine{text: t.Faint("no matching commands")})
	}
	return body, at
}

func (p *Palette) rowLine(t Theme, e Entry, row Row, width int) string {
	name := term.CleanLine(e.Name)
	marker := "  "
	switch row.Kind {
	case RowFold:
		open := false
		for _, o := range p.Open {
			if o == e.Fold {
				open = true
			}
		}
		if open {
			marker = "▾ "
		} else {
			marker = "▸ "
		}
		name = term.CleanLine(e.Fold)
	case RowMember:
		marker = "    "
		name = term.CleanLine(e.Action())
	}
	key := ""
	if e.Key != "" {
		key = "  " + t.Faint(e.Key)
	}
	summary := ""
	if e.Summary != "" {
		summary = "  " + t.Faint(term.CleanLine(e.Summary))
	}
	line := marker + name + summary + key
	if e.Disabled != "" {
		line = t.Faint(term.CleanLine(e.Disabled))
	}
	return cutStyled(line, width)
}
