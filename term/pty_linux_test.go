//go:build linux

package term

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/astr4liteEx/chainkit/record"
)

// openPTY makes a terminal pair of the given width, with output processing
// off so the capture is byte-exact.
func openPTY(t *testing.T, width int) (master, slave *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pty: %v", err)
	}
	if err := unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		master.Close()
		t.Fatalf("unlockpt: %v", err)
	}
	n, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err != nil {
		master.Close()
		t.Fatalf("ptsname: %v", err)
	}
	slave, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", n), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		t.Fatalf("open slave: %v", err)
	}
	t.Cleanup(func() {
		master.Close()
		slave.Close()
	})
	if err := unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 24, Col: uint16(width)}); err != nil {
		t.Fatalf("winsize: %v", err)
	}
	if termios, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS); err == nil {
		termios.Oflag &^= unix.OPOST
		if err := unix.IoctlSetTermios(int(slave.Fd()), unix.TCSETS, termios); err != nil {
			t.Fatalf("termios: %v", err)
		}
	}
	return master, slave
}

func TestDetectEnvironment(t *testing.T) {
	_, slave := openPTY(t, 60)
	env := func(values map[string]string) func(string) string {
		return func(key string) string { return values[key] }
	}
	if got := Detect(slave, env(map[string]string{"TERM": "xterm-256color"})); got != (Style{Mode: Color, Width: 60}) {
		t.Errorf("colour terminal = %+v", got)
	}
	if got := Detect(slave, env(map[string]string{"NO_COLOR": "1"})); got != (Style{Mode: Attributes, Width: 60}) {
		t.Errorf("NO_COLOR = %+v", got)
	}
	if got := Detect(slave, env(map[string]string{"TERM": "dumb", "NO_COLOR": "1"})); got != (Style{Mode: Plain, Width: 60}) {
		t.Errorf("TERM=dumb = %+v", got)
	}
	var pipe bytes.Buffer
	t.Setenv("CLICOLOR_FORCE", "1")
	if got := Detect(&pipe, os.Getenv); got != (Style{Mode: Plain}) {
		t.Errorf("pipe = %+v", got)
	}
}

// TestPTYTableCapture draws a table through a pty of a chosen size (T11.4).
func TestPTYTableCapture(t *testing.T) {
	master, slave := openPTY(t, 60)
	st := Detect(slave, func(string) string { return "" })
	if st.Width != 60 || st.Mode != Color {
		t.Fatalf("detected %+v", st)
	}
	input, err := os.ReadFile("testdata/records.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	output := NewOutput(slave, io.Discard, st, Options{Tables: true, Kinds: demoKinds()})
	for rec, err := range record.Records(bytes.NewReader(input)) {
		if err != nil {
			t.Fatal(err)
		}
		if err := output.WriteRecord(rec); err != nil {
			t.Fatal(err)
		}
	}
	if err := output.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := slave.Close(); err != nil {
		t.Fatal(err)
	}
	got, readErr := io.ReadAll(master)
	if readErr != nil && len(got) == 0 {
		t.Fatal(readErr)
	}
	want, err := os.ReadFile("testdata/records-60-color.golden")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("pty capture mismatch:\ngot  %q\nwant %q", got, want)
	}
}
