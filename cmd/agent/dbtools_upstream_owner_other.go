//go:build !linux

package main

import "os"

// fileOwnerIDs is not known off Linux: the key file then never counts as
// good, so no keyed form is written there.
func fileOwnerIDs(os.FileInfo) (uid, gid uint32, ok bool) { return 0, 0, false }
