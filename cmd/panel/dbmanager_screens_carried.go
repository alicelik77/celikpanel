//go:build celikpanel_dbmanager_carried

package main

import (
	"embed"
	"io/fs"
)

// dbManagerCarriedScreens is the pinned release's screens/ folder, unchanged
// (docs/DBMANAGER-JOIN-DESIGN.md E.2, slice S2a). make dist verifies the
// release (internal/dbmanagerrelease) and deploy/dbmanager/carry writes the
// folder here before the panel is built with the carrying tag; a build
// without the tag embeds nothing and the door answers DBM_NO_SCREENS.
//
//go:embed dbmanagerscreens
var dbManagerCarriedScreens embed.FS

func init() {
	screens, err := fs.Sub(dbManagerCarriedScreens, "dbmanagerscreens")
	if err != nil {
		panic("the carried database tool screens cannot be read: " + err.Error())
	}
	dbManagerScreens = screens
}
