//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

func noReparse(p string) error {
	ptr, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return e
	}
	a, e := syscall.GetFileAttributes(ptr)
	if e != nil {
		return e
	}
	if a&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return fmt.Errorf("Reparse-Punkt nicht unterstuetzt: %s", p)
	}
	return nil
}
func freeBytes(p string) (uint64, error) {
	ptr, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return 0, e
	}
	var free uint64
	proc := syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")
	r, _, err := proc.Call(uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&free)), 0, 0)
	if r == 0 {
		return 0, err
	}
	return free, nil
}
func renameNew(src, dst string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dst)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
func checkDOSBoxClosed() error {
	snapshot, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return fmt.Errorf("DOSBox-Prozessprüfung fehlgeschlagen: %w", e)
	}
	defer syscall.CloseHandle(snapshot)
	var entry syscall.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	e = syscall.Process32First(snapshot, &entry)
	for e == nil {
		name := strings.ToLower(syscall.UTF16ToString(entry.ExeFile[:]))
		if name == "dosbox.exe" || name == "dosbox_with_debugger.exe" {
			return fmt.Errorf("Bitte alle DOSBox-Instanzen beenden")
		}
		e = syscall.Process32Next(snapshot, &entry)
	}
	if e != syscall.ERROR_NO_MORE_FILES {
		return fmt.Errorf("DOSBox-Prozessprüfung fehlgeschlagen: %w", e)
	}
	return nil
}
