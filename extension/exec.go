package extension

import (
	"fmt"
	"path/filepath"
	"syscall"
)

// Exec replaces the current process with ext. Arguments after the extension
// name and the supplied environment pass through unchanged; the process keeps
// its stdin, stdout and stderr. It returns only if the extension cannot start.
// A terminal renderer may instead run a child to draw its record output.
func Exec(ext Extension, args, env []string) error {
	if !filepath.IsAbs(ext.Path) {
		return fmt.Errorf("extension path must be absolute")
	}
	argv := append([]string{ext.Path}, args...)
	return syscall.Exec(ext.Path, argv, env)
}
