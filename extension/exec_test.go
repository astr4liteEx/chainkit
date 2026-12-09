package extension

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestExecHelper(t *testing.T) {
	if os.Getenv("CHAINKIT_EXEC_HELPER") != "1" {
		return
	}
	ext := Extension{Name: "tag", Path: os.Getenv("CHAINKIT_TEST_EXTENSION")}
	if err := Exec(ext, []string{"--help", "--version", "--json", "a b", "--"}, os.Environ()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(126)
	}
}

func TestExecPassesArgumentsStreamsAndExit(t *testing.T) {
	path := script(t, t.TempDir(), "scan-tag", `printf 'arg=%s\n' "$@"
IFS= read -r line
printf 'stdin=%s\n' "$line"
printf 'stderr=%s\n' "$SCAN_BIN" >&2
exit 17`)
	cmd := exec.Command(os.Args[0], "-test.run=^TestExecHelper$")
	cmd.Env = append(os.Environ(), "CHAINKIT_EXEC_HELPER=1", "CHAINKIT_TEST_EXTENSION="+path, "SCAN_BIN=/bin/scan")
	cmd.Stdin = strings.NewReader("hello\n")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exit *exec.ExitError
	if err := cmd.Run(); !errors.As(err, &exit) || exit.ExitCode() != 17 {
		t.Fatalf("exit = %v", err)
	}
	want := "arg=--help\narg=--version\narg=--json\narg=a b\narg=--\nstdin=hello\n"
	if stdout.String() != want || stderr.String() != "stderr=/bin/scan\n" {
		t.Fatalf("stdout %q, stderr %q", stdout.String(), stderr.String())
	}
}

func TestExecRefusesRelativePath(t *testing.T) {
	if err := Exec(Extension{Path: "scan-tag"}, nil, nil); err == nil {
		t.Fatal("a relative path was accepted")
	}
}
