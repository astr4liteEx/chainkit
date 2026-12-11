package cli

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"

	"github.com/astr4liteEx/chainkit/extension"
	"github.com/astr4liteEx/chainkit/record"
)

// testTool is a small tool with a noun, a source and ways to fail.
func testTool(t *testing.T) (*Tool, *int) {
	t.Helper()
	ran := 0
	add := &cobra.Command{
		Use:   "add <file>",
		Short: "Add a scan",
		Annotations: map[string]string{
			InputAnnotation:  "xml/example",
			OutputAnnotation: "records",
			RolesAnnotation:  "converter",
			ReadsAnnotation:  "item",
			EmitsAnnotation:  "item,problem",
		},
		RunE: func(*cobra.Command, []string) error { ran++; return nil },
	}
	asset := &cobra.Command{Use: "asset", Short: "Work with assets", RunE: func(*cobra.Command, []string) error { return nil }}
	asset.AddCommand(add)
	read := &cobra.Command{
		Use:   "read <file>",
		Short: "Read items",
		Annotations: map[string]string{
			OutputAnnotation: "records",
			RolesAnnotation:  "source",
		},
		RunE: func(*cobra.Command, []string) error { ran++; return nil },
	}
	problems := &cobra.Command{Use: "problems", Short: "Report problems", RunE: func(*cobra.Command, []string) error { return ErrProblems }}
	unavailable := &cobra.Command{Use: "unavailable", Short: "Cannot work", RunE: func(*cobra.Command, []string) error { return Exit(ExitUnavailable, nil) }}
	usage := &cobra.Command{Use: "usage", Short: "Called wrongly", RunE: func(*cobra.Command, []string) error { return Usagef("bad flag") }}
	return &Tool{
		Name: "fake", Summary: "A fake tool", Version: "v1",
		SchemaVersions: map[string]int{"item": 2},
		Commands:       []*cobra.Command{asset, read, problems, unavailable, usage},
		Globals: func(root *cobra.Command) {
			root.PersistentFlags().String("config", "", "Settings file")
		},
	}, &ran
}

type result struct {
	code           int
	stdout, stderr string
}

func run(t *testing.T, tool *Tool, args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), tool, args, strings.NewReader(""), &stdout, &stderr)
	return result{code, stdout.String(), stderr.String()}
}

func documents(t *testing.T, out string) []map[string]any {
	t.Helper()
	var docs []map[string]any
	for _, line := range strings.Split(strings.TrimSuffix(out, "\n"), "\n") {
		if line == "" {
			continue
		}
		var doc map[string]any
		if err := json.Unmarshal([]byte(line), &doc); err != nil {
			t.Fatalf("not one JSON object: %v: %s", err, line)
		}
		docs = append(docs, doc)
	}
	return docs
}

func TestDescribeBuiltinsAndRoot(t *testing.T) {
	tool, ran := testTool(t)
	root := run(t, tool, "--describe")
	if root.code != 0 || root.stderr != "" {
		t.Fatalf("root describe = %+v", root)
	}
	rootDocs := documents(t, root.stdout)
	if len(rootDocs) != 1 || rootDocs[0]["summary"] != "A fake tool" || rootDocs[0]["version"] != "v1" {
		t.Fatalf("root description = %v", rootDocs)
	}
	action := run(t, tool, "asset", "add", "--describe")
	if action.code != 0 {
		t.Fatalf("action describe = %+v", action)
	}
	docs := documents(t, action.stdout)
	if len(docs) != 1 {
		t.Fatalf("action describe lines = %v", docs)
	}
	doc := docs[0]
	for member, want := range map[string]any{
		"kind": "command", "name": "asset add", "source": "builtin",
		"summary": "Add a scan", "input": "xml/example", "output": "records",
	} {
		if doc[member] != want {
			t.Errorf("%s = %v, want %v", member, doc[member], want)
		}
	}
	if roles, _ := doc["roles"].([]any); !slices.Equal(roles, []any{"converter"}) {
		t.Errorf("roles = %v", doc["roles"])
	}
	if reads, _ := doc["reads"].([]any); !slices.Equal(reads, []any{"item"}) {
		t.Errorf("reads = %v", doc["reads"])
	}
	if emits, _ := doc["emits"].([]any); !slices.Equal(emits, []any{"item", "problem"}) {
		t.Errorf("emits = %v", doc["emits"])
	}
	read := run(t, tool, "read", "--describe")
	readDocs := documents(t, read.stdout)
	if len(readDocs) != 1 || readDocs[0]["usage"] != "fake read <file>" {
		t.Fatalf("top-level usage = %v", readDocs)
	}
	if *ran != 0 {
		t.Fatalf("--describe ran %d commands", *ran)
	}
	if version := run(t, tool, "--describe", "nonesuch"); version.code != ExitUsage {
		t.Fatalf("unknown describe = %+v", version)
	}
}

func TestHelpJSONListsBuiltinsAndExtensions(t *testing.T) {
	tool, _ := testTool(t)
	dir := t.TempDir()
	write(t, dir, "fake-tag", `case "$1" in
--describe) printf '%s\n' '{"summary":"Tag items","roles":["filter"],"reads":["item"]}' ;;
esac`)
	write(t, dir, "fake-old", `case "$1" in
--describe) printf '%s\n' '{"summary":"Old tag","requires":{"schema_versions":{"missing":{"min":1}}}}' ;;
esac`)
	write(t, dir, "fake-asset", `printf 'shadowed\n'`)
	tool.Path = dir

	list := run(t, tool, "help", "--json")
	if list.code != 0 {
		t.Fatalf("help --json = %+v", list)
	}
	docs := documents(t, list.stdout)
	seen := map[string]map[string]any{}
	for _, doc := range docs {
		if doc["kind"] != "command" {
			t.Fatalf("not a command record: %v", doc)
		}
		seen[doc["name"].(string)] = doc
	}
	if seen["asset"] == nil || seen["asset"]["source"] != "builtin" || seen["asset"]["summary"] != "Work with assets" {
		t.Errorf("asset record = %v", seen["asset"])
	}
	if seen["asset add"] == nil || seen["asset add"]["summary"] != "Add a scan" {
		t.Errorf("noun action missing from help --json: %v", seen["asset add"])
	}
	if seen["tag"] == nil || seen["tag"]["source"] != "extension" || seen["tag"]["path"] != filepath.Join(dir, "fake-tag") {
		t.Errorf("tag record = %v", seen["tag"])
	}
	if seen["old"] != nil {
		t.Errorf("incompatible extension listed without --all: %v", seen["old"])
	}
	if seen["asset"] != nil && seen["asset"]["shadowed"] == true {
		t.Errorf("the built-in asset is marked shadowed")
	}
	all := documents(t, run(t, tool, "help", "--json", "--all").stdout)
	byName := map[string]map[string]any{}
	for _, doc := range all {
		byName[doc["name"].(string)] = doc
	}
	if byName["old"] == nil || byName["old"]["incompatible"] != true {
		t.Errorf("incompatible extension = %v", byName["old"])
	}
	if byName["asset"] == nil || byName["asset"]["shadowed"] != true {
		t.Errorf("shadowed extension = %v", byName["asset"])
	}

	text := run(t, tool, "help")
	if text.code != 0 || !strings.Contains(text.stdout, "asset") || !strings.Contains(text.stdout, "tag") {
		t.Errorf("help = %+v", text)
	}
	one := run(t, tool, "help", "asset", "add")
	if one.code != 0 || !strings.Contains(one.stdout, "Add a scan") {
		t.Errorf("help asset add = %+v", one)
	}
	ext := run(t, tool, "help", "tag")
	if ext.code != 0 || !strings.Contains(ext.stdout, "Tag items") || !strings.Contains(ext.stdout, "fake-tag") {
		t.Errorf("help tag = %+v", ext)
	}
	if missing := run(t, tool, "help", "nonesuch"); missing.code != ExitUsage {
		t.Errorf("help nonesuch = %+v", missing)
	}
}

func write(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestVersionAndCompletion(t *testing.T) {
	tool, _ := testTool(t)
	version := run(t, tool, "version", "--json")
	if version.code != 0 {
		t.Fatalf("version = %+v", version)
	}
	docs := documents(t, version.stdout)
	if len(docs) != 1 || docs[0]["kind"] != "version" || docs[0]["version"] != "v1" {
		t.Fatalf("version record = %v", docs)
	}
	versions, _ := docs[0]["schema_versions"].(map[string]any)
	if versions["version"] != float64(1) || versions["item"] != float64(2) {
		t.Errorf("schema versions = %v", versions)
	}
	if flag := run(t, tool, "--version"); flag.code != 0 || flag.stdout != version.stdout {
		t.Errorf("--version = %+v, want %q", flag, version.stdout)
	}

	for _, shell := range shells {
		script := run(t, tool, "completion", shell)
		if script.code != 0 || !strings.Contains(script.stdout, "fake") {
			t.Errorf("completion %s = %+v", shell, script)
		}
	}
	if bad := run(t, tool, "completion", "tcsh"); bad.code != ExitUsage {
		t.Errorf("completion tcsh = %+v", bad)
	}
	completion := run(t, tool, "__complete", "")
	if completion.code != 0 || !strings.Contains(completion.stdout, "asset") || !strings.Contains(completion.stdout, "read") {
		t.Errorf("__complete = %+v", completion)
	}
	nested := run(t, tool, "__complete", "help", "asset", "")
	if nested.code != 0 || !strings.Contains(nested.stdout, "add\n") {
		t.Errorf("help action completion = %+v", nested)
	}

	dir := t.TempDir()
	write(t, dir, "fake-tag", `[ "$1" = __complete ] && printf 'tag-value\tfrom extension\n:4\n'`)
	tool.Path = dir
	ext := run(t, tool, "__complete", "tag", "")
	if ext.code != 0 || !strings.Contains(ext.stdout, "tag-value\tfrom extension") || !strings.HasSuffix(ext.stdout, ":4\n") {
		t.Errorf("extension __complete = %+v", ext)
	}
}

func TestExitCodesAndUsage(t *testing.T) {
	tool, _ := testTool(t)
	tests := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"read", "x"}, ExitOK, ""},
		{[]string{"problems"}, ExitProblems, ""},
		{[]string{"unavailable"}, ExitUnavailable, ""},
		{[]string{"usage"}, ExitUsage, "Run 'fake usage --help' for usage."},
		{[]string{"nonesuch"}, ExitUsage, "unknown command"},
		{nil, ExitUsage, "Usage:"},
	}
	for _, tt := range tests {
		got := run(t, tool, tt.args...)
		if got.code != tt.code || !strings.Contains(got.stderr+got.stdout, tt.want) {
			t.Errorf("%v = %+v, want code %d containing %q", tt.args, got, tt.code, tt.want)
		}
	}
}

func TestOutputProblemsAndJSON(t *testing.T) {
	var out, diag bytes.Buffer
	o := NewOutput(&out, &diag, "fake")
	if err := o.Warnf("a.txt", "readable", 3, "careful"); err != nil {
		t.Fatal(err)
	}
	if err := o.Errorf("b.txt", "valid", 0, "bad"); err != nil {
		t.Fatal(err)
	}
	if o.Errors() != 1 || o.Warnings() != 1 {
		t.Fatalf("counts = %d errors, %d warnings", o.Errors(), o.Warnings())
	}
	docs := documents(t, out.String())
	if len(docs) != 2 || docs[0]["level"] != "warning" || docs[1]["command"] != "fake" {
		t.Fatalf("problem records = %v", docs)
	}
	if !strings.Contains(diag.String(), "fake: a.txt:3: warning: careful") || !strings.Contains(diag.String(), "fake: b.txt: bad") {
		t.Fatalf("problem lines = %q", diag.String())
	}
	raw := `{"kind":"item","x-extra":{"keep":true}}`
	if err := o.WriteRaw([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(out.String(), raw+"\n") {
		t.Fatalf("raw record = %q", out.String())
	}
}

// TestDispatchHelper is the process Run executes the extension from.
func TestDispatchHelper(t *testing.T) {
	if os.Getenv("CHAINKIT_CLI_HELPER") != "1" {
		return
	}
	tool, _ := testTool(t)
	var args []string
	if raw := os.Getenv("CHAINKIT_CLI_ARGS"); raw != "" {
		args = strings.Split(raw, "\x1f")
	}
	tool.Path = os.Getenv("CHAINKIT_CLI_PATH")
	os.Exit(Run(context.Background(), tool, args, os.Stdin, os.Stdout, os.Stderr))
}

func runProcess(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestDispatchHelper$")
	cmd.Env = append(os.Environ(),
		"CHAINKIT_CLI_HELPER=1", "CHAINKIT_CLI_PATH="+dir,
		"CHAINKIT_CLI_ARGS="+strings.Join(args, "\x1f"))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exit *exec.ExitError
	err := cmd.Run()
	if err != nil && !errors.As(err, &exit) {
		t.Fatal(err)
	}
	code := 0
	if exit != nil {
		code = exit.ExitCode()
	}
	return code, stdout.String(), stderr.String()
}

func TestExtensionDispatch(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "fake-tag", `printf 'args=%s\n' "$*"
IFS= read -r line
printf 'stdin=%s\n' "$line"
printf 'bin=%s\n' "$FAKE_BIN"
printf 'stderr=%s\n' "$FAKE_BIN" >&2
exit 7`)
	code, stdout, stderr := runProcess(t, dir, "--config", "tag", "tag", "--x", "a b", "--")
	if code != 7 {
		t.Fatalf("exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "args=--x a b --") || !strings.Contains(stdout, "stdin=\n") {
		t.Errorf("stdout = %q", stdout)
	}
	bin := strings.TrimSpace(strings.TrimPrefix(stdout[strings.Index(stdout, "bin="):], "bin="))
	if !filepath.IsAbs(bin) || !strings.HasSuffix(bin, ".test") {
		t.Errorf("extension FAKE_BIN = %q", bin)
	}
	if !strings.Contains(stderr, "stderr="+bin) {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestDescribeTimeoutIsBounded(t *testing.T) {
	tool, _ := testTool(t)
	tool.DescribeTimeout = 100 * time.Millisecond
	dir := t.TempDir()
	write(t, dir, "fake-slow", `sleep 5; printf '%s\n' '{"summary":"late"}'`)
	tool.Path = dir
	start := time.Now()
	list := run(t, tool, "help", "--json")
	if list.code != 0 || time.Since(start) > 2*time.Second {
		t.Fatalf("help with a slow extension = %+v after %s", list, time.Since(start))
	}
	for _, doc := range documents(t, list.stdout) {
		if doc["name"] == "slow" && doc["summary"] == "late" {
			t.Fatalf("slow extension was not cut off: %v", doc)
		}
	}
}

func TestRunExtensionHookRunsWithoutReplacingTheTestProcess(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "fake-tag", `printf 'args=%s\n' "$*"
IFS= read -r line
printf 'stdin=%s\n' "$line"
printf 'hook-stderr\n' >&2
exit 9`)
	tool, _ := testTool(t)
	tool.Path = dir
	tool.RunExtension = func(ctx context.Context, ext extension.Extension, args, env []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
		cmd := exec.CommandContext(ctx, ext.Path, args...)
		cmd.Env = env
		cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
		err := cmd.Run()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return exit.ExitCode(), nil
		}
		if err != nil {
			return ExitExtensionFailed, err
		}
		return ExitOK, nil
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), tool, []string{"--config", "x", "tag", "--x", "a"}, strings.NewReader("input\n"), &stdout, &stderr)
	if code != 9 || !strings.Contains(stdout.String(), "args=--x a\n") || !strings.Contains(stdout.String(), "stdin=input\n") {
		t.Fatalf("hook dispatch = %d, %q, %q", code, stdout.String(), stderr.String())
	}
	if !strings.Contains(stderr.String(), "hook-stderr") {
		t.Fatalf("hook stderr = %q", stderr.String())
	}

	tool.RunExtension = func(context.Context, extension.Extension, []string, []string, io.Reader, io.Writer, io.Writer) (int, error) {
		return ExitOK, errors.New("cannot start")
	}
	failed := run(t, tool, "tag")
	if failed.code != ExitExtensionFailed || !strings.Contains(failed.stderr, "cannot start") {
		t.Fatalf("hook failure = %+v", failed)
	}
}

func TestIncompatibleAndShadowedExtensions(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "fake-new", `[ "$1" = --describe ] && { printf '%s\n' '{"summary":"New","requires":{"schema_versions":{"item":{"min":2}}}}'; exit 0; }
printf 'new ran\n'`)
	if code, stdout, stderr := runProcess(t, dir, "new"); code != 0 || stdout != "new ran\n" || !strings.Contains(stderr, extension.Trust) {
		t.Errorf("compatible extension = %d, %q, %q", code, stdout, stderr)
	}
	write(t, dir, "fake-old", `[ "$1" = --describe ] && { printf '%s\n' '{"summary":"Old","requires":{"schema_versions":{"missing":{"min":1}}}}'; exit 0; }
printf 'ran\n'`)
	if code, stdout, stderr := runProcess(t, dir, "old"); code != 0 || stdout != "ran\n" || !strings.Contains(stderr, "warning: old may not work") || !strings.Contains(stderr, extension.Trust) {
		t.Errorf("incompatible extension = %d, %q, %q", code, stdout, stderr)
	}
	marker := filepath.Join(dir, "ran")
	write(t, dir, "fake-asset", `[ "$1" = --describe ] && exit 0
touch "`+marker+`"`)
	code, stdout, stderr := runProcess(t, dir, "asset")
	if code != 0 || stdout != "" || stderr != "" {
		t.Errorf("shadowed extension ran = %d, %q, %q", code, stdout, stderr)
	}
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("shadowed extension ran")
	}
}

func TestDecodeDescription(t *testing.T) {
	var desc record.Description
	raw := jsontext.Value(`{"summary":"s","schemas":{"kinds":{"x-a":{"type":"object"}}},"requires":{"format":{"max":2}}}`)
	if err := json.Unmarshal(raw, &desc); err != nil {
		t.Fatal(err)
	}
	if desc.Summary != "s" || len(desc.Schemas) == 0 || len(desc.Requires) == 0 {
		t.Fatalf("description = %+v", desc)
	}
}
