//go:build !linux

package main

import "errors"

func confine(string, string, uint64, ...string) error {
	return errors.New("only Linux can do it")
}
