//go:build !linux

package main

import "errors"

func listFileAccessProcesses() ([]fileAccessProcess, error) {
	return nil, errors.New("sign-in sessions are read only on Linux servers")
}

func killFileAccessProcess(fileAccessProcess, int) error {
	return errors.New("sign-in sessions are ended only on Linux servers")
}
