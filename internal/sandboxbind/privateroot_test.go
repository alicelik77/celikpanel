package sandboxbind

import (
	"reflect"
	"testing"
)

// The mount tables of the R4c2 experiment (17 December 2026), cut to the
// lines that matter: /run (shared), the sandbox root and the binds below it.
const (
	r4cTableBoot = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
`
	r4cTableAlpha170 = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
40 25 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
41 25 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	r4cTablePrivate = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev - tmpfs tmpfs rw
51 50 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
	// right after the recursive bind: the new layer (60) with its copies, the
	// old binds (40, 41) still hanging on /run under it.
	r4cTableBothLayers = `25 1 0:22 / /run rw,nosuid,nodev shared:5 - tmpfs tmpfs rw
40 25 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
41 25 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
60 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw,nosuid,nodev - tmpfs tmpfs rw
61 60 8:1 /var/www/celikpanel/sites/one.example/app /run/celikpanel-sandbox/celikrt-1.service/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
62 60 8:1 /var/www/celikpanel/sites/two.example/app /run/celikpanel-sandbox/celikphp-2/app rw,nosuid,nodev shared:1 - ext4 /dev/sda1 rw
`
)

const r4cRoot = "/run/celikpanel-sandbox"

func TestPlanPrivateRootFollowsTheTable(t *testing.T) {
	cases := []struct {
		name  string
		table string
		want  RootStep
	}{
		{"a boot: no mount point, nothing below", r4cTableBoot, RootBindSelf},
		{"alpha.170 running: no mount point, binds below", r4cTableAlpha170, RootBindSelfRecursive},
		{"already a private mount point", r4cTablePrivate, RootAlreadyPrivate},
		{"a mount point of its own that is shared", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:5 - tmpfs tmpfs rw
`, RootMakePrivate},
		{"a mount point of its own that is a slave", `50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw master:5 - tmpfs tmpfs rw
`, RootMakePrivate},
		{"unbindable is private", `50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw unbindable - tmpfs tmpfs rw
`, RootAlreadyPrivate},
		{"two layers: the top one decides", `50 25 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw shared:5 - tmpfs tmpfs rw
51 50 0:22 /celikpanel-sandbox /run/celikpanel-sandbox rw - tmpfs tmpfs rw
`, RootAlreadyPrivate},
		{"a sibling with the same prefix is not below", `25 1 0:22 / /run rw shared:5 - tmpfs tmpfs rw
70 25 0:22 / /run/celikpanel-sandboxes rw shared:5 - tmpfs tmpfs rw
`, RootBindSelf},
	}
	for _, c := range cases {
		if got := PlanPrivateRoot(ParseMountLines(c.table), r4cRoot); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}

func TestOldLayerNamesOnlyTheHiddenBinds(t *testing.T) {
	if got := OldLayer(ParseMountLines(r4cTableBothLayers), r4cRoot); !reflect.DeepEqual(got,
		[]string{"celikrt-1.service/app", "celikphp-2/app"}) {
		t.Fatalf("old layer %q", got)
	}
	// once the old binds are detached, nothing is hidden
	if got := OldLayer(ParseMountLines(r4cTablePrivate), r4cRoot); len(got) != 0 {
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

func TestParseMountLinesReadsEscapesAndSkipsBrokenLines(t *testing.T) {
	got := ParseMountLines("7 1 0:1 / /mnt/with\\040space rw shared:3 master:2 - tmpfs t rw\nbroken\n8 x 0:1 / /x rw - t t rw\n")
	if len(got) != 1 || got[0].MountPoint != "/mnt/with space" || got[0].ID != 7 || got[0].Parent != 1 ||
		!reflect.DeepEqual(got[0].Optional, []string{"shared:3", "master:2"}) {
		t.Fatalf("parsed %+v", got)
	}
}
