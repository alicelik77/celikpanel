//go:build !celikpanel_dbmanager_carried

package dbmanagerpin

// current: a build without the carrying tag carries no program.
func current() (Carried, bool) { return Carried{}, false }

// version: a build without the carrying tag carries no release.
func version() string { return "" }
