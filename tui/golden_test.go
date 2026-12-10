package tui

import (
	"os"
	"path/filepath"
	"testing"
)

// TestGoldenViews pins the layout of the shared widgets. The profile is the
// no-colour one: bold and reverse still show, so the goldens are stable in
// any test runner while layout, padding and markers remain exact.
func TestGoldenViews(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)

	l := NewList(
		Item{ID: "A-1", Title: "Gateway", Meta: "online"},
		Item{ID: "A-2", Title: "Database", Severity: "high", SeverityRank: 1},
		Item{ID: "A-3", Title: "Old laptop", State: "unverified"},
	)
	golden(t, "list-24.golden", l.View(theme, "Assets", true, 24, 5, "nothing"))

	f := NewForm([]Field{
		{Name: "TITLE", Label: "Title", Kind: FieldText, Default: "New asset"},
		{Name: "KIND", Label: "Kind", Kind: FieldChoice, Options: []string{"server", "laptop"}, Default: "server"},
		{Name: "STRICT", Label: "Strict", Kind: FieldFlag},
	})
	golden(t, "form-40.golden", f.View(theme, 40))

	p := &Palette{
		Entries: []Entry{
			{Kind: ChainKind, Name: "validate", Summary: "Check everything", Key: "v"},
			{Kind: RptKind, Name: "finding set", Summary: "Set a finding", Fold: "finding"},
			{Kind: RptKind, Name: "finding add", Summary: "Add a finding", Fold: "finding"},
			{Kind: TUIActionKind, Name: "theme", Summary: "Switch the theme"},
		},
		Kinds:  DefaultKinds(),
		Prefix: "report",
	}
	golden(t, "palette-50.golden", p.View(theme, 50, 20))
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if os.Getenv("UPDATE_GOLDENS") == "1" {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%s: %v (run UPDATE_GOLDENS=1 go test -run TestGoldenViews)", name, err)
	}
	if got != string(want) {
		t.Errorf("%s differs:\n--- got ---\n%q\n--- want ---\n%q", name, got, string(want))
	}
}
