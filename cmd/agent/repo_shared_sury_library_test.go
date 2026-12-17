package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Beta-1 lab, 17 Dec 2026 (Ubuntu 26.04): another PHP version could not be
// installed from Sury because "php8.3-cli Depends libpcre2-8-0 (>= 10.47)";
// Ubuntu 26.04 ships 10.46-1ubuntu0.1 and Sury 10.49-1+debsuryorg26.04.1+1.
// Under the confinement apt keeps Ubuntu's and gives up. libpcre2-8-0 is now
// on Sury's closed SharedWhenNeeded list: named exactly, confirmed by the
// owner, and only where the distribution's own does not satisfy the version.

// suryStanzas are Sury's lists for one suite: one PHP version's packages,
// the libpcre2 relation of that suite's builds, and the vendor's library.
// The relation sits on the -cli package, as in the lab's apt answer, so the
// walk has to pass through a vendor-only package to find it.
func suryStanzas(php, suffix, pcreAtLeast, extraCLIDepends string) string {
	cliDepends := "php" + php + "-common (= " + php + ".29-1+" + suffix + "), libc6 (>= 2.38), libpcre2-8-0 (>= " + pcreAtLeast + ")"
	if extraCLIDepends != "" {
		cliDepends += ", " + extraCLIDepends
	}
	return fmt.Sprintf(`Package: php%[1]s-fpm
Version: %[1]s.29-1+%[2]s
Depends: php%[1]s-cli, php%[1]s-common (= %[1]s.29-1+%[2]s), libc6 (>= 2.38), systemd | systemd-tmpfiles

Package: php%[1]s-cli
Version: %[1]s.29-1+%[2]s
Depends: %[3]s

Package: php%[1]s-common
Version: %[1]s.29-1+%[2]s
Depends: php-common (>= 2:93~), libc6 (>= 2.38)

Package: php-common
Version: 2:101+%[2]s

Package: libpcre2-8-0
Version: 10.49-1+debsuryorg26.04.1+1
Depends: libc6 (>= 2.38)
`, php, suffix, cliDepends)
}

// suryHost writes a host whose Sury repository is enabled: its source, its
// lists, the distribution's lists and dpkg's status (libpcre2-8-0 is always
// installed: grep and git need it).
func suryHost(t *testing.T, codename, lists, distroFile, distro, status string) {
	t.Helper()
	root := confinementHost(t)
	sourcesDir := filepath.Join(root, "sources")
	if err := os.MkdirAll(sourcesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	restore := aptSourcesListDir
	aptSourcesListDir = sourcesDir
	t.Cleanup(func() { aptSourcesListDir = restore })
	line := "deb https://packages.sury.org/php/ " + codename + " main"
	writeTestFile(t, repoSourcePath("sury"), line+"\n")
	loc, err := parseAptSourceLine(line)
	if err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(root, "lists", loc.listsPrefix()+"_main_binary-amd64_Packages"), lists)
	writeTestFile(t, filepath.Join(root, "lists", distroFile), distro)
	writeTestFile(t, filepath.Join(root, "status"), status)
}

// distroWith is a distribution's list: its libpcre2, libc, php-common and
// its own PHP version.
func distroWith(pcre, libc, phpCommon, phpLine string) string {
	return fmt.Sprintf(`Package: libpcre2-8-0
Version: %s

Package: libc6
Version: %s

Package: php-common
Version: %s

Package: php%s-fpm
Version: %s.0-1

Package: libargon2-1
Version: 0~20190702+dfsg-4build1
`, pcre, libc, phpCommon, phpLine, phpLine)
}

func statusWith(pcre, libc string) string {
	return fmt.Sprintf(`Package: libpcre2-8-0
Status: install ok installed
Version: %s

Package: libc6
Status: install ok installed
Version: %s
`, pcre, libc)
}

const ubuntu2604Lists = "archive.ubuntu.com_ubuntu_dists_resolute_main_binary-amd64_Packages"

func TestUbuntu2604NamesSurysPCRELibraryForAnotherPHPVersion(t *testing.T) {
	suffix := "ubuntu26.04.1+deb.sury.org+1"
	suryHost(t, "resolute", suryStanzas("8.3", suffix, "10.47", ""), ubuntu2604Lists,
		distroWith("10.46-1ubuntu0.1", "2.42-0ubuntu3", "2:96ubuntu1", "8.5"),
		statusWith("10.46-1ubuntu0.1", "2.42-0ubuntu3"))
	got := hostVendorSharedPackageArgs(repoFromCatalogue("sury"), "php8.3-fpm")
	want := []string{"php-common=2:101+" + suffix, "libpcre2-8-0=10.49-1+debsuryorg26.04.1+1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %v, want %v", got, want)
	}
	for _, arg := range got {
		if !validInstallArg(arg) {
			t.Fatalf("%q is not a valid install argument", arg)
		}
	}
	// Ubuntu 26.04's own PHP 8.5 takes nothing from the vendor.
	if got := hostVendorSharedPackageArgs(repoFromCatalogue("sury"), "php8.5-fpm"); len(got) != 0 {
		t.Fatalf("distribution PHP = %v", got)
	}
}

// Debian 13 and Ubuntu 24.04 do not change: Sury's builds for those suites
// are made against the suite's own libpcre2, whose version satisfies them,
// so exactly what was named before (php-common) is named, nothing more.
func TestDebian13AndUbuntu2404KeepTheirOwnPCRELibrary(t *testing.T) {
	for _, c := range []struct {
		name, codename, suffix, php, distroFile, pcre, libc, phpLine string
	}{
		{"debian-13", "trixie", "debsury13+1", "8.3", "deb.debian.org_debian_dists_trixie_main_binary-amd64_Packages", "10.45-1", "2.41-12", "8.4"},
		{"ubuntu-24.04", "noble", "ubuntu24.04.1+deb.sury.org+1", "8.2", "archive.ubuntu.com_ubuntu_dists_noble_main_binary-amd64_Packages", "10.42-4ubuntu2.1", "2.39-0ubuntu8.6", "8.3"},
	} {
		t.Run(c.name, func(t *testing.T) {
			suryHost(t, c.codename, suryStanzas(c.php, c.suffix, "10.22", ""), c.distroFile,
				distroWith(c.pcre, c.libc, "2:93", c.phpLine), statusWith(c.pcre, c.libc))
			got := hostVendorSharedPackageArgs(repoFromCatalogue("sury"), "php"+c.php+"-fpm")
			if want := []string{"php-common=2:101+" + c.suffix}; !reflect.DeepEqual(got, want) {
				t.Fatalf("args = %v, want %v", got, want)
			}
		})
	}
}

func TestAVendorLibraryNotOnTheListIsNeverNamedAndTheRefusalNamesIt(t *testing.T) {
	suffix := "ubuntu26.04.1+deb.sury.org+1"
	suryHost(t, "resolute", suryStanzas("8.3", suffix, "10.47", "libargon2-1 (>= 0~20250101)"), ubuntu2604Lists,
		distroWith("10.46-1ubuntu0.1", "2.42-0ubuntu3", "2:96ubuntu1", "8.5"),
		statusWith("10.46-1ubuntu0.1", "2.42-0ubuntu3"))
	got := hostVendorSharedPackageArgs(repoFromCatalogue("sury"), "php8.3-fpm")
	if want := []string{"php-common=2:101+" + suffix, "libpcre2-8-0=10.49-1+debsuryorg26.04.1+1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a library not on the list was named: %v", got)
	}
	// apt then refuses the whole install before anything is installed, and
	// the refusal names the library it could not meet.
	apt := func(_ context.Context, _ []string, _ string, args ...string) ([]byte, error) {
		return []byte("Reading package lists...\nSome packages could not be installed.\nThe following packages have unmet dependencies:\n" +
			" php8.3-cli : Depends: libargon2-1 (>= 0~20250101) but 0~20190702+dfsg-4build1 is to be installed\n" +
			"E: Unable to correct problems, you have held broken packages.\n"), errors.New("exit status 100")
	}
	_, err := runAptSimulation(context.Background(), apt, "/usr/bin/apt-get", aptInstallArgs(append([]string{"php8.3-fpm"}, got...)))
	var sim *aptSimulationError
	if !errors.As(err, &sim) || sim.Code != aptFailureUnmetDependencies || !reflect.DeepEqual(sim.Packages, []string{"libargon2-1"}) {
		t.Fatalf("err = %#v", err)
	}
	if !strings.HasSuffix(err.Error(), "held broken packages. Unmet dependencies: libargon2-1.") {
		t.Fatalf("the refusal does not name the library: %v", err)
	}
	// The install's own check wraps it in its plain sentence.
	wrapped := checkAptInstallSimulation(context.Background(), apt, "/usr/bin/apt-get", []string{"php8.3-fpm"}, aptInstallArgs([]string{"php8.3-fpm"}), nil)
	if wrapped == nil || !strings.Contains(wrapped.Error(), "so nothing was installed") || !strings.Contains(wrapped.Error(), "Unmet dependencies: libargon2-1.") {
		t.Fatalf("install refusal = %v", wrapped)
	}
}

func TestTheConfirmationSaysSurysPCREIsASystemLibrary(t *testing.T) {
	c := newInstallClassification("apt", []string{"php8.3-fpm", "php-common=2:101+x", "libpcre2-8-0=10.49-1+debsuryorg26.04.1+1"}, []string{"php-fpm"}, []string{"8.3"}, nil)
	c.vendorOf = func(name, version string) string {
		if strings.Contains(version, "sury") || strings.HasSuffix(version, "+x") {
			return "sury"
		}
		return ""
	}
	sim := aptSimulation{
		Installed: []string{"php8.3-fpm", "php-common", "libpcre2-8-0"},
		Upgrades: map[string]aptUpgrade{
			"libpcre2-8-0": {From: "10.46-1ubuntu0.1", To: "10.49-1+debsuryorg26.04.1+1"},
		},
		Versions: map[string]aptUpgrade{"php-common": {To: "2:101+x"}},
	}
	got := map[string]bool{}
	for _, item := range c.classifySimulation(sim) {
		if item.Reason != notableReasonVendorShared || item.Component != "sury" {
			t.Fatalf("item = %+v", item)
		}
		got[item.Package] = item.SystemLibrary
	}
	if !reflect.DeepEqual(got, map[string]bool{"libpcre2-8-0": true, "php-common": false}) {
		t.Fatalf("system libraries = %v", got)
	}
}
