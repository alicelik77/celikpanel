//go:build !linux

package main

import (
	"errors"
	"net"
)

func confine(string, uint64, ...string) error { return errors.New("only Linux can do it") }

func callsRefused() bool { return false }

func keepOpen(net.Listener) (int, error) { return 0, errors.New("only Linux can do it") }
