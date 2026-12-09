package extension

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/astr4liteEx/chainkit/record"
)

// Answer contains an extension's description, or the reason it is unusable.
type Answer struct {
	Description record.Description
	Err         error
}

// Describer asks extensions for --describe. Env is the complete process
// environment, or nil to inherit it. A zero Timeout uses two seconds.
type Describer struct {
	Env     []string
	Timeout time.Duration
}

// Describe asks concurrently and returns answers keyed by extension name.
func (d Describer) Describe(extensions []Extension) map[string]Answer {
	answers := make([]Answer, len(extensions))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, ext := range extensions {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			answers[i] = d.ask(ext.Path)
		})
	}
	wg.Wait()
	out := make(map[string]Answer, len(extensions))
	for i, ext := range extensions {
		out[ext.Name] = answers[i]
	}
	return out
}

// limitedOutput keeps at most a record's worth of description text and drains
// the rest, so an untrusted extension cannot exhaust memory or block waiting.
type limitedOutput struct {
	buf      bytes.Buffer
	overflow bool
}

func (w *limitedOutput) Write(p []byte) (int, error) {
	n := len(p)
	room := record.MaxLine + 2 - w.buf.Len() // permit CRLF
	if room < len(p) {
		w.overflow = true
		p = p[:max(room, 0)]
	}
	_, _ = w.buf.Write(p)
	return n, nil
}

func (d Describer) ask(path string) Answer {
	timeout := d.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--describe")
	cmd.Env = d.Env
	// A misbehaving extension can leave a descendant holding stdout open.
	// Stop the whole private group at the deadline, not the host's group.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if err == syscall.ESRCH {
			return os.ErrProcessDone
		}
		return err
	}
	cmd.WaitDelay = 100 * time.Millisecond
	var out limitedOutput
	cmd.Stdout = &out
	if err := cmd.Run(); ctx.Err() != nil {
		return Answer{Err: fmt.Errorf("--describe timed out after %v", timeout)}
	} else if err != nil {
		return Answer{Err: fmt.Errorf("--describe failed: %w", err)}
	}
	line := bytes.TrimSuffix(out.buf.Bytes(), []byte("\n"))
	line = bytes.TrimSuffix(line, []byte("\r"))
	if out.overflow || len(line) > record.MaxLine || bytes.ContainsAny(line, "\r\n") {
		return Answer{Err: fmt.Errorf("--describe must print one bounded JSON line")}
	}
	var desc record.Description
	if err := json.Unmarshal(line, &desc); err != nil || strings.TrimSpace(desc.Summary) == "" {
		return Answer{Err: fmt.Errorf("--describe needs an object with a nonempty summary")}
	}
	return Answer{Description: desc}
}
