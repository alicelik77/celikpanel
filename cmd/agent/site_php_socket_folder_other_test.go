//go:build !linux

package main

import "github.com/alicelik/celikpanel/internal/sandboxbind"

// removeSocketFolderAsThisTest is the socket folder's removal, which runs only
// on Linux (site_php_socket_folder_test.go has the Linux one).
func removeSocketFolderAsThisTest(root string, siteID int) (string, error) {
	return sandboxbind.RemovePHPSocketFolder(root, siteID)
}
