package extension

import (
	"encoding/json/jsontext"
	"strings"
	"testing"
)

func TestCompatibility(t *testing.T) {
	const host = `{"kind":"version","version":"dev","schema_versions":{"version":1,"finding":3,"problem":1},"format":2}`
	tests := []struct {
		name, requires, advertisement string
		ok                            bool
	}{
		{"no constraints, no advertisement", "", "", true},
		{"empty constraints", `{}`, "", true},
		{"empty versions", `{"schema_versions":{}}`, "", true},
		{"exact", `{"schema_versions":{"finding":{"min":3,"max":3}}}`, host, true},
		{"open bounds", `{"schema_versions":{"problem":{},"finding":{"min":2}}}`, host, true},
		{"format only", `{"format":{"max":2}}`, host, true},
		{"kind and format", `{"schema_versions":{"finding":{"min":3}},"format":{"min":2}}`, host, true},
		{"missing kind", `{"schema_versions":{"item":{}}}`, host, false},
		{"below min", `{"schema_versions":{"finding":{"min":4}}}`, host, false},
		{"above max", `{"schema_versions":{"finding":{"max":2}}}`, host, false},
		{"missing host", `{"schema_versions":{"finding":{}}}`, "", false},
		{"null host", `{"schema_versions":{"finding":{}}}`, "null", false},
		{"bad host kind", `{"schema_versions":{"finding":{}}}`, `{"kind":"item","version":"dev","schema_versions":{"version":1,"finding":3}}`, false},
		{"missing host version kind", `{"schema_versions":{"finding":{}}}`, `{"kind":"version","version":"dev","schema_versions":{"finding":3}}`, false},
		{"host version kind 2", `{"schema_versions":{"finding":{}}}`, `{"kind":"version","version":"dev","schema_versions":{"version":2,"finding":3}}`, false},
		{"host version record schema 3", `{"schema_versions":{"finding":{}}}`, `{"kind":"version","version":"dev","schema_version":3,"schema_versions":{"version":1,"finding":3}}`, false},
		{"host bad other kind", `{"schema_versions":{"finding":{}}}`, `{"kind":"version","version":"dev","schema_versions":{"version":1,"finding":3,"other":null}}`, false},
		{"host bad format even when not required", `{"schema_versions":{"finding":{}}}`, `{"kind":"version","version":"dev","schema_versions":{"version":1,"finding":3},"format":null}`, false},
		{"missing required format", `{"format":{}}`, `{"kind":"version","version":"dev","schema_versions":{"version":1}}`, false},
		{"out of range format", `{"format":{"min":3}}`, host, false},
		{"legacy requirement", `{"schema_version":{"min":3}}`, host, false},
		{"unknown requirement", `{"x-future":true}`, host, false},
		{"unknown range member", `{"schema_versions":{"finding":{"min":2,"future":true}}}`, host, false},
		{"unknown format range member", `{"format":{"future":true}}`, host, false},
		{"null requires", `null`, host, false},
		{"null versions", `{"schema_versions":null}`, host, false},
		{"null range", `{"schema_versions":{"finding":null}}`, host, false},
		{"null bound", `{"schema_versions":{"finding":{"min":null}}}`, host, false},
		{"zero bound", `{"schema_versions":{"finding":{"min":0}}}`, host, false},
		{"negative bound", `{"schema_versions":{"finding":{"min":-1}}}`, host, false},
		{"fractional bound", `{"schema_versions":{"finding":{"min":1.5}}}`, host, false},
		{"reversed range", `{"schema_versions":{"finding":{"min":4,"max":3}}}`, host, false},
		{"blank kind", `{"schema_versions":{" ": {}}}`, host, false},
		{"schema integer notation", `{"schema_versions":{"finding":{"min":3.0,"max":3e0}}}`, host, true},
		{"host integer notation", `{"schema_versions":{"finding":{"min":3}}}`, `{"kind":"version","version":"dev","schema_versions":{"version":1.0,"finding":30e-1}}`, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckCompatibility(jsontext.Value(tt.requires), jsontext.Value(tt.advertisement))
			if (err == nil) != tt.ok {
				t.Fatalf("CheckCompatibility() = %v, want compatible=%v", err, tt.ok)
			}
		})
	}
}

func TestPositiveInteger(t *testing.T) {
	tests := []struct {
		raw  string
		want int
	}{
		{"1", 1}, {"1.0", 1}, {"3e2", 300}, {"300e-2", 3},
		{"0.0001e4", 1}, {"0", 0}, {"-1", 0}, {"1.2", 0},
		{"1e-30", 0}, {"1e30", 0}, {"true", 0}, {"null", 0},
		{"01", 0}, {"1e999999999999999999999999999", 0},
		{"1.0e-9223372036854775808", 0},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := positiveInteger(jsontext.Value(tt.raw))
			if got != tt.want || (err != nil) != (tt.want == 0) {
				t.Fatalf("positiveInteger(%s) = %d, %v; want %d", tt.raw, got, err, tt.want)
			}
		})
	}
}

func TestCompatibilityDoesNotModifyRequirements(t *testing.T) {
	raw := jsontext.Value(`{"schema_versions":{"item":{"min":1,"x-next":true}}}`)
	copy := strings.Clone(string(raw))
	if err := CheckCompatibility(raw, nil); err == nil {
		t.Fatal("unknown range member must be incompatible")
	}
	if string(raw) != copy {
		t.Fatal("requirement was modified")
	}
}
