package term

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/astr4liteEx/chainkit/record"
)

var goldenWidths = []int{0, 40, 60, 80, 100}

// checkGolden compares or, with -update, writes one exact golden file
// (T11.1–T11.2).
func checkGolden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name)
	if *updateGolden {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("golden %s mismatch:\ngot  %q\nwant %q", name, got, want)
	}
}

// demoKinds is the table order the golden records use: a kind from a report,
// the shared kinds, a test kind with every cell shape, and the malformed
// problem table (T5.3, T5.5, T5.10).
func demoKinds() []KindTable {
	shared := SharedKinds()
	return []KindTable{
		{Kind: "finding", Noun: "finding", Columns: []Column{
			{Header: "ID", Field: "id"},
			{Header: "SEVERITY", Field: "severity", Severity: true},
			{Header: "TITLE", Field: "title", Prose: 1},
			{Header: "SCOPE", Field: "scope"},
		}, Detail: findingDetail},
		shared[0],
		shared[1],
		{Kind: "x-sample", Noun: "sample", Columns: []Column{
			{Header: "NAME", Field: "name"},
			{Header: "COUNT", Field: "count", Right: true},
			{Header: "FLAGS", Field: "flags"},
			{Header: "NOTE", Field: "note", Prose: 2},
			{Header: "SECRET", Value: func(m map[string]any) string {
				secret, _ := m["secret"].(string)
				return SecretPreview(secret)
			}},
		}},
		shared[2],
	}
}

// findingDetail draws the one-record detail view used by the goldens, with
// every part of T6.2.
func findingDetail(m map[string]any, st Style) string {
	d := NewDetail(st)
	d.Title(text(m, "title"))
	d.Facts(text(m, "id"), text(m, "severity"), text(m, "scope"))
	d.Field("scope", text(m, "scope"))
	d.Section("details")
	d.Text(text(m, "prose"))
	d.Document(text(m, "body"))
	d.Items(stringList(m, "items")...)
	d.Diff(text(m, "diff"))
	if checks, ok := m["checks"].([]any); ok && len(checks) > 0 {
		d.Section("checks")
		for _, raw := range checks {
			check, _ := raw.(map[string]any)
			d.Check(text(check, "name"), text(check, "state"), text(check, "note"))
			for _, message := range stringList(check, "messages") {
				d.CheckProblem(message)
			}
		}
	}
	return d.String()
}

func text(m map[string]any, key string) string {
	value, _ := m[key].(string)
	return value
}

func stringList(m map[string]any, key string) []string {
	list, _ := m[key].([]any)
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func drawRecords(t *testing.T, input []byte, kinds []KindTable, st Style) string {
	t.Helper()
	var out bytes.Buffer
	output := NewOutput(&out, io.Discard, st, Options{Tables: true, Kinds: kinds})
	for rec, err := range record.Records(bytes.NewReader(input)) {
		if err != nil {
			t.Fatal(err)
		}
		if err := output.WriteRecord(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestTableGolden(t *testing.T) {
	input, err := os.ReadFile("testdata/records.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range goldenWidths {
		for _, variant := range []struct {
			name string
			mode Mode
		}{{"plain", Plain}, {"color", Color}} {
			t.Run(fmt.Sprintf("%d-%s", width, variant.name), func(t *testing.T) {
				got := drawRecords(t, input, demoKinds(), Style{Mode: variant.mode, Width: width})
				checkGolden(t, fmt.Sprintf("records-%d-%s.golden", width, variant.name), []byte(got))
			})
		}
	}
}

func TestDetailGolden(t *testing.T) {
	input, err := os.ReadFile("testdata/detail.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	for _, width := range goldenWidths {
		for _, variant := range []struct {
			name string
			mode Mode
		}{{"plain", Plain}, {"color", Color}} {
			t.Run(fmt.Sprintf("%d-%s", width, variant.name), func(t *testing.T) {
				got := drawRecords(t, input, demoKinds(), Style{Mode: variant.mode, Width: width})
				checkGolden(t, fmt.Sprintf("detail-%d-%s.golden", width, variant.name), []byte(got))
			})
		}
	}
}

func TestReadingGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/reading.json")
	if err != nil {
		t.Fatal(err)
	}
	var reading struct {
		ID    string `json:"id"`
		Title string `json:"title"`
		Facts string `json:"facts"`
		Body  string `json:"body"`
	}
	if err := json.Unmarshal(data, &reading); err != nil {
		t.Fatal(err)
	}
	for _, width := range goldenWidths {
		for _, variant := range []struct {
			name string
			mode Mode
		}{{"plain", Plain}, {"color", Color}} {
			t.Run(fmt.Sprintf("%d-%s", width, variant.name), func(t *testing.T) {
				var out bytes.Buffer
				view := NewReadingView(&out, Style{Mode: variant.mode, Width: width})
				if err := view.Record(reading.ID, reading.Title, reading.Facts, reading.Body); err != nil {
					t.Fatal(err)
				}
				checkGolden(t, fmt.Sprintf("reading-%d-%s.golden", width, variant.name), out.Bytes())
			})
		}
	}
}

func TestDiagnosticsGolden(t *testing.T) {
	data, err := os.ReadFile("testdata/problems.json")
	if err != nil {
		t.Fatal(err)
	}
	var input struct {
		Path     string           `json:"path"`
		Problems []record.Problem `json:"problems"`
	}
	if err := json.Unmarshal(data, &input); err != nil {
		t.Fatal(err)
	}
	for _, width := range goldenWidths {
		for _, variant := range []struct {
			name string
			mode Mode
		}{{"plain", Plain}, {"color", Color}} {
			t.Run(fmt.Sprintf("%d-%s", width, variant.name), func(t *testing.T) {
				var out bytes.Buffer
				diags := NewDiagnostics(&out, Style{Mode: variant.mode, Width: width}, "testdata")
				diags.Tool = "tool"
				diags.Terminal = true
				for _, problem := range input.Problems {
					if err := diags.Print(problem); err != nil {
						t.Fatal(err)
					}
				}
				if err := diags.Totals(); err != nil {
					t.Fatal(err)
				}
				checkGolden(t, fmt.Sprintf("diagnostics-%d-%s.golden", width, variant.name), out.Bytes())
			})
		}
	}
}
