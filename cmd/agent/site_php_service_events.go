package main

import (
	"fmt"
	"log"
	"strings"
)

// The server's own PHP events reach the sites' own PHP services (R3a part 5,
// 2 Dec 2026; R3 design addendum §4 "Extensions and server php.ini").
//
// A site's own PHP service runs the version's FPM program, which reads the
// version's FPM php.ini and conf.d by itself. So an extension switched on or
// off and a change of the version's server php.ini must reach these services
// too, not only the version's shared PHP-FPM service:
//
//   - the shared service is changed, checked and reloaded first, exactly as
//     before; when that fails, the change is put back as before and no site's
//     own service is touched;
//   - then every site's own service of that version that runs is reloaded,
//     one by one (USR2: graceful, its requests in flight finish within its own
//     process_control_timeout). One whose reload is refused is restarted once
//     (graceful too: KillSignal=SIGQUIT). A failure of one never stops the
//     others: each gets its own reload;
//   - a service that is stopped (by the security emergency, by its owner) is
//     left stopped: it reads the server's settings when it next starts;
//   - one that ends up not running is shown in Problems now (the read of the
//     sites' own PHP services, site_php_service_state.go), with who acts and
//     how it starts again; the Agent's log names it here.
//
// A package upgrade, and the package's own trigger when an extension package
// is installed, restart php<ver>-fpm; the unit's PartOf= carries that restart
// to every site's own service of the version that runs (a stopped one stays
// stopped: lab 2 Dec 2026, item 9).
//
// Sunucunun PHP olayları (eklenti, php.ini) sürümün site hizmetlerine de
// ulaşır: önce ortak hizmet, sonra çalışan her site hizmeti tek tek ve
// nazikçe yeniden yüklenir; biri başarısız olursa diğerleri yine yüklenir.

// perSitePHPVersionUnits lists a version's sites' own PHP services (a seam:
// perSitePHPUnitsOfVersion, which reads their unit files).
var perSitePHPVersionUnits = perSitePHPUnitsOfVersion

// reloadPerSitePHPServicesOfVersion reloads every running site's own PHP
// service of PHP `version` after the version's server settings changed. It
// returns one line per service that did not take them (it is then restarted
// once; a line says what is true after that).
func reloadPerSitePHPServicesOfVersion(version string) []string {
	var failed []string
	for _, name := range perSitePHPVersionUnits(version) {
		unit := name + ".service"
		if nodeSiteActive(unit) != "active" {
			continue // stopped: it reads the settings when it next starts
		}
		out, err := appUnitSystemctl(systemctlArgs("reload", unit)...)
		if err == nil {
			continue
		}
		why := fmt.Sprintf("systemctl reload %s: %v: %s", unit, err, strings.TrimSpace(string(out)))
		if out, err := appUnitSystemctl(systemctlArgs("restart", unit)...); err != nil {
			why += fmt.Sprintf("; systemctl restart %s: %v: %s; it is not running now (journalctl -u %s says why)", unit, err, strings.TrimSpace(string(out)), name)
		} else {
			why += "; it was restarted instead and runs with the new settings"
		}
		failed = append(failed, why)
	}
	return failed
}

// afterPHPServerChange is the step after a change of PHP `version`'s server
// settings succeeded on the shared service: the sites' own services of that
// version take it too. Their failures are logged and never undo the change
// (the shared service and the other sites already have it).
func afterPHPServerChange(version, what string) {
	for _, line := range reloadPerSitePHPServicesOfVersion(version) {
		log.Printf("PHP %s %s: a site's own PHP service did not reload: %s", version, what, line)
	}
}
