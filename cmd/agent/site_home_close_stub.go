//go:build !linux

package main

import "os"

// The Agent runs on Linux only; these keep other builds compiling.
func closeSiteHomeToRoot(string) error { return nil }

func removeSiteHomeByWalk(home string) error { return os.RemoveAll(home) }
