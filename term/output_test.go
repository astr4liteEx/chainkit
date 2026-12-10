package term

import (
	"bytes"
	"io"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/astr4liteEx/chainkit/record"
)

func TestOutputPassesRecordsOffTerminal(t *testing.T) {
	input := []byte("{\"kind\":\"finding\",\"id\":\"F-1\",\"severity\":\"high\"}\r\n\n{\"kind\":\"x-note\",\"z\":1}")
	var out bytes.Buffer
	output := NewOutput(&out, io.Discard, Style{Mode: Plain}, Options{})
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
	want := "{\"kind\":\"finding\",\"id\":\"F-1\",\"severity\":\"high\"}\n{\"kind\":\"x-note\",\"z\":1}\n"
	if out.String() != want {
		t.Errorf("pipe output = %q, want %q", out.String(), want)
	}
}

func TestOutputProblemOnlyOnStderrWithTables(t *testing.T) {
	var out, diag bytes.Buffer
	output := NewOutput(&out, &diag, Style{Mode: Plain}, Options{Tables: true, Tool: "tool"})
	problem := record.Problem{
		Kind: record.KindProblem, SchemaVersion: 1,
		Path: "scan.jsonl", Line: 3, Rule: "input", Level: record.Warning, Message: "host with no results", Command: "tool",
	}
	// A malformed problem is still drawn as a row (T5.10); a valid one is not.
	malformed := record.Rec{Raw: []byte(`{"kind":"problem","level":"notice","rule":"input","message":"broken"}`), Kind: "problem", Line: 1}
	if err := output.WriteValue(problem); err != nil {
		t.Fatal(err)
	}
	if err := output.WriteRecord(malformed); err != nil {
		t.Fatal(err)
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "host with no results") {
		t.Errorf("valid problem was drawn as a row: %q", out.String())
	}
	if !strings.Contains(out.String(), "broken") {
		t.Errorf("malformed problem table missing:\n%s", out.String())
	}
	if !strings.Contains(diag.String(), "warning[input] host with no results") {
		t.Errorf("diagnostics = %q", diag.String())
	}
	if !strings.Contains(diag.String(), "1 warning") {
		t.Errorf("totals = %q", diag.String())
	}
}

func TestPlainProblemLine(t *testing.T) {
	p := record.Problem{Path: "scan.jsonl", Line: 3, Column: 7, Level: record.Warning, Message: "host with no results", Command: "scanparse"}
	if got, want := PlainProblem("tool", p), "tool: scan.jsonl:3:7: warning: host with no results\n"; got != want {
		t.Errorf("PlainProblem = %q, want %q", got, want)
	}
	p = record.Problem{Level: record.Error, Message: "line is not a JSON object", Command: "scanparse"}
	if got, want := PlainProblem("", p), "scanparse: line is not a JSON object\n"; got != want {
		t.Errorf("PlainProblem without path = %q, want %q", got, want)
	}
}

func TestDiagnosticsOffTerminal(t *testing.T) {
	var out bytes.Buffer
	diags := NewDiagnostics(&out, Style{Mode: Plain}, "")
	diags.Tool = "tool"
	if err := diags.Print(record.Problem{Path: "x", Line: 1, Level: record.Error, Message: "bad", Command: "tool"}); err != nil {
		t.Fatal(err)
	}
	if err := diags.Totals(); err != nil {
		t.Fatal(err)
	}
	want := "tool: x:1: bad\n"
	if out.String() != want {
		t.Errorf("pipe diagnostics = %q, want %q", out.String(), want)
	}
}

func TestClosedPipeIsQuiet(t *testing.T) {
	if !IsClosedPipe(syscall.EPIPE) || !IsClosedPipe(io.ErrClosedPipe) {
		t.Fatal("closed pipe errors were not recognized")
	}
	if IsClosedPipe(io.EOF) {
		t.Fatal("EOF is not a closed pipe")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	output := NewOutput(w, io.Discard, Style{Mode: Plain}, Options{})
	rec := record.Rec{Kind: "command", Raw: []byte(`{"kind":"command","name":"x","source":"builtin"}`), Line: 1}
	if err := output.WriteRecord(rec); err != nil {
		t.Fatalf("closed pipe returned %v", err)
	}
	if !output.Closed() {
		t.Fatal("output did not remember the closed pipe")
	}
}

func TestTableInvalidUTF8AndSecret(t *testing.T) {
	var out bytes.Buffer
	kinds := []KindTable{{Kind: "x", Columns: []Column{
		{Header: "TEXT", Value: func(map[string]any) string { return "bad\xff" }},
		{Header: "SECRET", Value: func(map[string]any) string { return SecretPreview("q7Rz-fake-token-0123456789") }},
	}}}
	output := NewOutput(&out, io.Discard, Style{Mode: Plain}, Options{Tables: true, Kinds: kinds})
	rec := record.Rec{Kind: "x", Raw: []byte(`{"kind":"x"}`), Line: 1}
	if err := output.WriteRecord(rec); err != nil {
		t.Fatal(err)
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), `bad\xff`) {
		t.Errorf("invalid UTF-8 was not escaped: %q", out.String())
	}
	if strings.Contains(out.String(), "fake-token-0123456789") {
		t.Errorf("secret was printed: %q", out.String())
	}
	if !strings.Contains(out.String(), "q7Rz…(26 chars)") {
		t.Errorf("secret preview missing: %q", out.String())
	}
}

func TestSeverityTotalsOrder(t *testing.T) {
	rows := []tableRow{{severity: "info"}, {severity: "critical"}, {severity: "custom"}}
	table := KindTable{Kind: "finding", Noun: "finding", Columns: []Column{{Header: "S", Severity: true}}}
	plain := Style{Mode: Plain}
	if got, want := plain.severityTotals(table, rows, nil), "3 findings · critical 1 · info 1 · custom 1"; got != want {
		t.Errorf("standard totals = %q, want %q", got, want)
	}
	if got, want := plain.severityTotals(table, rows, []string{"custom", "info"}), "3 findings · custom 1 · info 1 · critical 1"; got != want {
		t.Errorf("report totals = %q, want %q", got, want)
	}
}

func TestSourcePathCannotEscapeRoot(t *testing.T) {
	var out bytes.Buffer
	diags := NewDiagnostics(&out, Style{Mode: Plain}, "testdata")
	diags.Terminal = true
	if err := diags.Print(record.Problem{Path: "../term/testdata/sample.md", Line: 2, Level: record.Error, Message: "bad", Command: "tool"}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "The client") {
		t.Errorf("source outside the root was shown: %q", out.String())
	}
}

func TestTableNumberAndLists(t *testing.T) {
	var out bytes.Buffer
	kinds := []KindTable{{Kind: "x", Columns: []Column{
		{Header: "N", Field: "n", Right: true},
		{Header: "L", Field: "l"},
		{Header: "B", Field: "b"},
		{Header: "O", Field: "o"},
	}}}
	output := NewOutput(&out, io.Discard, Style{Mode: Plain}, Options{Tables: true, Kinds: kinds})
	rec := record.Rec{Kind: "x", Raw: []byte(`{"kind":"x","n":1000000,"l":["a","b"],"b":true,"o":{"z":1}}`), Line: 1}
	if err := output.WriteRecord(rec); err != nil {
		t.Fatal(err)
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"1000000", "a,b", "true", `{"z":1}`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("table missing %q:\n%s", want, out.String())
		}
	}
}
