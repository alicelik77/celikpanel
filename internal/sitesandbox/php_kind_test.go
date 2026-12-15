package sitesandbox

import (
	"strings"
	"testing"
)

// R3a part 1: the php kind (a site's own PHP service).

const phpKindHome = "/var/www/celikpanel/sites/shop.example.com"

func phpKindProfile() Profile {
	return Profile{Kind: KindPHP, Unit: "celikphp-12.service", User: "shop_example_com", Group: "shop_example_com",
		AppDir: phpKindHome, Level: LevelFull, SiteID: 12, InSlice: true}
}

func TestThePHPKindBindsTheSiteHomeInItsOwnSliceOnly(t *testing.T) {
	if err := phpKindProfile().Validate(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Profile){
		"document root":     func(p *Profile) { p.AppDir = phpKindHome + "/public_html" },
		"sites folder":      func(p *Profile) { p.AppDir = "/var/www/celikpanel/sites" },
		"a staging folder":  func(p *Profile) { p.AppDir = "/var/www/celikpanel/sites/.wordpress-stage-1-x" },
		"not canonical":     func(p *Profile) { p.AppDir = "/var/www/celikpanel/sites/Shop.example.com" },
		"outside the tree":  func(p *Profile) { p.AppDir = "/srv/site" },
		"not in its slice":  func(p *Profile) { p.InSlice = false },
		"another site":      func(p *Profile) { p.SiteID = 13 },
		"limits of its own": func(p *Profile) { p.Limits = Limits{MemoryMB: 512, CPUPercent: 100, Tasks: 64} },
		"a port":            func(p *Profile) { p.Port = 30000 },
		"a runtime":         func(p *Profile) { p.RuntimeDir = RuntimesBase + "/node/22.1.0" },
		"root":              func(p *Profile) { p.User = "root" },
		"another unit":      func(p *Profile) { p.Unit = "celikapp-12.service" },
	} {
		p := phpKindProfile()
		change(&p)
		if err := p.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A celikphp unit is only ever of the php kind.
	node := Profile{Kind: KindNode, Unit: "celikphp-12.service", User: "shop_example_com", Group: "shop_example_com",
		AppDir: phpKindHome + "/public_html", Port: 3001, Level: LevelFull, Limits: Limits{MemoryMB: 512, CPUPercent: 100, Tasks: 64}}
	if err := node.Validate(); err == nil {
		t.Fatal("a Node.js profile took a PHP service's name")
	}
	if !ValidUnitName("celikphp-12.service") || ValidUnitName("celikphp-012.service") || !PHPUnit("celikphp-12.service") || PHPUnit("celikapp-12.service") {
		t.Fatal("unit names")
	}
}

func TestThePHPKindsDirectivesDifferOnlyWhereTheDesignSays(t *testing.T) {
	caps := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	lines, err := Directives(phpKindProfile(), caps)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(lines, "\n") + "\n"
	for _, want := range []string{"UMask=0022", "Slice=celiksite_12.slice", "ProtectProc=invisible", "PrivateTmp=yes",
		"BindPaths=" + BindSource("celikphp-12.service") + ":" + phpKindHome, "SocketBindDeny=any", "ProtectControlGroups=strict"} {
		if !strings.Contains(text, want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	for _, never := range []string{"UMask=0077", "ProcSubset", "MemoryDenyWriteExecute", "NoExecPaths", "PrivatePIDs", "MemoryMax", "CPUQuota", "TasksMax", "MemorySwapMax", "SocketBindAllow"} {
		if strings.Contains(text, never) {
			t.Errorf("the php kind has %s", never)
		}
	}
	expected := Expected(phpKindProfile(), caps, "celikphp-12.service")
	if expected["UMask"].Value != "0022" || expected["ControlGroup"].Value != "/celiksite_12.slice/celikphp-12.service" {
		t.Fatalf("expected %+v", expected)
	}
	for _, never := range []string{"MemoryMax", "TasksMax", "MemorySwapMax", "PrivatePIDs", "ProcSubset", "MemoryDenyWriteExecute"} {
		if _, ok := expected[never]; ok {
			t.Errorf("the proof expects %s of a php unit", never)
		}
	}
}

// R3a fix round (a test both reviews' results owe): a site's own PHP service
// and its tool steps never see the PHP-FPM socket folders (every other
// site's pool, the tools' and webmail's pools) nor the system bus; the
// unit's InaccessiblePaths= line and the transient form a tool step gets
// both carry them. Without /run/php in the list a
// site's code could connect to another account's pool.
func TestThePHPKindHidesThePHPSocketsAndTheSystemBus(t *testing.T) {
	caps := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true}
	unit, err := Directives(phpKindProfile(), caps)
	if err != nil {
		t.Fatal(err)
	}
	transient, err := TransientDirectives(phpKindProfile(), caps)
	if err != nil {
		t.Fatal(err)
	}
	for name, lines := range map[string][]string{"unit": unit, "tool step": transient} {
		hidden := ""
		for _, line := range lines {
			if strings.HasPrefix(line, "InaccessiblePaths=") {
				if hidden != "" {
					t.Fatalf("%s: two InaccessiblePaths= lines", name)
				}
				hidden = " " + strings.TrimPrefix(line, "InaccessiblePaths=") + " "
			}
		}
		for _, want := range []string{"/run/php", "/run/php-fpm", "/run/dbus", "/run/celikpanel"} {
			if !strings.Contains(hidden, " -"+want+" ") {
				t.Errorf("%s: %s is not hidden: %q", name, want, hidden)
			}
		}
	}
	// The other kinds keep the bus (unchanged in this round) and hide /run/php.
	node := inaccessiblePathsOf(KindNode)
	if strings.Contains(" "+strings.Join(node, " ")+" ", " /run/dbus ") || !strings.Contains(" "+strings.Join(node, " ")+" ", " /run/php ") {
		t.Fatalf("node kind hides %v", node)
	}
}

func TestTheEgressGuardReaddsASitesPHPService(t *testing.T) {
	guard := EgressGuardScriptText()
	for _, want := range []string{"'celikphp-*.service'", "|celikphp-[0-9]*.service|", "'celiktool-*.service'", "|celiktool-[0-9]*.service|"} {
		if !strings.Contains(guard, want) {
			t.Errorf("the guard does not take %s", want)
		}
	}
}
