//go:build !linux

package main

// reachFileLock: the reach table exists on Linux only.
func reachFileLock(string) func() { return func() {} }
