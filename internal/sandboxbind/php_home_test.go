package sandboxbind

import "testing"

// R3a part 1: the helper's fourth folder kind, the site home itself, which
// only a site's own PHP service binds.
func TestOnlyASitesPHPServiceBindsTheWholeHome(t *testing.T) {
	home, err := PlanFor("/var/www/celikpanel/subscriptions/3/sites/7", 1005)
	if err != nil {
		t.Fatal(err)
	}
	want := []Step{
		{Name: "3", UID: 0, Private: true},
		{Name: "sites", UID: 0, Private: true},
		{Name: "7", UID: 1005},
	}
	if !home.HomeFolder() || home.Home != home.AppDir || len(home.Steps) != len(want) {
		t.Fatalf("home plan = %+v", home)
	}
	for i := range want {
		if home.Steps[i] != want[i] {
			t.Fatalf("step %d = %+v, want %+v", i, home.Steps[i], want[i])
		}
	}
	docroot, err := PlanFor("/var/www/celikpanel/subscriptions/3/sites/7/public_html", 1005)
	if err != nil || docroot.HomeFolder() {
		t.Fatalf("document root plan = %+v, %v", docroot, err)
	}
	if err := KindFits("celikphp-12.service", home); err != nil {
		t.Fatalf("the PHP service may bind the home: %v", err)
	}
	for _, c := range []struct {
		unit string
		plan Plan
	}{
		{"celikphp-12.service", docroot},
		{"celikapp-12.service", home},
		{"celikrt-4.service", home},
		{"celikcron-12-1.service", home},
	} {
		err := KindFits(c.unit, c.plan)
		if r, ok := AsRefusal(err); !ok || r.Code != CodeNotReal {
			t.Errorf("%s binding %s: %v", c.unit, c.plan.AppDir, err)
		}
	}
	if err := KindFits("celikapp-12.service", docroot); err != nil {
		t.Fatalf("a Node.js site binds its document root: %v", err)
	}
	// R3a second part: a site's tool step has its PHP service's view, the
	// whole site home, and only that.
	if err := KindFits("celiktool-12.service", home); err != nil {
		t.Fatalf("the site's tool step may bind the home: %v", err)
	}
	if r, ok := AsRefusal(KindFits("celiktool-12.service", docroot)); !ok || r.Code != CodeNotReal {
		t.Fatal("a tool step bound a folder below the home")
	}
}
