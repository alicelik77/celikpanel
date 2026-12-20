//go:build linux

package main

import "syscall"

// mailCopyProcAttr: the mail store's tool dies with the Agent (parent-death
// SIGKILL), as the Agent's other launches.
func mailCopyProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
}

// mailCopyFreeBytes is the space left for ordinary users on path's file
// system.
func mailCopyFreeBytes(path string) (int64, error) { return hostFreeBytes(path) }
