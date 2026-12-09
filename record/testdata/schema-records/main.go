// Command schema-records emits representative shared records for schema tests.
package main

import (
	"encoding/json/jsontext"
	"fmt"
	"os"

	"github.com/astr4liteEx/chainkit/record"
)

func main() {
	values := []record.Record{
		record.Problem{Rule: "input", Level: record.Error, Message: "bad input", Command: "example"},
		record.Command{
			Name: "read", Source: record.SourceExtension,
			Description: record.Description{
				Summary: "Read records", Input: "records", Output: "records",
				Reads: []string{"item"}, Emits: []string{"problem"},
				Roles:    []string{record.RoleFilter},
				Requires: jsontext.Value(`{"schema_versions":{"item":{"min":1}}}`),
			},
		},
		record.VersionInfo{
			Version:        "dev",
			SchemaVersions: map[string]int{"version": 1, "command": 1, "problem": 1, "item": 2},
		},
	}
	for _, value := range values {
		if err := record.Emit(os.Stdout, value); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
