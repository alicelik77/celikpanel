package main

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// 19 Dec 2026: an installed package the owner put on hold, or marked for
// removal and still installed, counts as installed in every reader that
// shares dpkgStatusInstalled. The lines are dpkg's own words.
func TestDpkgStatusInstalledIsTheFlagAndTheState(t *testing.T) {
	for status, want := range map[string]bool{
		"install ok installed":             true,
		"hold ok installed":                true,
		"deinstall ok installed":           true,
		"purge ok installed":               true,
		"unknown ok installed":             true,
		"  hold ok installed\n":            true,
		"install ok half-configured":       false,
		"install ok unpacked":              false,
		"install ok half-installed":        false,
		"install ok triggers-pending":      false,
		"install reinstreq half-installed": false,
		"hold reinstreq installed":         false,
		"deinstall ok config-files":        false,
		"purge ok not-installed":           false,
		"unknown ok not-installed":         false,
		"":                                 false,
		"install ok":                       false,
		"keep ok installed":                false,
		"install ok installed extra":       false,
	} {
		if got := dpkgStatusInstalled(status); got != want {
			t.Errorf("%q = %v, want %v", status, got, want)
		}
	}
}

// `dpkg-query -W -f '${Status}' NAME` writes one record per architecture with
// nothing between them; one installed record is enough.
func TestDpkgStatusAnswerInstalledReadsRecordsWrittenTogether(t *testing.T) {
	for answer, want := range map[string]bool{
		"install ok installed":                                true,
		"hold ok installed":                                   true,
		"install ok installedhold ok installed":               true,
		"deinstall ok config-fileshold ok installed":          true,
		"install ok half-configuredinstall ok installed":      true,
		"deinstall ok config-filespurge ok config-files":      false,
		"install ok half-configuredinstall ok unpacked":       false,
		"install reinstreq half-installedinstall ok unpacked": false,
		"install ok half-configured":                          false,
		"":                                                    false,
		"dpkg-query: no packages found matching x":            false,
	} {
		if got := dpkgStatusAnswerInstalled(answer); got != want {
			t.Errorf("%q = %v, want %v", answer, got, want)
		}
	}
}

// fakeDpkgQuery is a dpkg-query that prints answer, whatever it is asked.
func fakeDpkgQuery(t *testing.T, answer string) string {
	t.Helper()
	if _, err := os.Stat("/bin/sh"); err != nil {
		t.Skip("needs /bin/sh")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "answer"), []byte(answer), 0o600); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "dpkg-query")
	if err := os.WriteFile(path, []byte("#!/bin/sh\nexec /bin/cat \""+filepath.Join(dir, "answer")+"\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestPackageInstalledForProfileCountsAHeldPackage(t *testing.T) {
	for answer, want := range map[string]bool{
		"hold ok installed":          true,
		"deinstall ok installed":     true,
		"install ok installed":       true,
		"install ok half-configured": false,
		"deinstall ok config-files":  false,
	} {
		profile := hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT,
			Executables: map[string]string{"dpkg-query": fakeDpkgQuery(t, answer)}}
		if got := packageInstalledForProfile(profile, "redis-server"); got != want {
			t.Errorf("%q: installed = %v, want %v", answer, got, want)
		}
	}
}

func TestStrictDiscoveryCountsAHeldPackage(t *testing.T) {
	profile := hostplatform.Profile{PackageManager: hostplatform.PackageManagerAPT,
		Executables: map[string]string{"dpkg-query": fakeDpkgQuery(t,
			"nginx\tinstall ok installed\nfail2ban\thold ok installed\nredis-server:amd64\tdeinstall ok installed\n"+
				"clamav\tinstall ok half-configured\ncertbot\tdeinstall ok config-files\n")}}
	packages, err := hostStrictServiceStateProbe{profile: profile}.InstalledPackages("apt")
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]struct{}{"nginx": {}, "fail2ban": {}, "redis-server": {}}; !reflect.DeepEqual(packages, want) {
		t.Fatalf("packages = %v, want %v", packages, want)
	}
}

func TestDefaultPHPVersionReadsAHeldMetaPackage(t *testing.T) {
	dpkg := fakeDpkgQuery(t, "hold ok installed\tphp8.4-fpm\n")
	t.Setenv("PATH", filepath.Dir(dpkg))
	etc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(etc, "8.4", "fpm"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := phpEtcDir
	phpEtcDir = etc
	t.Cleanup(func() { phpEtcDir = old })
	if got := defaultPHPVersionFromInstalledMetas(); got != "8.4" {
		t.Fatalf("default PHP with a held php-fpm = %q, want 8.4", got)
	}
}

func TestDpkgStatusFileReadersCountAHeldPackage(t *testing.T) {
	status := "Package: unattended-upgrades\nStatus: hold ok installed\nVersion: 2.12\n\n" +
		"Package: php-fpm\nStatus: deinstall ok installed\nVersion: 2:8.4+96\nDepends: php8.4-fpm\n\n" +
		"Package: clamav\nStatus: install ok half-configured\nVersion: 1.4.3\n\n" +
		"Package: postgresql-17\nStatus: hold ok installed\nVersion: 17.6-0+deb13u1\n\n"
	installed, err := parseDpkgStatus(strings.NewReader(status))
	if err != nil {
		t.Fatal(err)
	}
	if len(installed["unattended-upgrades"]) != 1 || len(installed["php-fpm"]) != 1 || installed["clamav"] != nil {
		t.Fatalf("versions = %v", installed)
	}
	moving := movingPackagesFromStatus(strings.NewReader(status), regexp.MustCompile(`^php-fpm$`), `^php[0-9.]+-fpm$`)
	if len(moving) != 1 || moving[0].Exact != "php8.4-fpm" {
		t.Fatalf("moving = %+v", moving)
	}
	states, err := parseDpkgStates(strings.NewReader(status))
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, state := range states {
		if state.Name == "postgresql-17" && state.State == "ii" {
			found = true
		}
		if state.Name == "clamav" {
			t.Fatalf("a half-configured package read as %q", state.State)
		}
	}
	if !found {
		t.Fatalf("a held PostgreSQL package was not read as installed: %+v", states)
	}
}
