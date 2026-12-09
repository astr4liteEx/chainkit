// Command schema-fixtures loads the shared kind fixtures through the Go types
// and emits each valid case plus its source file for the schema tests.
package main

import (
	"bufio"
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/astr4liteEx/chainkit/record"
)

type loaded struct {
	File   string         `json:"file"`
	Record jsontext.Value `json:"record"`
}

func main() {
	dir := flag.String("dir", filepath.Join("schema", "testdata"), "shared fixture root")
	flag.Parse()
	kinds := map[string]func() record.Record{
		record.KindObservation: func() record.Record { return &record.Observation{} },
		record.KindHost:        func() record.Record { return &record.Host{} },
		record.KindService:     func() record.Record { return &record.Service{} },
		record.KindComponent:   func() record.Record { return &record.Component{} },
	}
	names := make([]string, 0, len(kinds))
	for kind := range kinds {
		names = append(names, kind)
	}
	sort.Strings(names)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()
	for _, kind := range names {
		paths, err := filepath.Glob(filepath.Join(*dir, kind, "valid", "*.json"))
		fail(err)
		sort.Strings(paths)
		if len(paths) == 0 {
			fail(fmt.Errorf("no valid fixtures for %s", kind))
		}
		for _, path := range paths {
			raw, err := os.ReadFile(path)
			fail(err)
			rec := record.Rec{Kind: kind, Raw: raw, Line: 1}
			if rec.Kind != kind {
				fail(fmt.Errorf("%s: kind %q, want %q", path, rec.Kind, kind))
			}
			value := kinds[kind]()
			fail(rec.Decode(value, 1))
			var emitted bytes.Buffer
			fail(record.Emit(&emitted, value))
			line, err := json.Marshal(loaded{File: path, Record: emitted.Bytes()},
				json.Deterministic(true))
			fail(err)
			if _, err := out.Write(append(line, '\n')); err != nil {
				fail(err)
			}
		}
	}
}

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
