package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// D-055 slice A1a, decision 9: Apache's mod_php is refused always: with the
// Apache component installed and without it, confirmed or not, with or
// without a guard. A package of it already installed (an upgrade) is left to
// the server owner.
func TestModPHPIsRefusedWhetherApacheIsInstalledOrNot(t *testing.T) {
	withPHPVersionsPresent(t, "8.4")
	run := func(_ context.Context, _ []string, _ string, args ...string) ([]byte, error) {
		return []byte("Inst php8.4-common (8.4.29-1~deb13u1 Debian:13 [amd64])\n" +
			"Inst libapache2-mod-php8.4 (8.4.29-1~deb13u1 Debian:13 [amd64])\n" +
			"Inst libapache2-mod-php (2:8.4+96 Debian:13 [all])\n"), nil
	}
	packages := []string{"php"}
	for name, components := range map[string][]string{
		"Apache not installed": {"nginx", "php-fpm"},
		"Apache installed":     {"apache", "php-fpm"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newInstallClassification("apt", packages, components, []string{"8.4"}, nil)
			for _, guard := range map[string]func(aptSimulation) error{
				"no guard":            nil,
				"nothing confirmed":   notableInstallGuard(c, packages, nil),
				"confirmed by name":   notableInstallGuard(c, packages, []string{"libapache2-mod-php8.4", "libapache2-mod-php"}),
				"accepting the setup": notableInstallGuardAccepting(c, packages, []string{"libapache2-mod-php"}, []string{"libapache2-mod-php=2:8.4+96"}),
			} {
				err := checkAptInstallSimulation(context.Background(), run, "/usr/bin/apt-get", packages, aptInstallArgs(packages), guard)
				var refused *packageInstallModPHPRefusal
				if !errors.As(err, &refused) || len(refused.Refused) != 2 {
					t.Fatalf("want the mod_php refusal, got %v", err)
				}
				for _, part := range []string{errCodeInstallModPHPRefused, "libapache2-mod-php8.4", "nothing was installed", "PHP-FPM"} {
					if !strings.Contains(err.Error(), part) {
						t.Fatalf("the refusal lacks %q: %v", part, err)
					}
				}
			}
		})
	}
	// An upgrade of a mod_php the owner installed is not a new install of it.
	upgrade := func(context.Context, []string, string, ...string) ([]byte, error) {
		return []byte("Inst libapache2-mod-php8.4 [8.4.28-1] (8.4.29-1~deb13u1 Debian:13 [amd64])\n"), nil
	}
	err := checkAptInstallSimulation(context.Background(), upgrade, "/usr/bin/apt-get", packages, aptInstallArgs(packages), nil)
	var refused *packageInstallModPHPRefusal
	if errors.As(err, &refused) {
		t.Fatalf("an upgrade of an installed mod_php was refused: %v", err)
	}
}
