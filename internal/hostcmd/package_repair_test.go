package hostcmd

import (
	"slices"
	"strings"
	"testing"
)

// dpkg's real words on a server whose package run was cut off while unpacking.
const reinstallOne = `dpkg: error processing package redis-server (--configure):
 package is in a very bad inconsistent state; you should
 reinstall it before attempting configuration
Errors were encountered while processing:
 redis-server
`

func TestPackageManagerReasonKeepsTheWholeSentence(t *testing.T) {
	const want = "dpkg: error processing package redis-server (--configure): package is in a very bad inconsistent state; you should reinstall it before attempting configuration"
	if got := PackageManagerReason([]byte(reinstallOne), PackageManagerReasonLimit); got != want {
		t.Fatalf("reason=%q", got)
	}
}

func TestReadPackageRepair(t *testing.T) {
	const interrupted = "E: dpkg was interrupted, you must manually run 'sudo dpkg --configure -a' to correct the problem."
	const missing = "E: Unmet dependencies. Try 'apt --fix-broken install' with no packages (or specify a solution)."
	two := reinstallOne + strings.ReplaceAll(reinstallOne, "redis-server", "libssl3:amd64")
	for _, test := range []struct{ name, out, reason, command string }{
		{"nothing", "E: Unable to locate package nginx", "", ""},
		{"interrupted", interrupted, "package_manager_interrupted", "sudo dpkg --configure -a"},
		{"interrupted behind a prefix", "package removal failed: exit status 100: " + interrupted, "package_manager_interrupted", "sudo dpkg --configure -a"},
		{"one package", reinstallOne, "package_reinstall_required", "sudo apt-get install --reinstall redis-server"},
		{"several packages, each once", two + two, "package_reinstall_required", "sudo apt-get install --reinstall redis-server libssl3:amd64"},
		{"apt's own words", "E: The package nginx needs to be reinstalled, but I can't find an archive for it.", "package_reinstall_required", "sudo apt-get install --reinstall nginx"},
		{"both", interrupted + "\n" + reinstallOne, "package_reinstall_required", "sudo dpkg --configure -a; sudo apt-get install --reinstall redis-server"},
		{"missing", " dovecot-sieve : Depends: dovecot-core but it is not going to be installed\n" + missing + "\nE: The following information from --solver 3.0 may provide additional context:\n", "package_dependencies_missing", "sudo apt-get install --fix-broken"},
		{"missing, in Turkish", "E: Karşılanmamış bağımlılıklar. Hiçbir paket belirtmeden 'apt --fix-broken install' deneyin.", "package_dependencies_missing", "sudo apt-get install --fix-broken"},
		{"missing and interrupted", interrupted + "\n" + missing, "package_dependencies_missing", "sudo dpkg --configure -a; sudo apt-get install --fix-broken"},
		{"all three", interrupted + "\n" + reinstallOne + missing, "package_dependencies_missing", "sudo dpkg --configure -a; sudo apt-get install --fix-broken"},
		{"a script that names apt's command", "Setting up x ...\nrun apt --fix-broken install later\n", "", ""},
		{"another dpkg error", "dpkg: error processing package nginx (--configure):\n installed nginx package post-installation script subprocess returned error exit status 1\n", "", ""},
		{"a package's own script", "Setting up x ...\nrun dpkg --configure -a later\n", "", ""},
		{"not a package name", strings.ReplaceAll(reinstallOne, "redis-server", "$(reboot)"), "", ""},
	} {
		got := ReadPackageRepair(test.out)
		if got.Reason() != test.reason || got.Command() != test.command || got.Needed() != (test.reason != "") {
			t.Errorf("%s: reason=%q command=%q", test.name, got.Reason(), got.Command())
		}
		if !got.Needed() {
			if got.Sentence() != "" {
				t.Errorf("%s: sentence=%q", test.name, got.Sentence())
			}
			continue
		}
		// What one side writes the other reads back whole.
		if again := ReadPackageRepair(got.Sentence()); again.Command() != got.Command() || again.Reason() != got.Reason() {
			t.Errorf("%s: read back %q", test.name, again.Command())
		}
		// Cut in the middle of the command, no half command is offered.
		cut := ReadPackageRepair(got.Sentence()[:strings.LastIndex(got.Sentence(), "`")])
		if (len(got.Reinstall) > 0 && len(cut.Reinstall) > 0) || (got.Missing && cut.Missing) {
			t.Errorf("%s: a half command was read: %q", test.name, cut.Command())
		}
	}
	if got := ReadPackageRepair(reinstallOne).With([]string{"nginx", "redis-server", "; rm"}); !slices.Equal(got.Reinstall, []string{"redis-server", "nginx"}) {
		t.Errorf("with %v", got.Reinstall)
	}
}
