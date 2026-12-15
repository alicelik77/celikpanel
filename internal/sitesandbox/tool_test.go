package sitesandbox

import (
	"strings"
	"testing"
)

// R3a second part: a site's tool step (celiktool-<id>.service).

func toolStep() ToolStep { return toolStepFor(fullCaps(257)) }

// toolStepFor is the step with the site's PHP service's profile as the
// service's own render gives it on a host with these capabilities.
func toolStepFor(c Caps) ToolStep {
	service := phpKindProfile()
	service.Level = Assess(c).Level
	return ToolStep{
		Service: service, SiteID: 12, User: "shop_example_com", Group: "shop_example_com", Home: phpKindHome,
		WorkDir: phpKindHome + "/public_html", UMask: "0027",
		ReadOnly: []string{"/var/lib/celikpanel-app-setup/prepend.php"},
		Env:      []string{"PATH=/usr/local/bin:/usr/bin:/bin", "HOME=" + phpKindHome, "LANG=C.UTF-8"},
		Argv:     []string{"/usr/bin/php8.3", "-d", "auto_prepend_file=/var/lib/celikpanel-app-setup/prepend.php", phpKindHome + "/public_html/install.php"},
	}
}

func TestToolUnitNames(t *testing.T) {
	if ToolUnitName(12) != "celiktool-12.service" || !ToolUnit("celiktool-12.service") || !ValidUnitName("celiktool-12.service") {
		t.Fatal("celiktool-12.service")
	}
	for _, name := range []string{"celiktool-012.service", "celiktool-.service", "celiktool-12", "celiktool-1-2.service", "celikphp-12.service"} {
		if ToolUnit(name) {
			t.Errorf("%s taken as a tool step", name)
		}
	}
	if !HomeUnit("celikphp-12.service") || !HomeUnit("celiktool-12.service") || HomeUnit("celikapp-12.service") || HomeUnit("celikcron-12-3.service") {
		t.Fatal("only a site's PHP service and its tool steps bind the whole site home")
	}
	if ValidUnitName("celiktool-012.service") {
		t.Fatal("a tool step's name is the site's number as written")
	}
}

// The step's sandbox is the site's own PHP service's, rendered by the same
// code: every line equal, except its bind source and its umask, then the
// panel folders' view and nothing else. On every pinned systemd, with and
// without the BPF framework, every line passes systemd-run.
func TestToolStepHasThePHPServicesSandboxOnEverySystemd(t *testing.T) {
	for _, version := range transientSystemdVersions {
		for _, caps := range []Caps{fullCaps(version), {SystemdVersion: version, CgroupV2: true}} {
			s := toolStepFor(caps)
			service := s.Service
			if err := service.Validate(); err != nil {
				t.Fatalf("%d: the service's profile: %v", version, err)
			}
			want, err := TransientDirectives(service, caps)
			if err != nil {
				t.Fatalf("%d: %v", version, err)
			}
			got, err := ToolDirectives(s, caps)
			if err != nil {
				t.Fatalf("%d: %v", version, err)
			}
			if len(got) != len(want)+len(ToolPanelFolders)+len(s.ReadOnly) {
				t.Fatalf("%d: %d lines, the service has %d", version, len(got), len(want))
			}
			changed := 0
			for i := range want {
				if got[i] == want[i] {
					continue
				}
				changed++
				switch {
				case want[i] == "BindPaths="+BindSource("celikphp-12.service")+":"+phpKindHome && got[i] == "BindPaths="+BindSource("celiktool-12.service")+":"+phpKindHome:
				case want[i] == "UMask=0022" && got[i] == "UMask=0027":
				default:
					t.Errorf("%d: %q became %q", version, want[i], got[i])
				}
			}
			if changed != 2 {
				t.Errorf("%d: %d lines differ from the service's, not the two the design names", version, changed)
			}
			extra := got[len(want):]
			if extra[0] != "TemporaryFileSystem=/var/lib/celikpanel-wordpress-tools:ro" || extra[1] != "TemporaryFileSystem=/var/lib/celikpanel-app-setup:ro" ||
				extra[2] != "BindReadOnlyPaths=/var/lib/celikpanel-app-setup/prepend.php" {
				t.Errorf("%d: the panel folders' view: %q", version, extra)
			}
			args, err := ToolRunArgs(s, caps)
			if err != nil {
				t.Fatalf("%d: %v", version, err)
			}
			properties := 0
			for _, arg := range args {
				if arg == "--" {
					break
				}
				if line, ok := strings.CutPrefix(arg, "--property="); ok {
					properties++
					if why := TransientPropertyRefusal(line, version); why != "" {
						t.Errorf("systemd %d: --property=%s: %s", version, line, why)
					}
				}
			}
			// Type=exec (R3a fix round, A-M4) and RuntimeMaxSec=, the
			// helper's lines and the sandbox.
			if helper := ToolHelperLines(12, caps); properties != 2+len(helper)+len(got) {
				t.Errorf("%d: %d properties", version, properties)
			}
		}
	}
}

// The step's helper lines are the service's, with the step's own name.
func TestToolHelperLinesAreTheServicesForTheStep(t *testing.T) {
	for _, caps := range []Caps{fullCaps(255), fullCaps(257), {SystemdVersion: 257, CgroupV2: true}} {
		unitLines, pre, post, err := HelperLines(phpKindProfile(), caps)
		if err != nil {
			t.Fatal(err)
		}
		want := strings.ReplaceAll(strings.Join(append(append(unitLines, pre...), post...), "\n"), "celikphp-12", "celiktool-12")
		if got := strings.Join(ToolHelperLines(12, caps), "\n"); got != want {
			t.Errorf("%+v:\n%s\nwant\n%s", caps, got, want)
		}
	}
}

func TestToolRunArgsForm(t *testing.T) {
	caps := fullCaps(257)
	args, err := ToolRunArgs(toolStep(), caps)
	if err != nil {
		t.Fatal(err)
	}
	text := strings.Join(args, "\n")
	for _, want := range []string{
		"--unit=celiktool-12.service", "--uid=shop_example_com", "--gid=shop_example_com",
		"--working-directory=" + phpKindHome + "/public_html", "--wait", "--pipe", "--collect", "--quiet",
		"--setenv=PATH=/usr/local/bin:/usr/bin:/bin", "--property=RuntimeMaxSec=7500",
		// R3a fix round (A-M4): the start job waits for the program's exec.
		"--property=Type=exec",
		"--property=Requires=celikpanel-sitebind@celiktool-12.service", "--property=After=celikpanel-sitebind@celiktool-12.service",
		"--property=Slice=celiksite_12.slice", "--property=UMask=0027",
		// R3a fix round (L-B2): the sites' own helper copy, never HelperPath.
		"--property=ExecStartPre=+" + SiteHelperPath + " " + strings.Join(EgressAddArgs("celiktool-12.service"), " "),
		"--property=InaccessiblePaths=" + withOptional(InaccessiblePaths) + " -" + PHPHiddenBus + " -" + LoginJailsHidden,
	} {
		if !strings.Contains("\n"+text+"\n", "\n"+want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	dash := -1
	for i, arg := range args {
		if arg == "--" {
			dash = i
			break
		}
	}
	if dash < 0 || strings.Join(args[dash+1:], " ") != strings.Join(toolStep().Argv, " ") {
		t.Fatalf("the command: %q", args)
	}
	// The SMTP block's lines come only where it is enforced.
	plainCaps := Caps{SystemdVersion: 257, CgroupV2: true}
	plain, err := ToolRunArgs(toolStepFor(plainCaps), plainCaps)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(plain, "\n"), "egress-add") {
		t.Fatal("an egress line without the BPF framework")
	}
}

func TestToolStepRefusals(t *testing.T) {
	caps := fullCaps(255)
	if _, err := ToolRunArgs(toolStepFor(caps), caps); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*ToolStep){
		"no site":                 func(s *ToolStep) { s.SiteID = 0 },
		"root":                    func(s *ToolStep) { s.User = "root" },
		"root's group":            func(s *ToolStep) { s.Group = "root" },
		"another home":            func(s *ToolStep) { s.Home = "/srv/site" },
		"the sites folder":        func(s *ToolStep) { s.Home = "/var/www/celikpanel/sites" },
		"a staging folder":        func(s *ToolStep) { s.Home = "/var/www/celikpanel/sites/.wordpress-stage-1-x" },
		"a name not canonical":    func(s *ToolStep) { s.Home = "/var/www/celikpanel/sites/Shop.example.com" },
		"work outside home":       func(s *ToolStep) { s.WorkDir = "/var/www/celikpanel/sites/other.example.com/public_html" },
		"work not clean":          func(s *ToolStep) { s.WorkDir = phpKindHome + "/public_html/../../8" },
		"relative program":        func(s *ToolStep) { s.Argv[0] = "php8.3" },
		"program of a site":       func(s *ToolStep) { s.Argv[0] = phpKindHome + "/bin/php" },
		"dollar in a word":        func(s *ToolStep) { s.Argv = append(s.Argv, "$HOME") },
		"NUL in a word":           func(s *ToolStep) { s.Argv = append(s.Argv, "a\x00b") },
		"dollar in env":           func(s *ToolStep) { s.Env = append(s.Env, "X=$PATH") },
		"env without name":        func(s *ToolStep) { s.Env = append(s.Env, "=x") },
		"env newline":             func(s *ToolStep) { s.Env = append(s.Env, "X=a\nb") },
		"read-only outside":       func(s *ToolStep) { s.ReadOnly = []string{"/etc/shadow"} },
		"read-only folder itself": func(s *ToolStep) { s.ReadOnly = []string{"/var/lib/celikpanel-app-setup"} },
		"read-only not clean": func(s *ToolStep) {
			s.ReadOnly = []string{"/var/lib/celikpanel-app-setup/../celikpanel-agent-private/x"}
		},
		"read-only relative":     func(s *ToolStep) { s.ReadOnly = []string{"var/lib/celikpanel-app-setup/x"} },
		"no umask":               func(s *ToolStep) { s.UMask = "" },
		"bad umask":              func(s *ToolStep) { s.UMask = "27" },
		"empty command":          func(s *ToolStep) { s.Argv = nil },
		"another site's service": func(s *ToolStep) { s.Service.SiteID, s.Service.Unit = 13, "celikphp-13.service" },
		"a program's profile":    func(s *ToolStep) { s.Service.Kind = KindNode },
		"the service elsewhere":  func(s *ToolStep) { s.Service.AppDir = phpKindHome + "/public_html" },
		"another account":        func(s *ToolStep) { s.Service.User = "other_example_com" },
		"out of the slice":       func(s *ToolStep) { s.Service.InSlice = false },
		"a full level on less":   func(s *ToolStep) { s.Service.Level = LevelFull; s.Service.SiteID = 12 },
	} {
		s := toolStepFor(caps)
		s.Argv = append([]string(nil), s.Argv...)
		change(&s)
		use := caps
		if name == "a full level on less" {
			use = Caps{SystemdVersion: 255, CgroupV2: true}
		}
		if _, err := ToolRunArgs(s, use); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
