package record

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	tests := []struct {
		raw     string
		version int
	}{
		{`{"kind":"problem"}`, 1},
		{`{"kind":"problem","schema_version":1}`, 1},
		{`{"kind":"problem","schema_version":1.0}`, 1},
		{`{"kind":"problem","schema_version":1e0}`, 1},
		{`{"kind":"problem","schema_version":3}`, 3},
		{`{"kind":"problem","schema_version":0}`, 0},
		{`{"kind":"problem","schema_version":-1}`, 0},
		{`{"kind":"problem","schema_version":null}`, 0},
		{`{"kind":"problem","schema_version":"1"}`, 0},
		{`{"kind":"problem","schema_version":1.5}`, 0},
		{`null`, 0},
		{`[]`, 0},
		{`{"schema_version":1} {}`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := (Rec{Raw: []byte(tt.raw), Line: 4}).Version()
			if got != tt.version || (err != nil) != (tt.version == 0) {
				t.Fatalf("Version() = %d, %v; want %d", got, err, tt.version)
			}
		})
	}
}

func TestDecodeChecksVersionAndPreservesExtra(t *testing.T) {
	rec := Rec{
		Kind: "problem",
		Raw:  []byte(`{"kind":"problem","rule":"input","level":"error","message":"bad","command":"scan","x-source":{"scanner":"example"}}`),
		Line: 3,
	}
	var p Problem
	if err := rec.Decode(&p, 1); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Emit(&out, p); err != nil {
		t.Fatal(err)
	}
	var object map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &object); err != nil {
		t.Fatal(err)
	}
	if _, ok := object["x-source"]; !ok {
		t.Fatalf("unknown member lost: %s", out.String())
	}
	rec.Raw = []byte(`{"kind":"problem","schema_version":2}`)
	if err := rec.Decode(&p, 1); err == nil || !strings.Contains(err.Error(), "unsupported") {
		t.Fatalf("unknown version should be refused, got %v", err)
	}
	if err := rec.Decode(&p); err == nil {
		t.Fatal("an empty supported-version list must not accept anything")
	}
}

func TestDecodeAcceptsSchemaIntegerNotation(t *testing.T) {
	rec := Rec{Kind: "version", Line: 1, Raw: []byte(
		`{"kind":"version","schema_version":1.0,"version":"dev","schema_versions":{"version":1e0,"item":30e-1},"format":2.0}`,
	)}
	var version VersionInfo
	if err := rec.Decode(&version, 1); err != nil {
		t.Fatal(err)
	}
	if version.SchemaVersion != 1 || version.SchemaVersions["item"] != 3 || version.Format != 2 {
		t.Fatalf("unexpected decoded version: %+v", version)
	}
}

func TestEmitProblem(t *testing.T) {
	var out bytes.Buffer
	p := Problem{Rule: "input", Level: Error, Message: "bad", Command: "scan"}
	if err := Emit(&out, p); err != nil {
		t.Fatal(err)
	}
	want := `{"kind":"problem","rule":"input","level":"error","message":"bad","command":"scan","schema_version":1}` + "\n"
	if out.String() != want {
		t.Fatalf("got %s; want %s", out.String(), want)
	}
	if p.Kind != "" || p.SchemaVersion != 0 {
		t.Fatalf("Emit changed caller's value: %+v", p)
	}
	p.Kind = "other"
	if err := Emit(io.Discard, p); err == nil {
		t.Fatal("a conflicting kind must be refused")
	}
	p.Kind, p.SchemaVersion = "", 2
	if err := Emit(io.Discard, p); err == nil {
		t.Fatal("a conflicting version must be refused")
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestEmitShortWrite(t *testing.T) {
	if err := Emit(shortWriter{}, Problem{}); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write: got %v, want io.ErrShortWrite", err)
	}
}

func TestEmitRejectsNonObjects(t *testing.T) {
	var nilProblem *Problem
	for _, value := range []any{nil, nilProblem, "not a record", []int{1}} {
		var out bytes.Buffer
		if err := Emit(&out, value); err == nil || out.Len() != 0 {
			t.Errorf("Emit(%v) = %v, wrote %q; want an error and no output", value, err, out.String())
		}
	}
}

func TestRecordsReadPastProblem(t *testing.T) {
	in := `{"kind":"problem","level":"error"}` + "\n" +
		`{"kind":"problem","level":"warning"}` + "\n" +
		`{"kind":"other"}`
	var got []string
	for rec, err := range Records(strings.NewReader(in)) {
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, rec.Kind)
	}
	if strings.Join(got, ",") != "problem,problem,other" {
		t.Fatalf("did not read whole stream: %v", got)
	}
}

func TestSharedMetadataRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		dst  Record
	}{
		{
			"command",
			`{"kind":"command","name":"tag","source":"extension","summary":"Tag items","reads":["item"],"emits":["problem"],"roles":["filter"],"requires":{"schema_versions":{"item":{"min":2,"x-future":true}},"x-future":1},"x-extra":{"keep":true}}`,
			&Command{},
		},
		{
			"version",
			`{"kind":"version","version":"dev","schema_versions":{"version":1,"item":2},"x-extra":{"keep":true}}`,
			&VersionInfo{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := Rec{Kind: tt.name, Raw: []byte(tt.raw), Line: 1}
			if err := rec.Decode(tt.dst, 1); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if err := Emit(&out, tt.dst); err != nil {
				t.Fatal(err)
			}
			var before, after map[string]jsontext.Value
			if err := json.Unmarshal([]byte(tt.raw), &before); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &after); err != nil {
				t.Fatal(err)
			}
			for key, value := range before {
				var oldValue, newValue any
				if err := json.Unmarshal(value, &oldValue); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(after[key], &newValue); err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(oldValue, newValue) {
					t.Errorf("member %q changed: %s -> %s", key, value, after[key])
				}
			}
			if string(after["schema_version"]) != "1" {
				t.Errorf("schema_version = %s, want 1", after["schema_version"])
			}
		})
	}
}
