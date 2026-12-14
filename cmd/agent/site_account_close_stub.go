//go:build !linux

package main

import (
	"errors"
	"syscall"
)

func signalSiteAccountProcess(fileAccessProcess, int, syscall.Signal) error {
	return errors.New("a site account's processes are ended only on Linux servers")
}
