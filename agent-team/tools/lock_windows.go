package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

// No sharing: the OS releases the handle even after an interrupted run.
func lockRegistry(dir string) (*os.File, error) {
	name := filepath.Join(dir, ".team.lock")
	path, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, err
	}
	const sharingViolation = syscall.Errno(32)
	const deleteAccess = 0x10000
	const deleteOnClose = 0x04000000
	deadline := time.Now().Add(30 * time.Second)
	for {
		h, err := syscall.CreateFile(path, syscall.GENERIC_READ|syscall.GENERIC_WRITE|deleteAccess, 0, nil, syscall.OPEN_ALWAYS, deleteOnClose, 0)
		if err == nil {
			return os.NewFile(uintptr(h), name), nil
		}
		if (!errors.Is(err, sharingViolation) && !errors.Is(err, syscall.ERROR_ACCESS_DENIED)) || time.Now().After(deadline) {
			return nil, fmt.Errorf("锁定 %s: %w", name, err)
		}
		time.Sleep(40 * time.Millisecond)
	}
}
