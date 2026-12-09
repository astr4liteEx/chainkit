// Package record implements the shared JSON Lines record protocol.
//
// Records preserves raw lines for pass-through. Decode checks a kind's
// supported versions before decoding; a missing schema_version means 1.
// SetMember lets a filter change an owned member without rewriting others.
package record

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"slices"
)

const KindProblem = "problem"

// Record is a typed record with a known current schema version. Emit fills in
// an unset kind and schema_version without modifying the original value.
type Record interface {
	RecordKind() string
	RecordSchemaVersion() int
}

// Version returns the record's schema version. An absent version is 1;
// null, zero, non-integers and negative values are not valid versions.
func (r Rec) Version() (int, error) {
	var object map[string]jsontext.Value
	if err := json.Unmarshal(r.Raw, &object); err != nil || object == nil {
		return 0, fmt.Errorf("line %d: not a JSON object", r.Line)
	}
	raw, ok := object["schema_version"]
	if !ok {
		return 1, nil
	}
	var version int
	if err := json.Unmarshal(raw, &version); err != nil || version < 1 {
		return 0, fmt.Errorf("line %d: invalid schema_version", r.Line)
	}
	return version, nil
}

// Decode checks that r's version is in supported before decoding it into v.
// Callers must also check r.Kind before interpreting a record.
func (r Rec) Decode(v any, supported ...int) error {
	version, err := r.Version()
	if err != nil {
		return err
	}
	if !slices.Contains(supported, version) {
		return fmt.Errorf("line %d: unsupported %q schema_version %d", r.Line, r.Kind, version)
	}
	if err := json.Unmarshal(r.Raw, v); err != nil {
		return fmt.Errorf("line %d: decode %q: %w", r.Line, r.Kind, err)
	}
	return nil
}

// Emit writes v as one deterministic JSON line, in a single write. For a
// Record it sets missing kind and version; conflicting ones are refused.
// Forwarded records must instead be written from Rec.Raw unchanged.
func Emit(w io.Writer, v any) error {
	b, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		return err
	}
	if r, ok := v.(Record); ok {
		var head struct {
			Kind          string `json:"kind"`
			SchemaVersion int    `json:"schema_version"`
		}
		if err := json.Unmarshal(b, &head); err != nil {
			return err
		}
		if head.Kind != "" && head.Kind != r.RecordKind() {
			return fmt.Errorf("record kind %q does not match %q", head.Kind, r.RecordKind())
		}
		if head.SchemaVersion != 0 && head.SchemaVersion != r.RecordSchemaVersion() {
			return fmt.Errorf("record schema_version %d does not match %d", head.SchemaVersion, r.RecordSchemaVersion())
		}
		if b, err = SetMember(b, "kind", r.RecordKind()); err != nil {
			return err
		}
		if b, err = SetMember(b, "schema_version", r.RecordSchemaVersion()); err != nil {
			return err
		}
	}
	n, err := w.Write(append(b, '\n'))
	if err == nil && n != len(b)+1 {
		return io.ErrShortWrite
	}
	return err
}

// Level is how serious a Problem is.
type Level string

const (
	Error   Level = "error"
	Warning Level = "warning"
)

// Problem is a shared problem record. Command names the originating tool
// and is never replaced by a downstream stage.
type Problem struct {
	Kind          string                    `json:"kind"`
	SchemaVersion int                       `json:"schema_version,omitzero"`
	Path          string                    `json:"path,omitzero"`
	Line          int                       `json:"line,omitzero"`
	Column        int                       `json:"column,omitzero"`
	Rule          string                    `json:"rule"`
	Level         Level                     `json:"level"`
	Message       string                    `json:"message"`
	Command       string                    `json:"command"`
	Suggestions   []string                  `json:"suggestions,omitzero"`
	EndColumn     int                       `json:"end_column,omitzero"`
	Rev           string                    `json:"rev,omitzero"`
	Extra         map[string]jsontext.Value `json:",embed"`
}

func (Problem) RecordKind() string       { return KindProblem }
func (Problem) RecordSchemaVersion() int { return 1 }
