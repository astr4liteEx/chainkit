package tui

import (
	"strings"
	"testing"
)

func TestInspectorPlacement(t *testing.T) {
	cases := []struct {
		width int
		want  InspectorPlacement
	}{
		{120, InspectorSide},
		{100, InspectorSide},
		{99, InspectorBottom},
		{60, InspectorBottom},
		{59, InspectorFull},
	}
	for _, c := range cases {
		if got := InspectorPlacementFor(c.width); got != c.want {
			t.Errorf("width %d = %v, want %v", c.width, got, c.want)
		}
	}
	if got := InspectorWidth(120); got != 45 {
		t.Errorf("dock width = %d", got)
	}
	if got := InspectorWidth(90); got != 0 {
		t.Errorf("narrow dock width = %d", got)
	}
	if got := InspectorHeight(40); got != 18 {
		t.Errorf("bottom height = %d", got)
	}
}

func TestPanelGolden(t *testing.T) {
	theme, _ := ThemeByName("terminal", "", ProfileNone)
	body := []string{
		"Decision",
		"────────",
		"state: unverified",
		"note: needs a person",
	}
	checkPanel := InspectorFrame(theme, "C-002  nginx 1.24.0", true, 40, 8, body)
	if !strings.Contains(stripANSI(checkPanel), "C-002") {
		t.Fatalf("panel title is missing:\n%s", checkPanel)
	}
	golden(t, "panel-40.golden", checkPanel)
}
