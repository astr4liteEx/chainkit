package extension

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Extension is an executable named <tool>-<name>.
type Extension struct{ Name, Path string }

// Trust is the one trust statement every host shows beside extensions,
// plugins and chain packs. It is a warning, not a sandbox.
const Trust = "Extensions, plugins and chain packs are trusted code: they run with your permissions. No sandbox is claimed; install and run only code you trust."

var nameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// ValidName reports whether a tool or extension name is safe for lookup.
func ValidName(name string) bool { return nameRE.MatchString(name) }

var ErrNotFound = errors.New("no such extension")

// Discover finds executable extensions, sorted by name. The first executable
// of a name in PATH order wins. A .exe suffix names the same extension as the
// bare file, as it did in the report host. Empty and relative entries are
// ignored.
func Discover(tool, pathList string) ([]Extension, error) {
	if !ValidName(tool) {
		return nil, fmt.Errorf("invalid tool name %q", tool)
	}
	seen := make(map[string]bool)
	var out []Extension
	for _, dir := range dirs(pathList) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			name, ok := strings.CutPrefix(strings.TrimSuffix(entry.Name(), ".exe"), tool+"-")
			if !ok || !ValidName(name) || seen[name] {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			if executable(path) {
				seen[name] = true
				out = append(out, Extension{Name: name, Path: path})
			}
		}
	}
	slices.SortFunc(out, func(a, b Extension) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// Lookup finds one extension without ever resolving a path supplied as a name.
func Lookup(tool, pathList, name string) (Extension, error) {
	if !ValidName(tool) || !ValidName(name) {
		return Extension{}, ErrNotFound
	}
	for _, dir := range dirs(pathList) {
		for _, file := range []string{tool + "-" + name, tool + "-" + name + ".exe"} {
			path := filepath.Join(dir, file)
			if executable(path) {
				return Extension{Name: name, Path: path}, nil
			}
		}
	}
	return Extension{}, ErrNotFound
}

func dirs(pathList string) []string {
	var out []string
	for _, dir := range filepath.SplitList(pathList) {
		if dir != "" && filepath.IsAbs(dir) {
			out = append(out, dir)
		}
	}
	return out
}

func executable(path string) bool {
	info, err := os.Stat(path) // follow links, but never run a directory
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

// Env sets <TOOL>_BIN to the running tool's absolute path. It leaves unrelated
// environment variables untouched, including tool-specific state.
func Env(environ []string, tool, self string) ([]string, error) {
	if !ValidName(tool) || !filepath.IsAbs(self) {
		return nil, fmt.Errorf("tool name must be valid and executable path absolute")
	}
	key := strings.ToUpper(strings.ReplaceAll(tool, "-", "_")) + "_BIN"
	out := make([]string, 0, len(environ)+1)
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if name != key {
			out = append(out, kv)
		}
	}
	return append(out, key+"="+self), nil
}

// Bin gives an extension the host binary to call: the dispatcher's absolute
// path when supplied, or the tool's name on PATH in standalone use.
func Bin(tool string) (string, error) {
	if !ValidName(tool) {
		return "", fmt.Errorf("invalid tool name %q", tool)
	}
	key := strings.ToUpper(strings.ReplaceAll(tool, "-", "_")) + "_BIN"
	if bin := os.Getenv(key); bin != "" {
		return bin, nil
	}
	return tool, nil
}
