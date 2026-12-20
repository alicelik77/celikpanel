//go:build !linux

package main

import (
	"errors"
	"syscall"
)

func mailCopyProcAttr() *syscall.SysProcAttr { return nil }

func mailCopyFreeBytes(string) (int64, error) {
	return 0, errors.New("free space is read on Linux only")
}
