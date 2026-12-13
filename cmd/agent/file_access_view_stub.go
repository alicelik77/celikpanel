//go:build !linux

package main

import (
	"errors"

	"github.com/alicelik/celikpanel/internal/fileaccess"
)

var errFileAccessViewLinuxOnly = errors.New("file access is only configured on Linux servers")

func prepareFileAccessViewRoot(fileaccess.Entry, int) error { return errFileAccessViewLinuxOnly }

func removeFileAccessViewRoot(string) error { return errFileAccessViewLinuxOnly }

func removeFileAccessJailDir(string) error { return errFileAccessViewLinuxOnly }

func sameFileAccessDir(string, string) (bool, error) { return false, errFileAccessViewLinuxOnly }

func fileAccessProcessRootIn(string) bool { return true }

func localFileAccessGroupPrivate(uint32, uint32) error { return errFileAccessViewLinuxOnly }
