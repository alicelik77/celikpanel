//go:build linux

package main

import (
	"github.com/alicelik/celikpanel/internal/fileaccess"
)

// accessStorageNames are the names in an account's file access root the
// account can write in: the jail's temporary folder (root:root 1777). The
// rest is root's (the jail's tools, copied there by root) or the bind of the
// site's folder, which is counted with the site's home.
var accessStorageNames = map[string]bool{"tmp": true}

// measureAccessStorage counts what an account can store in its file access
// root outside the site's folder (review A-S1, 14 December 2026): the jail's
// temporary folder of an account with the command line. The walk is by
// descriptor (tree_walk_linux.go): it never follows a link, never crosses a
// mount (the site's folder bound at <root>/<domain> is never a name it
// enters), and counts a file once. A root that is not there measures 0.
func measureAccessStorage(account, domain string) (int64, error) {
	if !fileaccess.ValidUsername(account) {
		return 0, nil
	}
	return measureAccessStorageIn(fileaccess.ViewRoot(account), domain)
}

// measureAccessStorageIn measures the account-writable names of the root.
func measureAccessStorageIn(root, domain string) (int64, error) {
	return measureTreeBeneath(root, func(name string) bool {
		return name == domain || !accessStorageNames[name]
	})
}
