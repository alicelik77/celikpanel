//go:build !unix

package main

// restrictUmask has nothing to do where there is no umask (development builds).
func restrictUmask() {}

func holdFolder(string) error { return nil }
