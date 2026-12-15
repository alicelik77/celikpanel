package sitesandbox

import (
	"strings"
	"testing"
)

// alpha.169 fix round (S3 (b)): an owner's file is an ordinary owner setting
// only when every key it changes is on DBManagerHarmlessKeys; any other key,
// a sandbox line, a privilege, a limit, a capability or one nobody listed, is
// "protection reduced by your settings" (or breaking), in a template's
// drop-in, the slice's, and an instance's.
func TestDBManagerOnlyTheNamedKeysAreHarmless(t *testing.T) {
	render, err := DBManagerServiceText(fullCaps(257), 2, dbmTestMemory, dbmMariaDBOnly)
	if err != nil {
		t.Fatal(err)
	}
	drop := "/etc/systemd/system/celikpanel-dbmanager@.service.d/x.conf"
	judge := func(text, render string, socket bool) string {
		finding, ok := AssessDBManagerTemplateFile(drop, text, render, false, socket)
		if !ok {
			return "none"
		}
		return finding.Code + ":" + finding.Setting
	}
	reduced := map[string]string{
		"a sandbox line":         "ProtectHome=no",
		"the privileges":         "NoNewPrivileges=no",
		"a lifted memory limit":  "MemoryMax=infinity",
		"the capability set":     "CapabilityBoundingSet=CAP_SYS_ADMIN",
		"an ambient capability":  "AmbientCapabilities=CAP_DAC_OVERRIDE",
		"a key nobody listed":    "SomeKeyNobodyListed=yes",
		"a key of the old lists": "BindPaths=/home",
	}
	for class, line := range reduced {
		key, _, _ := strings.Cut(line, "=")
		if got := judge("[Service]\n"+line+"\n", render, false); got != DBMReducedByOwner+":"+key {
			t.Errorf("%s (%s): %s", class, line, got)
		}
	}
	for _, key := range DBManagerHarmlessKeys {
		if got := judge("[Service]\n"+key+"=5\n", render, false); got != DBMOwnerSetting+":" {
			t.Errorf("the harmless %s: %s", key, got)
		}
	}
	// A harmless key beside one that is not: the file is reduced, by that key.
	if got := judge("[Service]\nNice=5\nMemoryMax=infinity\n", render, false); got != DBMReducedByOwner+":MemoryMax" {
		t.Errorf("a harmless key beside a lifted limit: %s", got)
	}
	// A socket's drop-in: a breaking key closes Open, any other unlisted key
	// is reduced.
	stext, _ := DBManagerSocketText("http")
	if got := judge("[Socket]\nAccept=yes\n", stext, true); got != DBMBreakingSetting+":Accept" {
		t.Errorf("a socket's Accept: %s", got)
	}
	if got := judge("[Socket]\nSocketMode=0666\n", stext, true); got != DBMReducedByOwner+":SocketMode" {
		t.Errorf("a socket's mode: %s", got)
	}
	// The slice's drop-in (set-property): a weight is an owner setting, a
	// lifted limit is reduced.
	slice, err := DBManagerSliceText(4096, 256)
	if err != nil {
		t.Fatal(err)
	}
	if got := judge("[Slice]\nCPUWeight=50\n", slice, false); got != DBMOwnerSetting+":" {
		t.Errorf("the slice's weight: %s", got)
	}
	if got := judge("[Slice]\nMemoryMax=infinity\n", slice, false); got != DBMReducedByOwner+":MemoryMax" {
		t.Errorf("the slice's memory limit lifted: %s", got)
	}
	// An instance's drop-in with a key the reading does not compare.
	show, e := dbmShow(t, fullCaps(257), dbmMariaDBOnly, 7)
	got := AssessDBManagerUnit(DBManagerUnitRead{Unit: DBManagerInstanceUnit(7), Show: show, Expected: e,
		Template: "/etc/systemd/system/" + DBManagerServiceTemplate, TemplateText: render,
		DropIns: map[string]string{drop: "[Service]\nAmbientCapabilities=CAP_DAC_OVERRIDE\n"}})
	if dbmCodes(got) != DBMReducedByOwner+":AmbientCapabilities@"+drop {
		t.Errorf("an instance's capability drop-in: %s", dbmCodes(got))
	}
}
