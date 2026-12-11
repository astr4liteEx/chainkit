package extension

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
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
	input := bytes.Repeat([]byte("x"), maxDescribe+3)
	if n, err := out.Write(input); err != nil || n != len(input) {
		t.Fatalf("Write = %d, %v", n, err)
	}
	if !out.overflow || out.buf.Len() != maxDescribe+2 {
		t.Fatalf("not bounded: overflow %v, length %d", out.overflow, out.buf.Len())
	}
}

func TestDescribeRejectsHugeAnswer(t *testing.T) {
	dir := t.TempDir()
	// Fill the description past the bound without a single huge shell argument.
	body := "printf '{\"summary\":\"x\",\"x-big\":\"'\n" +
		"head -c " + strconv.Itoa(maxDescribe) + " /dev/zero | tr '\\0' x\n" +
		"printf '\"}'\n"
	p := filepath.Join(dir, "scan-huge")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	a := (Describer{Timeout: 2 * time.Second}).Describe([]Extension{{"huge", p}})["huge"]
	if a.Err == nil || !strings.Contains(a.Err.Error(), "bounded") {
		t.Fatalf("huge answer = %+v", a)
	}
}

func TestDescribeCaches(t *testing.T) {
	dir := t.TempDir()
	count := filepath.Join(dir, "count")
	p := script(t, dir, "scan-tag", `echo x >> `+count+`; echo '{"summary":"tag"}'`)
	cache := filepath.Join(dir, "cache", "describe.json")
	d := Describer{Env: os.Environ(), CacheFile: cache}
	ps := []Extension{{"tag", p}}
	for range 2 {
		a := d.Describe(ps)["tag"]
		if a.Err != nil || a.Description.Summary != "tag" {
			t.Fatalf("answer %+v", a)
		}
	}
	if b, _ := os.ReadFile(count); string(b) != "x\n" {
		t.Errorf("asked %q times", b)
	}
	// A changed extension is asked again.
	later := time.Now().Add(time.Hour)
	os.Chtimes(p, later, later)
	d.Describe(ps)
	if b, _ := os.ReadFile(count); string(b) != "x\nx\n" {
		t.Errorf("asked %q times", b)
	}
}

// A descendant that outlives the extension must not survive the deadline or
// write after it: the host kills the private process group.
func TestDescribeKillsDescendants(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "marker")
	p := script(t, dir, "scan-tree", `(sleep 1; echo late > `+marker+`) &
sleep 5`)
	a := (Describer{Timeout: 100 * time.Millisecond}).Describe([]Extension{{"tree", p}})["tree"]
	if a.Err == nil || !strings.Contains(a.Err.Error(), "timed out") {
		t.Fatalf("answer %+v", a)
	}
	time.Sleep(1200 * time.Millisecond)
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("descendant survived the group kill: %v", err)
	}
}
