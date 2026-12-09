package extension

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/astr4liteEx/chainkit/record"
)

func TestDescribe(t *testing.T) {
	dir := t.TempDir()
	good := script(t, dir, "scan-good", `test "$1" = --describe || exit 1
printf '%s\n' '{"summary":"Read items","requires":{"schema_versions":{"item":{"min":2,"x-unknown":true}}},"x-note":"preserve"}'`)
	empty := script(t, dir, "scan-empty", `printf '%s\n' '{"summary":""}'`)
	lines := script(t, dir, "scan-lines", `printf '%s\n%s\n' '{"summary":"one"}' '{"summary":"two"}'`)
	nullReq := script(t, dir, "scan-null", `printf '%s\n' '{"summary":"Null","requires":null}'`)
	fail := script(t, dir, "scan-fail", `exit 4`)
	ps := []Extension{
		{"good", good}, {"empty", empty}, {"lines", lines}, {"null", nullReq}, {"fail", fail},
	}
	answers := (Describer{}).Describe(ps)
	answer := answers["good"]
	if answer.Err != nil || answer.Description.Summary != "Read items" {
		t.Fatalf("good answer = %+v", answer)
	}
	if _, ok := answer.Description.Extra["x-note"]; !ok {
		t.Fatalf("unknown description member lost: %+v", answer.Description)
	}
	if err := CheckCompatibility(answer.Description.Requires, nil); err == nil {
		t.Fatal("unknown requirement was ignored")
	}
	for _, name := range []string{"empty", "lines", "fail"} {
		if answers[name].Err == nil {
			t.Errorf("%s description accepted", name)
		}
	}
	if answers["null"].Err != nil {
		t.Fatalf("null requirement could not be preserved: %v", answers["null"].Err)
	}
	if err := CheckCompatibility(answers["null"].Description.Requires, nil); err == nil {
		t.Fatal("null requirement was mistaken for absent")
	}
}

func TestDescribeTimesOut(t *testing.T) {
	p := script(t, t.TempDir(), "scan-slow", `exec /bin/sleep 5`)
	start := time.Now()
	a := (Describer{Timeout: 100 * time.Millisecond}).Describe([]Extension{{"slow", p}})["slow"]
	if a.Err == nil || !strings.Contains(a.Err.Error(), "timed out") || time.Since(start) > 2*time.Second {
		t.Fatalf("answer %+v after %v", a, time.Since(start))
	}
}

func TestLimitedOutput(t *testing.T) {
	var out limitedOutput
	input := bytes.Repeat([]byte("x"), record.MaxLine+3)
	if n, err := out.Write(input); err != nil || n != len(input) {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !out.overflow || out.buf.Len() != record.MaxLine+2 {
		t.Fatalf("not bounded: overflow %v, length %d", out.overflow, out.buf.Len())
	}
}
