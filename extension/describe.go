package extension

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/astr4liteEx/chainkit/record"
)

// maxDescribe is the most a --describe answer may write. A description is one
// line with a summary and optional schemas; anything larger is refused before
// it can exhaust the host's memory.
const maxDescribe = 1 << 20

// Answer contains an extension's description, or the reason it is unusable.
type Answer struct {
	Description record.Description
	Err         error
}

// Describer asks extensions for --describe. Env is the complete process
// environment, or nil to inherit it. A zero Timeout uses two seconds.
// CacheFile, when set, remembers an answer until the extension file changes.
type Describer struct {
	Env       []string
	Timeout   time.Duration
	CacheFile string
}

// cached is one remembered answer, for the extension file as it was.
type cached struct {
	ModTime int64              `json:"mod_time"`
	Size    int64              `json:"size"`
	Desc    record.Description `json:"desc"`
}

// Describe asks concurrently and returns answers keyed by extension name.
// A cached answer is reused while the file's modification time and size are
// unchanged; a failed answer is never cached.
func (d Describer) Describe(extensions []Extension) map[string]Answer {
	cache := d.load()
	out := make(map[string]Answer, len(extensions))
	type job struct {
		ext  Extension
		info os.FileInfo
	}
	var todo []job
	for _, ext := range extensions {
		info, err := os.Stat(ext.Path)
		if err != nil {
			out[ext.Name] = Answer{Err: err}
			continue
		}
		if c, ok := cache[ext.Path]; ok && c.ModTime == info.ModTime().UnixNano() && c.Size == info.Size() {
			out[ext.Name] = Answer{Description: c.Desc}
			continue
		}
		todo = append(todo, job{ext, info})
	}
	answers := make([]Answer, len(todo))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 8)
	for i, j := range todo {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			answers[i] = d.ask(j.ext.Path)
		})
	}
	wg.Wait()
	changed := false
	for i, j := range todo {
		out[j.ext.Name] = answers[i]
		if answers[i].Err == nil {
			cache[j.ext.Path] = cached{j.info.ModTime().UnixNano(), j.info.Size(), answers[i].Description}
			changed = true
		}
	}
	if changed {
		d.save(cache)
	}
	return out
}

// limitedOutput keeps at most one bounded description and drains the rest, so
// an untrusted extension cannot exhaust memory or block waiting.
type limitedOutput struct {
	buf      bytes.Buffer
	overflow bool
}

func (w *limitedOutput) Write(p []byte) (int, error) {
	n := len(p)
	room := maxDescribe + 2 - w.buf.Len() // permit CRLF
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
	if out.overflow || len(line) > maxDescribe || bytes.ContainsAny(line, "\r\n") {
		return Answer{Err: fmt.Errorf("--describe must print one bounded JSON line")}
	}
	var desc record.Description
	if err := json.Unmarshal(line, &desc); err != nil || strings.TrimSpace(desc.Summary) == "" {
		return Answer{Err: fmt.Errorf("--describe needs an object with a nonempty summary")}
	}
	return Answer{Description: desc}
}

func (d Describer) load() map[string]cached {
	cache := map[string]cached{}
	if d.CacheFile == "" {
		return cache
	}
	if b, err := os.ReadFile(d.CacheFile); err == nil {
		json.Unmarshal(b, &cache) // a damaged cache is an empty one
	}
	return cache
}

// save writes the cache atomically; a failure only costs the next run some
// time.
func (d Describer) save(cache map[string]cached) {
	if d.CacheFile == "" {
		return
	}
	b, err := json.Marshal(cache)
	if err != nil {
		return
	}
	dir := filepath.Dir(d.CacheFile)
	os.MkdirAll(dir, 0o755)
	tmp, err := os.CreateTemp(dir, ".describe-*")
	if err != nil {
		return
	}
	_, err = tmp.Write(b)
	tmp.Close()
	if err != nil || os.Rename(tmp.Name(), d.CacheFile) != nil {
		os.Remove(tmp.Name())
	}
}
