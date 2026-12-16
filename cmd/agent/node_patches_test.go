package main

import "testing"

// alpha.107 (D-038 §9): the newest release on each installed Node.js line.
func TestTheNewestPatchOnEachInstalledLineIsSaid(t *testing.T) {
	index := []byte(`[
		{"version":"v24.22.1","lts":"Krypton"},
		{"version":"v22.23.4","lts":"Jod"},
		{"version":"v22.14.0","lts":"Jod"},
		{"version":"v25.9.0","lts":false},
		{"version":"v20.20.2","lts":"Iron"}
	]`)
	patches, err := nodePatchesFrom(index, []string{"22.14.0", "24.22.1", "19.0.0"})
	if err != nil {
		t.Fatal(err)
	}
	if patches[0].Newest != "22.23.4" || !patches[0].Newer || patches[0].LTS != "Jod" {
		t.Fatalf("22 = %+v", patches[0])
	}
	if patches[1].Newer || patches[1].Newest != "24.22.1" {
		t.Fatalf("24 = %+v", patches[1])
	}
	if patches[2].Newest != "" || patches[2].Newer {
		t.Fatalf("19 = %+v", patches[2])
	}
	if !nodeVersionLess("22.9.0", "22.10.0") || nodeVersionLess("22.10.0", "22.9.0") {
		t.Fatal("order")
	}
}

// D-054 (16 December 2026): the panel offers the three newest LTS lines. An
// installed release of a line no longer offered (line 20 here) is still listed
// as installed but is offered no newer patch; an offered line still is.
func TestALineNoLongerOfferedIsOfferedNoNewerPatch(t *testing.T) {
	index := []byte(`[
		{"version":"v26.15.0","lts":"Lithium"},
		{"version":"v24.24.0","lts":"Krypton"},
		{"version":"v22.24.0","lts":"Jod"},
		{"version":"v20.20.2","lts":"Iron"},
		{"version":"v20.19.0","lts":"Iron"}
	]`)
	patches, err := nodePatchesFrom(index, []string{"20.19.0", "22.14.0"})
	if err != nil {
		t.Fatal(err)
	}
	if len(patches) != 2 || patches[0].Installed != "20.19.0" || patches[0].Newer || patches[0].Newest != "" || patches[0].Line != "20" {
		t.Fatalf("20 = %+v", patches)
	}
	if !patches[1].Newer || patches[1].Newest != "22.24.0" {
		t.Fatalf("22 = %+v", patches[1])
	}
}
