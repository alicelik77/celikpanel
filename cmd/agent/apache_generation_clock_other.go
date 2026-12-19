//go:build !linux

package main

// apacheBootOffsetNS: no /proc start times here; a new generation is never
// shown.
func apacheBootOffsetNS() (int64, bool) { return 0, false }
