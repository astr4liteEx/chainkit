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

	"github.com/astr4liteEx/chainkit/internal/jsonvalue"
)

const (
	KindProblem = "problem"
	KindCommand = "command"
	KindVersion = "version"
)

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
	version, err := jsonvalue.Integer(raw)
	if err != nil || version < 1 {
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
	integers := json.UnmarshalFunc(func(raw []byte, dst *int) error {
		n, err := jsonvalue.Integer(raw)
		if err == nil {
			*dst = n
		}
		return err
	})
	if err := json.Unmarshal(r.Raw, v, json.WithUnmarshalers(integers)); err != nil {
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
	var object map[string]jsontext.Value
	if err := json.Unmarshal(b, &object); err != nil || object == nil {
		return fmt.Errorf("record must be a JSON object")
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

// Description is a command's --describe answer. Schemas and Requires keep
// their original JSON, including unknown members. Requirements must be checked
// before dispatch, not interpreted by a permissive typed decode.
type Description struct {
	Summary  string                    `json:"summary"`
	Usage    string                    `json:"usage,omitzero"`
	Version  string                    `json:"version,omitzero"`
	Input    string                    `json:"input,omitzero"`
	Output   string                    `json:"output,omitzero"`
	Reads    []string                  `json:"reads,omitzero"`
	Emits    []string                  `json:"emits,omitzero"`
	Roles    []string                  `json:"roles,omitzero"`
	Schemas  jsontext.Value            `json:"schemas,omitzero"`
	Requires jsontext.Value            `json:"requires,omitzero"`
	Extra    map[string]jsontext.Value `json:",embed"`
}

const (
	RoleSource    = "source"
	RoleFilter    = "filter"
	RoleConverter = "converter"
	RoleChecker   = "checker"
	RoleSink      = "sink"
	RoleRenderer  = "renderer"

	SourceBuiltin   = "builtin"
	SourceExtension = "extension"
)

// Command is a built-in or extension listed by help --json.
type Command struct {
	Kind          string `json:"kind"`
	SchemaVersion int    `json:"schema_version,omitzero"`
	Name          string `json:"name"`
	Source        string `json:"source"`
	Path          string `json:"path,omitzero"`
	Shadowed      bool   `json:"shadowed,omitzero"`
	Incompatible  bool   `json:"incompatible,omitzero"`
	Description
}

func (Command) RecordKind() string       { return KindCommand }
func (Command) RecordSchemaVersion() int { return 1 }

// VersionInfo advertises the current version of each kind the tool's built-in
// commands may newly produce. Format is report's report format, when applicable.
type VersionInfo struct {
	Kind           string                    `json:"kind"`
	SchemaVersion  int                       `json:"schema_version,omitzero"`
	Version        string                    `json:"version"`
	SchemaVersions map[string]int            `json:"schema_versions"`
	Format         int                       `json:"format,omitzero"`
	Extra          map[string]jsontext.Value `json:",embed"`
}

func (VersionInfo) RecordKind() string       { return KindVersion }
func (VersionInfo) RecordSchemaVersion() int { return 1 }
