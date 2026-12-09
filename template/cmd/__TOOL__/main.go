// Command __TOOL__ is the command-line entry point. Everything testable is
// in internal/app, so main only passes the streams through (style.md S11.3).
package main

import (
	"context"
	"os"

	"__MODULE__/internal/app"
)

func main() {
	os.Exit(app.Run(context.Background(), os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
