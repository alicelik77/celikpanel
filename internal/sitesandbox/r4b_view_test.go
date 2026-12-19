package sitesandbox

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/fileaccess"
)

// TestEveryKindThatRunsASiteHidesTheOneListAndBindsItsAccountFiles (R4b, a
// and b): every family of units that runs a site's code or a step with the
// site's account, as a unit file and in the transient form, on every
// supported systemd, with and without the BPF framework, carries exactly the
// one hidden-paths list, right after the account's filtered account files
// bound read-only over /etc/passwd and /etc/group. A scheduled task carries
// the same two lines (TaskDirectives). The database tool's kind does neither.
func TestEveryKindThatRunsASiteHidesTheOneListAndBindsItsAccountFiles(t *testing.T) {
	for _, version := range []int{249, 252, 255, 257, 262} {
		for _, bpf := range []bool{false, true} {
			c := Caps{SystemdVersion: version, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: true}
			for f, renders := range unitFamilyRenders {
				for _, r := range renders {
					var lines []string
					var err error
					account := "shop_example_com"
					switch {
					case r.task:
						account = "shop_example_test"
						lines = TaskDirectives(account, bpf)
					case r.tool:
						lines, err = ToolDirectives(toolStepFor(c), c)
					default:
						p := programProfile()
						if r.kind == KindPHP {
							p = phpKindProfile()
						}
						p.Kind = r.kind
						if r.kind == KindNode {
							p.Port = 3000
						}
						if r.kind != KindPHP {
							p.Unit = f + "-5.service"
						}
						p.Level = Assess(c).Level
						lines, err = render(p, c, r.transient)
					}
					if err != nil {
						t.Fatalf("%s %+v %d: %v", f, r, version, err)
					}
					at := -1
					for i, l := range lines {
						if l == SiteHiddenPathsLine() {
							at = i
						}
					}
					if at < 1 || lines[at-1] != AccountViewLine(account) || hiddenLine(t, f, lines) != SiteHiddenPathsLine() {
						t.Errorf("%s %+v %d bpf=%v: the bind and the one list are not together:\n%s", f, r, version, bpf, strings.Join(lines, "\n"))
					}
				}
			}
		}
	}
	for _, n := range []DBManagerNetwork{{}, {PostgreSQL: true}} {
		for _, l := range dbmLines(t, fullCaps(257), n) {
			if strings.Contains(l, AccountViewRoot) || l == SiteHiddenPathsLine() {
				t.Fatalf("the database tool's kind carries %q", l)
			}
		}
	}
}

// TestTheOneListIsEachPathOnceWithItsDash (R4b, a): every path is absolute,
// carries the "-" of a path that may be missing (a missing one never fails a
// unit), appears once, ends with the logins' folders; the files a site's own
// code needs are not in it.
func TestTheOneListIsEachPathOnceWithItsDash(t *testing.T) {
	seen := map[string]bool{}
	words := strings.Fields(strings.TrimPrefix(SiteHiddenPathsLine(), "InaccessiblePaths="))
	for _, w := range words {
		if !strings.HasPrefix(w, "-/") {
			t.Fatalf("%q has no dash", w)
		}
		if seen[w] {
			t.Fatalf("%q twice", w)
		}
		seen[w] = true
	}
	if words[len(words)-1] != "-"+LoginJailsHidden {
		t.Fatalf("the last word is %q", words[len(words)-1])
	}
	for _, needed := range []string{"/etc/passwd", "/etc/group", "/etc/celikpanel-cron", "/etc/celikpanel-php", "/etc/resolv.conf",
		"/etc/ssl", "/etc/hosts", "/run/systemd/journal", "/run/systemd/notify", "/usr", "/var/www", "/tmp", "/etc/ssh/ssh_config", AccountViewRoot} {
		if seen["-"+needed] {
			t.Fatalf("%s is hidden, but a site's code or task needs it", needed)
		}
	}
	// The reviewed places where a site's account could read other customers'
	// names, written out here (not read from the list under test).
	for _, hidden := range []string{"/etc/nginx", "/etc/apache2", "/var/log", "/etc/postfix", "/etc/postfwd", "/etc/dovecot",
		"/etc/opendkim", "/var/mail", "/etc/letsencrypt", "/etc/bind", "/var/cache/bind", "/etc/named.conf",
		"/var/named", "/etc/powerdns", "/var/lib/powerdns", "/etc/systemd/system", "/run/systemd/transient",
		"/run/systemd/userdb", "/run/dbus", "/etc/ssh/sshd_config.d", "/etc/vsftpd", "/etc/cron.allow",
		"/etc/at.allow", "/etc/passwd-", "/etc/group-", "/var/backups", "/etc/subuid", "/etc/subuid-", "/etc/subgid",
		"/etc/subgid-", "/etc/celikpanel-reach", "/run/celikpanel-reach", "/var/cache/celikpanel",
		"/var/lib/celikpanel-dkim", "/var/lib/celikpanel-site-certificates", "/var/lib/celikpanel-acme",
		"/var/lib/celikpanel-postfwd", "/var/lib/celikpanel-quota-warning", "/var/lib/celikpanel-mail-renewal",
		"/var/lib/celikpanel-imports", "/var/lib/celikpanel-webmail", "/var/spool/postfix", "/run/celikpanel-ftp",
		// The correction round (the reviews' B1(i), B2, S1, L4): systemd's lists
		// of started units and signed-in customers, the certificate copies per
		// domain, the file-access views' root (its mounts name domains).
		"/run/systemd/units", "/run/systemd/sessions", "/run/systemd/users", "/run/utmp", "/etc/ssl/celikpanel",
		fileaccess.AccessRoot()} {
		if !seen["-"+hidden] {
			t.Errorf("%s is not hidden from a site's units", hidden)
		}
	}
}

// alpha170Body is a unit body as alpha.170 rendered it.
func alpha170Body(php bool) string {
	family := append([]string{}, InaccessiblePaths...)
	if php {
		family = append(family, PHPHiddenBus)
	}
	family = append(family, LoginJailsHidden)
	return "[Unit]\nDescription=x\n\n[Service]\nUser=shop_example_com\n" + alpha170CallLines +
		"BindPaths=/run/celikpanel-sandbox/celikrt-5.service/app:/var/www/x\n" +
		"InaccessiblePaths=" + withOptional(family) + "\n" + AddressBlockLine() + "\nSocketBindDeny=any\n"
}

// alpha170CallLines are the call filter lines alpha.170 rendered for every
// site kind, written out here (R5a).
const alpha170CallLines = "SystemCallArchitectures=native\nSystemCallFilter=@system-service\n" +
	"SystemCallFilter=~@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring process_vm_readv process_vm_writev\n" +
	"SystemCallErrorNumber=EPERM\n"

// thisReleasesCallLines are the same lines as this release renders them: the
// io_uring line right after the deny line (R5a), written out here.
const thisReleasesCallLines = "SystemCallArchitectures=native\nSystemCallFilter=@system-service\n" +
	"SystemCallFilter=~@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring process_vm_readv process_vm_writev\n" +
	"SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register\n" +
	"SystemCallErrorNumber=EPERM\n"

// TestTheSiteViewFormBringsAnAlpha170UnitToThisReleasesLines (R4b): the
// in-place form of the units written before R4b is exactly the two lines this
// release renders, at the place it renders them; a second pass changes
// nothing; a unit with another hidden line, another bind over /etc/passwd or
// no single User= is not a form the step changes.
func TestTheSiteViewFormBringsAnAlpha170UnitToThisReleasesLines(t *testing.T) {
	for _, php := range []bool{false, true} {
		next, changed, err := SiteViewForm(alpha170Body(php))
		if err != nil || !changed {
			t.Fatalf("php=%v: %v %v", php, changed, err)
		}
		want := strings.Replace(alpha170Body(php), "\nInaccessiblePaths="+strings.SplitN(strings.SplitN(alpha170Body(php), "\nInaccessiblePaths=", 2)[1], "\n", 2)[0]+"\n",
			"\n"+AccountViewLine("shop_example_com")+"\n"+SiteHiddenPathsLine()+"\n", 1)
		want = strings.Replace(want, alpha170CallLines, thisReleasesCallLines, 1)
		if next != want {
			t.Fatalf("php=%v:\n%s\n--- want\n%s", php, next, want)
		}
		again, changed, err := SiteViewForm(next)
		if err != nil || changed || again != next {
			t.Fatalf("php=%v: a second pass changed it: %v %v", php, changed, err)
		}
	}
	for name, body := range map[string]string{
		"owner's hidden line": strings.Replace(alpha170Body(false), "-/root ", "", 1),
		"other bind":          strings.Replace(alpha170Body(false), "\nInaccessiblePaths=", "\nBindReadOnlyPaths=/srv/mine:/etc/passwd\nInaccessiblePaths=", 1),
		"two users":           strings.Replace(alpha170Body(false), "\nUser=shop_example_com\n", "\nUser=shop_example_com\nUser=other\n", 1),
		"no user":             strings.Replace(alpha170Body(false), "\nUser=shop_example_com\n", "\n", 1),
		"two hidden lines":    alpha170Body(false) + "InaccessiblePaths=-/srv\n",
		// R5a: the call lines must be CelikPanel's.
		"no deny line":         strings.Replace(alpha170Body(false), "SystemCallFilter=~@debug", "SystemCallFilter=~@clock @debug", 1),
		"two deny lines":       alpha170Body(false) + "SystemCallFilter=" + SyscallDeny + "\n",
		"io_uring line astray": alpha170Body(false) + NoIOURingLine + "\n",
	} {
		if _, _, err := SiteViewForm(body); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, _, err := SiteViewForm("[Service]\nUser=a b\nInaccessiblePaths=-/x\n"); !errors.Is(err, ErrSiteViewNoUser) {
		t.Errorf("an account with a space: %v", err)
	}
}

// TestTheProofRefusesARunningUnitWithoutItsAccountFiles (R4b): a running
// unit whose systemd view does not bind the account's filtered files over
// /etc/passwd is refused by name.
func TestTheProofRefusesARunningUnitWithoutItsAccountFiles(t *testing.T) {
	c := Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true}
	for name, p := range siteKindProfiles() {
		show := func(bind string) string {
			var out []string
			for prop, want := range Expected(p, c, p.Unit) {
				value := want.Value
				if len(want.Either) > 0 {
					value = want.Either[0]
				}
				if prop == "BindReadOnlyPaths" {
					value = bind
				} else if want.Contains {
					value = "x " + value
				}
				for _, also := range want.Also {
					value += " " + also
				}
				out = append(out, prop+"="+value)
			}
			return strings.Join(out, "\n")
		}
		in := ProofInput{Unit: p.Unit, Profile: p, Caps: c, Show: show("/srv/mine:/etc/passwd")}
		if got := Prove(in); got.OK || got.Code != ProofProperty || !strings.Contains(got.Detail, "BindReadOnlyPaths") {
			t.Fatalf("%s: proof = %+v", name, got)
		}
		in.Show = show(AccountViewPasswd(p.User) + ":/etc/passwd:ro " + AccountViewGroup(p.User) + ":/etc/group:ro")
		if got := Prove(in); !got.OK {
			t.Fatalf("%s: refused with the files bound: %+v", name, got)
		}
	}
}

// TestASitesOwnPHPServiceHoldsNoPortWhereSystemdEnforcesIt (R4b, d): the
// site's own PHP service listens on its socket only; where systemd enforces
// SocketBindDeny= it may bind no port at all, where it does not the line is
// not written.
func TestASitesOwnPHPServiceHoldsNoPortWhereSystemdEnforcesIt(t *testing.T) {
	for _, bpf := range []bool{false, true} {
		lines, err := Directives(phpKindProfile(), Caps{SystemdVersion: 257, BPFFramework: bpf, CgroupV2: true, NFTSocketCgroup: true})
		if err != nil {
			t.Fatal(err)
		}
		joined := "\n" + strings.Join(lines, "\n") + "\n"
		if strings.Contains(joined, "\nSocketBindDeny=any\n") != bpf || strings.Contains(joined, "SocketBindAllow=") {
			t.Fatalf("bpf=%v: %s", bpf, joined)
		}
	}
}
