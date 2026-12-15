//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/hostingpath"
)

// removeSiteStagingFolders removes a deleted site's own staging folders that
// an application install kept in the sites root (review A-M6): the
// WordPress and catalogue stages of its domain id (.wordpress-stage-<id>-*,
// .app-stage-<id>-*), each root's 0700, by descriptor (tree_walk_linux.go).
// The sites root then holds site folders only. A name of another id is
// never touched.
func removeSiteStagingFolders(domainID int) error {
	if domainID <= 0 {
		return nil
	}
	sites := hostingpath.SitesRoot()
	entries, err := os.ReadDir(sites)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	id := strconv.Itoa(domainID)
	var failed []string
	for _, entry := range entries {
		name := entry.Name()
		if !siteStagingNameOf(name, id) {
			continue
		}
		if err := removeTreeBeneath(sites, name); err != nil {
			failed = append(failed, fmt.Sprintf("%s: %v", name, err))
		}
	}
	if len(failed) > 0 {
		return fmt.Errorf("staging folders left: %s", strings.Join(failed, "; "))
	}
	return nil
}

// siteStagingNameOf says whether name is a staging folder of the domain id.
func siteStagingNameOf(name, id string) bool {
	for _, prefix := range []string{".wordpress-stage-", ".app-stage-"} {
		if rest, ok := strings.CutPrefix(name, prefix+id+"-"); ok && rest != "" && !strings.Contains(rest, "/") {
			return true
		}
	}
	return false
}
