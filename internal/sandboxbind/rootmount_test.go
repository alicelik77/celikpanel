package sandboxbind

import (
	"reflect"
	"testing"
)

// The mount tables of the R4c2 experiment and its correction round (17
// December 2026), cut to the lines that matter: /run (shared:5), the sandbox
// root and the binds below it.
const (
	r4cTableBoot = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
`
	r4cTableAlpha170 = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
40 25 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
41 25 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	// done: the root's own mount (50) shared in a group of its own (7, not
	// /run's 5), the binds on it.
	r4cTableOwnGroup = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev shared:7 - tmpfs tmpfs rw
51 50 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	// a helper killed after the bind onto itself: the new mount is still a
	// peer of /run's group.
	r4cTablePeerOfRun = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
`
	// a helper killed between private and shared (or R4c's first, private
	// form).
	r4cTablePrivate = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev - tmpfs tmpfs rw
51 50 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	// right after the recursive bind: the new layer (60) with its copies, the
	// old binds (40, 41) still hanging on /run under it (a helper killed
	// before the old layer's detach: every bind is on both layers).
	r4cTableBothLayers = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
40 25 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
41 25 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
60 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev shared:7 - tmpfs tmpfs rw
61 60 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
62 60 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	// a helper killed after the first old bind's detach: one site's bind is
	// only on the top layer.
	r4cTableHalfDetached = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
41 25 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
60 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev shared:7 - tmpfs tmpfs rw
61 60 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
62 60 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
)

const r4cRoot = "/run/celikpanel-sandbox"

// TestPlanRootMountFollowsTheTable: every state PlanRootMount knows, read
// from the table (docs/SITE-SANDBOX.md §1a).
func TestPlanRootMountFollowsTheTable(t *testing.T) {
	cases := []struct {
		name  string
		table string
		want  RootStep
	}{
		{"a boot: no mount point, nothing below", r4cTableBoot, RootBindSelf},
		{"alpha.170 running: no mount point, binds below", r4cTableAlpha170, RootBindSelfRecursive},
		{"done: shared in a group of its own", r4cTableOwnGroup, RootInOwnGroup},
		{"killed before the change of propagation: a peer of /run's group", r4cTablePeerOfRun, RootJoinOwnGroup},
		{"killed between the two changes: private", r4cTablePrivate, RootMakeShared},
		{"unbindable counts as private", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw unbindable - tmpfs tmpfs rw
`, RootMakeShared},
		{"a slave", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw master:5 - tmpfs tmpfs rw
`, RootJoinOwnGroup},
		{"shared in its own group but also a slave", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 master:5 - tmpfs tmpfs rw
`, RootJoinOwnGroup},
		{"a parent that is not shared: any group is its own", `25 1 0:22 / /run rw - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, RootInOwnGroup},
		{"a parent outside the table: its own group", `50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, RootInOwnGroup},
		{"killed before the old layer's detach: binds hidden below the top", r4cTableBothLayers, RootRepairHidden},
		{"killed in the middle of the detach", r4cTableHalfDetached, RootRepairHidden},
		{"two layers at the root: the lower one is hidden", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
51 50 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:8 - tmpfs tmpfs rw
`, RootRepairHidden},
		{"a sibling with the same prefix is not below", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
70 25 0:22 / /run/celikpanel-sandboxes rw shared:5 - tmpfs tmpfs rw
`, RootBindSelf},
	}
	for _, c := range cases {
		if got := PlanRootMount(ParseMountLines(c.table), r4cRoot); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

// TestHiddenAndTopOnlyTellARepairableLayerFromALossyOne: a top layer whose
// every bind is also on the hidden layer can be detached (nothing is lost);
// one that alone holds a bind cannot.
func TestHiddenAndTopOnlyTellARepairableLayerFromALossyOne(t *testing.T) {
	both := ParseMountLines(r4cTableBothLayers)
	if got := HiddenBelow(both, r4cRoot); !reflect.DeepEqual(got, []string{r4cRoot + "/celikrt-1.service/app", r4cRoot + "/celikphp-2/app"}) {
		t.Fatalf("hidden %q", got)
	}
	if got := TopOnly(both, r4cRoot); len(got) != 0 {
		t.Fatalf("nothing is only on the top: %q", got)
	}
	half := ParseMountLines(r4cTableHalfDetached)
	if got := HiddenBelow(half, r4cRoot); !reflect.DeepEqual(got, []string{r4cRoot + "/celikphp-2/app"}) {
		t.Fatalf("hidden %q", got)
	}
	if got := TopOnly(half, r4cRoot); !reflect.DeepEqual(got, []string{r4cRoot + "/celikrt-1.service/app"}) {
		t.Fatalf("top only %q", got)
	}
	for _, table := range []string{r4cTableOwnGroup, r4cTablePrivate, r4cTableAlpha170, r4cTableBoot} {
		if got := HiddenBelow(ParseMountLines(table), r4cRoot); len(got) != 0 {
			t.Fatalf("nothing is hidden, got %q in\n%s", got, table)
		}
	}
}

// TestRootInUseSeesAnythingAtOrBelowTheRoot (review B's S1): the views' root
// is made a mount point only when something is mounted at or below it.
func TestRootInUseSeesAnythingAtOrBelowTheRoot(t *testing.T) {
	if RootInUse(ParseMountLines(r4cTableBoot), r4cRoot) {
		t.Fatal("nothing is mounted below the root")
	}
	if !RootInUse(ParseMountLines(r4cTableAlpha170), r4cRoot) || !RootInUse(ParseMountLines(r4cTablePeerOfRun), r4cRoot) {
		t.Fatal("a bind below the root, or the root's own mount, is a use")
	}
	if RootInUse(ParseMountLines(`70 25 0:22 / /run/celikpanel-sandboxes rw - tmpfs t rw
`), r4cRoot) {
		t.Fatal("a sibling with the same prefix is no use")
	}
}

func TestOldLayerNamesOnlyTheHiddenBinds(t *testing.T) {
	if got := OldLayer(ParseMountLines(r4cTableBothLayers), r4cRoot); !reflect.DeepEqual(got,
		[]string{"celikrt-1.service/app", "celikphp-2/app"}) {
		t.Fatalf("old layer %q", got)
	}
	// once the old binds are detached, nothing is hidden
	if got := OldLayer(ParseMountLines(r4cTableOwnGroup), r4cRoot); len(got) != 0 {
		t.Fatalf("nothing should be hidden, got %q", got)
	}
	// a mount inside an old bind goes with it and is not listed on its own;
	// deeper first among the ones that are
	table := ParseMountLines(r4cTableAlpha170 + `42 40 0:30 / /run/celikpanel-sandbox/celikrt-1.service/app/sub rw shared:9 - tmpfs t rw
43 25 0:31 / /run/celikpanel-sandbox/a/b/c rw shared:9 - tmpfs t rw
`)
	if got := OldLayer(table, r4cRoot); !reflect.DeepEqual(got, []string{"a/b/c", "celikrt-1.service/app", "celikphp-2/app"}) {
		t.Fatalf("old layer %q", got)
	}
}

// TestOwnersTopMountTellsTheHelpersLayerFromTheOwnersMount (R4c6, N6): a top
// mount at the root is CelikPanel's only when it shows the root's own folder
// of the device the root lies on; any other mount there is the owner's.
func TestOwnersTopMountTellsTheHelpersLayerFromTheOwnersMount(t *testing.T) {
	cases := []struct {
		name   string
		table  string
		owners bool
	}{
		{"no mount at the root", r4cTableBoot, false},
		{"the helper's layer in its own group", r4cTableOwnGroup, false},
		{"the helper's layer still a peer of /run", r4cTablePeerOfRun, false},
		{"the helper's two layers", r4cTableBothLayers, false},
		{"a helper's layer on a layer of its own", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
51 50 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:8 - tmpfs tmpfs rw
`, false},
		{"a /run that is itself a bind of another folder", `25 1 0:22 /run-real /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /run-real/celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, false},
		{"a root that lies on / itself", `1 0 8:1 / / rw shared:1 - ext4 /dev/sda1 rw
50 1 8:1 /run/celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - ext4 /dev/sda1 rw
`, false},
		{"the owner's tmpfs at the root", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:40 / /run/celikpanel-sandbox rw shared:5 - tmpfs tmpfs rw
`, true},
		{"the owner's bind of another folder of /run", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /elsewhere /run/celikpanel-sandbox rw - tmpfs tmpfs rw
`, true},
		{"a folder of the same name on another device", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 8:1 /celikpanel-sandbox /run/celikpanel-sandbox rw - ext4 /dev/sda1 rw
`, true},
		{"the owner's tmpfs over the helper's layer", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
51 50 0:40 / /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, true},
		{"a layer bound from the owner's tmpfs at the root", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:40 / /run/celikpanel-sandbox rw - tmpfs tmpfs rw
51 50 0:40 / /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, true},
		{"the mount below the root is not in the table", `50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:7 - tmpfs tmpfs rw
`, true},
	}
	for _, c := range cases {
		if _, got := OwnersTopMount(ParseMountLines(c.table), r4cRoot); got != c.owners {
			t.Errorf("%s: owner's %v, want %v", c.name, got, c.owners)
		}
	}
}

func TestParseMountLinesReadsEscapesAndSkipsBrokenLines(t *testing.T) {
	got := ParseMountLines("7 1 0:1 / /mnt/with\\040space rw shared:3 master:2 - tmpfs t rw\nbroken\n8 x 0:1 / /x rw - t t rw\n")
	if len(got) != 1 || got[0].MountPoint != "/mnt/with space" || got[0].ID != 7 || got[0].Parent != 1 ||
		!reflect.DeepEqual(got[0].Optional, []string{"shared:3", "master:2"}) {
		t.Fatalf("parsed %+v", got)
	}
}
