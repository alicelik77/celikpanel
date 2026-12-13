package sandboxbind

import (
	"strings"
	"testing"
)

func TestPlanForShapes(t *testing.T) {
	plan, err := PlanFor("/var/www/celikpanel/sites/shop.example.com/app", 1005)
	if err != nil {
		t.Fatal(err)
	}
	// D-053: the walk starts at the hosting base (root's, private) and opens
	// the sites root (root's, private) and then the home (the site's).
	if plan.Start != "/var/www/celikpanel" || plan.StartUID != 0 || plan.Home != "/var/www/celikpanel/sites/shop.example.com" {
		t.Fatalf("plan = %+v", plan)
	}
	want := []Step{
		{Name: "sites", UID: 0, Private: true},
		{Name: "shop.example.com", UID: 1005},
		{Name: "app", UID: 1005, SameMount: true},
	}
	if len(plan.Steps) != len(want) {
		t.Fatalf("steps = %+v", plan.Steps)
	}
	for i := range want {
		if plan.Steps[i] != want[i] {
			t.Fatalf("step %d = %+v, want %+v", i, plan.Steps[i], want[i])
		}
	}
	svc, err := PlanFor("/var/www/celikpanel/sites/shop.example.com/apps/open-webui", 1005)
	if err != nil || len(svc.Steps) != 4 || svc.Steps[2].Name != "apps" || !svc.Steps[3].SameMount || svc.Steps[3].UID != 1005 {
		t.Fatalf("service app plan = %+v, %v", svc, err)
	}
	// R3a: the site home itself is a folder kind now (a site's own PHP
	// service's); KindFits keeps every other unit from binding it
	// (TestOnlyASitesPHPServiceBindsTheWholeHome).
	for _, bad := range []string{
		"/var/www/celikpanel/sites",
		"/var/www/celikpanel/sites/",
		"/var/www/celikpanel/sites/Shop.example.com/app",
		"/var/www/celikpanel/sites/shop.example.com./app",
		"/var/www/celikpanel/sites/localhost/app",
		"/var/www/celikpanel/sites/10.0.0.1/app",
		"/var/www/celikpanel/sites/.wordpress-stage-1-x/app",
		"/var/www/celikpanel/sites/shop.example.com/app/bin",
		"/var/www/celikpanel/sites/shop.example.com/apps",
		"/var/www/celikpanel/sites/shop.example.com/apps/../app",
		"/var/www/celikpanel/sites/shop.example.com/apps/N8N",
		"/var/www/celikpanel/sites/shop.example.com/web/app",
		"/var/www/celikpanel/sites/shop.example.com/app/",
		"/var/www/celikpanel/subscriptions/3/sites/7/app",
		"/var/www/celikpanel/access/shop_example_com",
		"/etc/app",
		"var/www/celikpanel/sites/shop.example.com/app",
	} {
		if _, err := PlanFor(bad, 1005); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
	if _, err := PlanFor("/var/www/celikpanel/sites/shop.example.com/app", 33); err == nil {
		t.Error("a system account accepted")
	}
}

// Every folder above the site's home is checked root's and private: a walk
// without the private sites step, or one that starts below the base, would
// let another account replace the home or the folder it lives in.
func TestPlanForChecksEveryFolderAboveTheHome(t *testing.T) {
	for _, dir := range []string{
		"/var/www/celikpanel/sites/shop.example.com",
		"/var/www/celikpanel/sites/shop.example.com/public_html",
	} {
		plan, err := PlanFor(dir, 1005)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Start != "/var/www/celikpanel" || plan.StartUID != 0 {
			t.Fatalf("%s: the walk does not start at the root-owned hosting base: %+v", dir, plan)
		}
		if len(plan.Steps) < 2 || plan.Steps[0] != (Step{Name: "sites", UID: 0, Private: true}) {
			t.Fatalf("%s: the sites root is not a root-owned private step: %+v", dir, plan.Steps)
		}
		if plan.Steps[1] != (Step{Name: "shop.example.com", UID: 1005}) {
			t.Fatalf("%s: the home is not the site account's step: %+v", dir, plan.Steps)
		}
		for _, s := range plan.Steps[2:] {
			if s.UID != 1005 || !s.SameMount {
				t.Fatalf("%s: a folder below the home is not the site's on the same mount: %+v", dir, s)
			}
		}
	}
}

func TestRefusalWording(t *testing.T) {
	r := refused(CodeNotReal, "/x/app", "is a link, not a real folder")
	if r.Error() != "/x/app is a link, not a real folder" {
		t.Fatal(r.Error())
	}
	got, ok := AsRefusal(r)
	if !ok || got.Code != CodeNotReal || !strings.Contains(got.Error(), "link") {
		t.Fatal("refusal not found")
	}
}
