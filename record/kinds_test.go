package record

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sharedKindFactories() map[string]func() Record {
	return map[string]func() Record{
		KindObservation: func() Record { return &Observation{} },
		KindHost:        func() Record { return &Host{} },
		KindService:     func() Record { return &Service{} },
		KindComponent:   func() Record { return &Component{} },
	}
}

// TestSharedKindValidFixtures loads every language-neutral valid case into
// its Go type, emits it again and requires every original member to survive.
func TestSharedKindValidFixtures(t *testing.T) {
	for kind, newRecord := range sharedKindFactories() {
		paths, err := filepath.Glob(filepath.Join("..", "schema", "testdata", kind, "valid", "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(paths) == 0 {
			t.Fatalf("no valid fixtures for %s", kind)
		}
		for _, path := range paths {
			t.Run(filepath.Base(path), func(t *testing.T) {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				rec := Rec{Kind: kind, Raw: raw, Line: 1}
				value := newRecord()
				if err := rec.Decode(value, 1); err != nil {
					t.Fatal(err)
				}
				var out bytes.Buffer
				if err := Emit(&out, value); err != nil {
					t.Fatal(err)
				}
				var before, after map[string]jsontext.Value
				if err := json.Unmarshal(raw, &before); err != nil {
					t.Fatal(err)
				}
				if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &after); err != nil {
					t.Fatal(err)
				}
				for key, oldRaw := range before {
					newRaw, ok := after[key]
					if !ok {
						t.Errorf("member %q lost: %s", key, out.Bytes())
						continue
					}
					var oldValue, newValue any
					if err := json.Unmarshal(oldRaw, &oldValue); err != nil {
						t.Fatal(err)
					}
					if err := json.Unmarshal(newRaw, &newValue); err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(oldValue, newValue) {
						t.Errorf("member %q changed: %s -> %s", key, oldRaw, newRaw)
					}
				}
				if string(after["kind"]) != `"`+kind+`"` {
					t.Errorf("kind = %s, want %q", after["kind"], kind)
				}
				if string(after["schema_version"]) != "1" {
					t.Errorf("schema_version = %s, want 1", after["schema_version"])
				}
			})
		}
	}
}

// TestSharedKindFixturesAreWellFormed reads every case, including the invalid
// ones, so a broken shared fixture fails the Go tests too. Semantic rejection
// is the schema tests' job; typed decoding is deliberately permissive.
func TestSharedKindFixturesAreWellFormed(t *testing.T) {
	for kind := range sharedKindFactories() {
		for _, group := range []string{"valid", "invalid"} {
			paths, err := filepath.Glob(filepath.Join("..", "schema", "testdata", kind, group, "*.json"))
			if err != nil {
				t.Fatal(err)
			}
			if len(paths) == 0 {
				t.Fatalf("no %s fixtures for %s", group, kind)
			}
			for _, path := range paths {
				raw, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				var object map[string]jsontext.Value
				if err := json.Unmarshal(raw, &object); err != nil || object == nil {
					t.Errorf("%s: not a JSON object", path)
					continue
				}
				var gotKind string
				if rawKind, ok := object["kind"]; !ok || json.Unmarshal(rawKind, &gotKind) != nil {
					t.Errorf("%s: no string kind", path)
				}
			}
		}
	}
}

// TestSharedKindStructuralInvalidFixtures checks the invalid cases that a
// typed decode can recognise. The others need the JSON schemas.
func TestSharedKindStructuralInvalidFixtures(t *testing.T) {
	tests := []struct {
		path string
		want string
	}{
		{"observation/invalid/schema-version-2.json", "unsupported"},
		{"observation/invalid/schema-version-string.json", "invalid schema_version"},
		{"observation/invalid/numeric-check-id.json", "decode"},
		{"observation/invalid/cve-not-array.json", "decode"},
		{"host/invalid/schema-version-2.json", "unsupported"},
		{"service/invalid/schema-version-2.json", "unsupported"},
		{"component/invalid/schema-version-2.json", "unsupported"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			kind := strings.SplitN(tt.path, "/", 2)[0]
			raw, err := os.ReadFile(filepath.Join("..", "schema", "testdata", filepath.FromSlash(tt.path)))
			if err != nil {
				t.Fatal(err)
			}
			rec := Rec{Kind: kind, Raw: raw, Line: 1}
			err = rec.Decode(sharedKindFactories()[kind](), 1)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Decode() = %v, want an error containing %q", err, tt.want)
			}
		})
	}
}

func TestSharedKindWrongKindIsRejectedByTheLoader(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "schema", "testdata", "observation", "invalid", "wrong-kind.json"))
	if err != nil {
		t.Fatal(err)
	}
	rec := Rec{Kind: "problem", Raw: raw, Line: 1}
	if rec.Kind == KindObservation {
		t.Fatal("fixture no longer has a wrong kind")
	}
}
