package main

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Beta-1 lab, 17 Dec 2026: the first setup installed PHP-FPM without a
// picked version, so only php-fpm came and WordPress found no MySQL driver.
// A plain install on a server with no PHP now brings the companions of the
// distribution's own version, filtered by what apt offers.

func TestAPlainPHPInstallBringsTheDistributionVersionsCompanions(t *testing.T) {
	php := core.GetManagedServiceByID("php-fpm")
	if php == nil {
		t.Fatal("no php-fpm in the catalogue")
	}
	companions := func(v string) []string {
		var out []string
		for _, tpl := range php.Repo.VersionCompanions {
			out = append(out, strings.ReplaceAll(tpl, "{v}", v))
		}
		return out
	}
	noPHP := func(string) bool { return false }
	offeredExcept := func(missing ...string) func(string) bool {
		return func(name string) bool {
			for _, m := range missing {
				if name == m {
					return false
				}
			}
			return strings.HasPrefix(name, "php")
		}
	}
	for _, c := range []struct {
		name, distro, version string
		available             func(string) bool
		want, skipped         []string
	}{
		{"debian-13", "debian", "13", offeredExcept(), companions("php8.4"), nil},
		{"ubuntu-24.04", "ubuntu", "24.04", offeredExcept(), companions("php8.3"), nil},
		{"ubuntu-26.04", "ubuntu", "26.04", offeredExcept("php8.5-opcache"), companionsWithout(companions("php8.5"), "php8.5-opcache"), []string{"php8.5-opcache"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, skipped := defaultVersionCompanions(php, c.distro, c.version, false, noPHP, c.available)
			if !reflect.DeepEqual(got, c.want) || !reflect.DeepEqual(skipped, c.skipped) {
				t.Fatalf("got %v skipped %v", got, skipped)
			}
			for _, name := range got {
				if !strings.Contains(name, "-mysql") {
					continue
				}
				return
			}
			t.Fatalf("no MySQL driver in %v", got)
		})
	}
	// A server that already has PHP gets nothing more: the component is
	// installed, or the distribution's version is already here.
	if got, _ := defaultVersionCompanions(php, "debian", "13", true, noPHP, offeredExcept()); len(got) != 0 {
		t.Fatalf("installed component = %v", got)
	}
	if got, _ := defaultVersionCompanions(php, "debian", "13", false, func(v string) bool { return v == "8.4" }, offeredExcept()); len(got) != 0 {
		t.Fatalf("PHP 8.4 present = %v", got)
	}
	// Another component, an unknown release and Arch bring nothing.
	if got, _ := defaultVersionCompanions(core.GetManagedServiceByID("postgresql"), "debian", "13", false, noPHP, offeredExcept()); len(got) != 0 {
		t.Fatalf("postgresql = %v", got)
	}
	for _, release := range [][2]string{{"debian", "99"}, {"arch", ""}} {
		if got, _ := defaultVersionCompanions(php, release[0], release[1], false, noPHP, offeredExcept()); len(got) != 0 {
			t.Fatalf("%v = %v", release, got)
		}
	}
}

func companionsWithout(list []string, drop string) []string {
	var out []string
	for _, name := range list {
		if name != drop {
			out = append(out, name)
		}
	}
	return out
}

// The preview asks the package manager about the same list the install
// installs; a picked version is unchanged.
func TestThePreviewOfAPlainPHPInstallSimulatesItsCompanions(t *testing.T) {
	var simulated [][]string
	ops := installPreviewOps{
		family:              "apt",
		installedComponents: func() map[string]bool { return map[string]bool{} },
		installed:           func(string) bool { return false },
		available:           func(name string) bool { return strings.HasPrefix(name, "php8.3-") },
		simulate: func(_ context.Context, packages []string) (aptSimulation, error) {
			simulated = append(simulated, append([]string{}, packages...))
			return aptSimulation{Installed: packages}, nil
		},
		defaultCompanions: func(svc *core.ManagedService) []string {
			offered, _ := defaultVersionCompanions(svc, "debian", "13", false, func(string) bool { return false }, func(string) bool { return true })
			return offered
		},
		lock:   func() bool { return true },
		unlock: func() {},
	}
	run := func(step transport.ServiceInstallPreviewStep) []string {
		simulated = nil
		req := &transport.ServiceInstallPreviewRequest{Steps: []transport.ServiceInstallPreviewStep{step}}
		resp := emptyServiceInstallPreview()
		serviceInstallPreviewWithOps(context.Background(), req, &resp, ops)
		if resp.State != "known" || len(simulated) != 1 {
			t.Fatalf("resp = %+v", resp)
		}
		return simulated[0]
	}
	plain := run(transport.ServiceInstallPreviewStep{ID: "php-fpm"})
	if !slices.Contains(plain, "php-fpm") || !slices.Contains(plain, "php8.4-mysql") || !slices.Contains(plain, "php8.4-opcache") {
		t.Fatalf("plain = %v", plain)
	}
	picked := run(transport.ServiceInstallPreviewStep{ID: "php-fpm", Package: "php8.3-fpm"})
	if slices.Contains(picked, "php8.4-mysql") || !slices.Contains(picked, "php8.3-mysql") {
		t.Fatalf("picked = %v", picked)
	}
	// Another component is unchanged.
	if nginx := run(transport.ServiceInstallPreviewStep{ID: "nginx"}); slices.Contains(nginx, "php8.4-mysql") {
		t.Fatalf("nginx = %v", nginx)
	}
}
