package tui

import (
	"os"
	"strings"
	"testing"
)

// TestSharedPackageNamesNoApplication guards N11/S28: the shared module
// keeps the generic types but no consumer's panels, kinds or catalog data.
func TestSharedPackageNamesNoApplication(t *testing.T) {
	forbidden := []string{
		"RptTUICatalog", "RptKind", "DefaultKinds", "ChainKind", "PluginKind",
		"PanelFindings", "PanelPages", "PanelProblems", "PanelRuns",
		"PanelScope", "PanelEvidence",
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		b, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range forbidden {
			if strings.Contains(string(b), bad) {
				t.Errorf("%s names the consumer identifier %s", name, bad)
			}
		}
	}
}
