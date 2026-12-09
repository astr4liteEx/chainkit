package term

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"syscall"

	"github.com/astr4liteEx/chainkit/record"
)

// Options configures an Output. Tables is whether stdout is a terminal
// showing tables rather than records (T1.4). Kinds is the table order; nil
// uses SharedKinds. Severities is a report's severity order for totals
// (T3.6). Tool is the name used on a plain problem line; Root is where
// Diagnostics reads source lines from (T8.4). Source, when set, replaces
// that file read.
type Options struct {
	Tables     bool
	Kinds      []KindTable
	Severities []string
	Tool       string
	Root       string
	Source     func(path string, line int) (string, bool)
}

// Output draws a command's records. In Plain mode it writes each record
// unchanged; in table modes it queues rows and draws them from the records
// at Flush, so a pipe and a terminal cannot drift apart (T1.2–T1.6). A
// problem is a stderr message in table modes, and a stderr line plus its
// record in Plain mode (T1.5, T8.6).
type Output struct {
	out    io.Writer
	st     Style
	opts   Options
	tables map[string]KindTable
	order  []KindTable
	rows   map[string][]tableRow
	others []string
	total  int
	diags  *Diagnostics
	closed bool
}

// tableRow is one queued record: its cleaned cells, its severity cell for
// totals, and the decoded record for a detail view (T5.5, T6.1).
type tableRow struct {
	cells    []string
	severity string
	rec      map[string]any
}

// NewOutput starts drawing on out, with problem text on diag. A nil diag
// keeps problems off stderr.
func NewOutput(out, diag io.Writer, st Style, opts Options) *Output {
	if opts.Kinds == nil {
		opts.Kinds = SharedKinds()
	}
	o := &Output{
		out:    out,
		st:     st,
		opts:   opts,
		tables: map[string]KindTable{},
		order:  opts.Kinds,
		rows:   map[string][]tableRow{},
	}
	for _, k := range opts.Kinds {
		if _, exists := o.tables[k.Kind]; !exists {
			o.tables[k.Kind] = k
		}
	}
	o.diags = NewDiagnostics(diag, st, opts.Root)
	o.diags.Tool = opts.Tool
	o.diags.Terminal = opts.Tables
	o.diags.Source = opts.Source
	return o
}

// WriteRecord draws rec. Off a terminal the raw line is passed on exactly
// as received; on a terminal it is queued as a table row, a detail candidate,
// a problem, or an unknown line after the tables (T1.2, T5.4).
func (o *Output) WriteRecord(rec record.Rec) error {
	if o.closed {
		return nil
	}
	if !o.opts.Tables {
		return o.writeOut(append(append([]byte(nil), rec.Raw...), '\n'))
	}
	if rec.Kind == record.KindProblem {
		if p, ok := decodeProblem(rec); ok {
			return o.problem(p)
		}
		// A problem this tool cannot read is still shown as a row (T5.10).
	}
	data, err := decodeRecord(rec.Raw)
	if err != nil {
		o.others = append(o.others, CleanLine(string(rec.Raw)))
		return nil
	}
	kind, _ := data["kind"].(string)
	table, ok := o.tables[kind]
	if !ok || len(table.Columns) == 0 {
		o.others = append(o.others, CleanLine(string(rec.Raw)))
		return nil
	}
	row := tableRow{cells: make([]string, len(table.Columns)), rec: data}
	for i, col := range table.Columns {
		text := cellValue(lookup(data, col.Field))
		if col.Value != nil {
			text = col.Value(data)
		}
		text = CleanLine(text)
		row.cells[i] = text
		if col.Severity {
			row.severity = text
		}
	}
	o.rows[kind] = append(o.rows[kind], row)
	o.total++
	return nil
}

// WriteValue encodes v as one record and draws it.
func (o *Output) WriteValue(v any) error {
	var b bytes.Buffer
	if err := record.Emit(&b, v); err != nil {
		return err
	}
	raw := bytes.TrimSuffix(b.Bytes(), []byte("\n"))
	data, err := decodeRecord(raw)
	if err != nil {
		return err
	}
	kind, _ := data["kind"].(string)
	return o.WriteRecord(record.Rec{Kind: kind, Raw: raw, Line: 1})
}

// Problem reports p: a record on stdout off a terminal, and always a stderr
// message. On a terminal showing tables the record is not drawn as a row
// (T1.5, T8.7).
func (o *Output) Problem(p record.Problem) error {
	if o.closed {
		return nil
	}
	if !o.opts.Tables {
		if p.Command == "" {
			p.Command = o.opts.Tool
		}
		if err := record.Emit(o.out, p); err != nil {
			return o.writeErr(err)
		}
	}
	if err := o.diags.Print(p); err != nil {
		return o.writeErr(err)
	}
	return nil
}

// problem is the internal form used for a problem already read from a
// stream; it never writes the record again.
func (o *Output) problem(p record.Problem) error {
	if err := o.diags.Print(p); err != nil {
		return o.writeErr(err)
	}
	return nil
}

// Flush draws queued tables and the problem totals. It is safe to call more
// than once, as a long-running command does after each record (T1.6).
func (o *Output) Flush() error {
	if !o.opts.Tables || o.closed {
		return nil
	}
	var b strings.Builder
	if o.total == 1 && len(o.others) == 0 {
		kind := ""
		for k, rows := range o.rows {
			if len(rows) == 1 {
				kind = k
			}
		}
		drawn := false
		if table, ok := o.tables[kind]; ok && table.Detail != nil {
			row := o.rows[kind][0]
			if detail := table.Detail(row.rec, o.st); detail != "" {
				b.WriteString(detail)
				if !strings.HasSuffix(detail, "\n") {
					b.WriteString("\n")
				}
				drawn = true
			}
		}
		if !drawn {
			b.WriteString(o.tablesFor())
		}
	} else {
		b.WriteString(o.tablesFor())
	}
	for _, line := range o.others {
		b.WriteString(line + "\n")
	}
	if err := o.writeOut([]byte(b.String())); err != nil {
		return err
	}
	if err := o.diags.Totals(); err != nil {
		return o.writeErr(err)
	}
	o.diags.Reset()
	o.clear()
	return nil
}

// tablesFor draws every queued table in the configured order, with a totals
// or count line where the design asks for one (T3.5, T3.7, T5.3).
func (o *Output) tablesFor() string {
	var b strings.Builder
	for _, table := range o.order {
		rows := o.rows[table.Kind]
		if len(rows) == 0 {
			continue
		}
		b.WriteString(o.st.drawTable(table, rows))
		if table.ColumnsContainSeverity() {
			b.WriteString(o.st.severityTotals(table, rows, o.opts.Severities) + "\n")
		} else if len(rows) > 1 {
			b.WriteString(o.st.countLine(table, len(rows)) + "\n")
		}
	}
	return b.String()
}

// ColumnsContainSeverity reports whether this table's totals are severity
// totals rather than a plain count line.
func (k KindTable) ColumnsContainSeverity() bool {
	for _, col := range k.Columns {
		if col.Severity {
			return true
		}
	}
	return false
}

// clear forgets the last batch, so a streaming command's next Flush draws
// only new rows.
func (o *Output) clear() {
	clear(o.rows)
	o.others = nil
	o.total = 0
}

// Closed reports whether a write found a closed pipe. That is a quiet end,
// not an error (S4.5).
func (o *Output) Closed() bool { return o.closed }

// writeOut writes meaningful output once. A closed pipe marks the output
// closed and is not an error; any other write error is returned.
func (o *Output) writeOut(b []byte) error {
	if o.closed || len(b) == 0 {
		return nil
	}
	_, err := o.out.Write(b)
	return o.writeErr(err)
}

// writeErr maps a closed pipe to a quiet nil and remembers it.
func (o *Output) writeErr(err error) error {
	if err == nil {
		return nil
	}
	if IsClosedPipe(err) {
		o.closed = true
		return nil
	}
	return err
}

// IsClosedPipe reports whether err is the end of a pipe whose reader went
// away, as `tool | head` causes.
func IsClosedPipe(err error) bool {
	return errors.Is(err, syscall.EPIPE) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, syscall.ECONNRESET)
}

// decodeProblem validates the members a reader needs before treating a
// record as a problem (T5.10).
func decodeProblem(rec record.Rec) (record.Problem, bool) {
	var p record.Problem
	if err := rec.Decode(&p, 1); err != nil {
		return record.Problem{}, false
	}
	if p.Rule == "" || p.Command == "" || p.Level != record.Error && p.Level != record.Warning {
		return record.Problem{}, false
	}
	return p, true
}

// decodeRecord decodes a record object, keeping numbers as they were
// written (T5.6).
func decodeRecord(raw []byte) (map[string]any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil || m == nil {
		if err == nil {
			err = fmt.Errorf("not a JSON object")
		}
		return nil, err
	}
	return m, nil
}

// lookup follows a dotted path through nested objects.
func lookup(m map[string]any, path string) any {
	if path == "" {
		return nil
	}
	var v any = m
	for _, part := range strings.Split(path, ".") {
		obj, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = obj[part]
	}
	return v
}

// cellValue shows one JSON value in one cleaned line: lists with commas,
// objects as compact JSON, booleans as true or false (T5.5–T5.6).
func cellValue(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case bool:
		if v {
			return "true"
		}
		return "false"
	case json.Number:
		return v.String()
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = cellValue(item)
		}
		return strings.Join(parts, ",")
	default:
		data, err := json.Marshal(v)
		if err != nil {
			return fmt.Sprint(v)
		}
		return string(data)
	}
}
