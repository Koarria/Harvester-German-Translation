//go:build linux

// Linux backend for the offline parity test, not part of the Windows executable.
package main

import (
	"fmt"
	"os"
	"syscall"
)

func noReparse(p string) error {
	s, e := os.Lstat(p)
	if e != nil {
		return e
	}
	if s.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("Symlink nicht unterstuetzt: %s", p)
	}
	return nil
}
func freeBytes(p string) (uint64, error) {
	var s syscall.Statfs_t
	e := syscall.Statfs(p, &s)
	return s.Bavail * uint64(s.Bsize), e
}
func renameNew(src, dst string) error {
	if exists(dst) {
		return fmt.Errorf("Ziel existiert: %s", dst)
	}
	return os.Rename(src, dst)
}
func checkDOSBoxClosed() error { return nil }

func platformMain() int { return runCLI() }
