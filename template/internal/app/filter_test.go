package app

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// run calls the same entry point main does, with in-memory streams (style.md
// S12.1).
func run(t *testing.T, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), args, strings.NewReader(stdin), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestFilterPassesEveryRecordThrough(t *testing.T) {
	input := `{"kind":"__TOOL__-item","schema_version":1,"id":"one","x-keep":{"nested":[1,{"deep":true}]}}
{"kind":"x-other-thing","id":"two"}
{"kind":"problem","schema_version":1,"rule":"input","level":"error","message":"upstream","command":"upstream-tool"}
`
	code, stdout, stderr := run(t, input, "filter")
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr)
	}
	if stdout != input {
		t.Fatalf("stdout changed:\n%s", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q", stderr)
	}
}

func TestFilterReportsMalformedLinesAndKeepsReading(t *testing.T) {
	input := `{"kind":"__TOOL__-item","id":"one"}
{"kind":
{"kind":"__TOOL__-item","id":"two"}
`
	code, stdout, stderr := run(t, input, "filter")
	if code != 1 {
		t.Fatalf("exit %d, want 1", code)
	}
	if !strings.Contains(stdout, `{"kind":"__TOOL__-item","id":"one"}`) ||
		!strings.Contains(stdout, `{"kind":"__TOOL__-item","id":"two"}`) {
		t.Fatalf("good records missing from stdout:\n%s", stdout)
	}
	if !strings.Contains(stderr, "__TOOL__: -:2: ") {
		t.Fatalf("stderr has no line-2 diagnostic: %q", stderr)
	}
	var problems int
	for _, line := range strings.Split(strings.TrimSpace(stdout), "\n") {
		var doc map[string]any
		if err := json.Unmarshal([]byte(line), &doc); err != nil {
			t.Fatalf("not one JSON object: %v: %s", err, line)
		}
		if doc["kind"] != "problem" {
			continue
		}
		problems++
		if doc["rule"] != "input" || doc["level"] != "error" || doc["line"] != float64(2) {
			t.Errorf("problem = %v", doc)
		}
		if doc["command"] != "__TOOL__" {
			t.Errorf("problem command = %v", doc["command"])
		}
	}
	if problems != 1 {
		t.Fatalf("got %d problem records, want 1", problems)
	}
}

func TestDescribeDoesNotReadInput(t *testing.T) {
	reader := &countingReader{Reader: strings.NewReader("not read")}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"filter", "--describe"}, reader, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if reader.read != 0 {
		t.Fatalf("--describe read %d bytes of input", reader.read)
	}
	if !strings.Contains(stdout.String(), `"roles":["filter"]`) {
		t.Fatalf("description has no filter role: %s", stdout.String())
	}
}

type countingReader struct {
	*strings.Reader
	read int
}

func (r *countingReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	r.read += n
	return n, err
}
