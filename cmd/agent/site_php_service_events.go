package main

import (
	"fmt"
	"log"
	"regexp"
	"sort"
	"strings"
	"sync"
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
//     eight at a time (R3a fix round, L-M2; USR2: graceful, its requests in flight finish within its own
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
// to every site's own service of the version that runs (lab 2 Dec 2026, item
// 9). Since the install section names php<ver>-fpm.service (WantedBy=, 3 Dec
// 2026), that restart, like its start, also starts a stopped site's service
// that is enabled; a disabled one stays stopped.
//
// Sunucunun PHP olayları (eklenti, php.ini) sürümün site hizmetlerine de
// ulaşır: önce ortak hizmet, sonra çalışan her site hizmeti tek tek ve
// nazikçe yeniden yüklenir; biri başarısız olursa diğerleri yine yüklenir.

// perSitePHPVersionUnits lists a version's sites' own PHP services (a seam:
// perSitePHPUnitsOfVersion, which reads their unit files).
var perSitePHPVersionUnits = perSitePHPUnitsOfVersion

// perSitePHPReloadsAtOnce is how many sites' own services a server event
// reloads at the same time (R3a fix round, L-M2): each reload is its own
// service's, so a few at once shorten the event's wait without one site's
// reload waiting for all others.
const perSitePHPReloadsAtOnce = 8

// reloadPerSitePHPServicesOfVersion reloads every running site's own PHP
// service of PHP `version` after the version's server settings changed, at
// most perSitePHPReloadsAtOnce at once. It returns one line per service that
// did not take them (it is then restarted once; a line says what is true
// after that), sorted by unit.
func reloadPerSitePHPServicesOfVersion(version string) []string {
	var (
		mu     sync.Mutex
		failed []string
		wg     sync.WaitGroup
	)
	slots := make(chan struct{}, perSitePHPReloadsAtOnce)
	for _, name := range perSitePHPVersionUnits(version) {
		wg.Add(1)
		slots <- struct{}{}
		go func(name string) {
			defer func() { <-slots; wg.Done() }()
			if why := reloadPerSitePHPServiceForEvent(name); why != "" {
				mu.Lock()
				failed = append(failed, why)
				mu.Unlock()
			}
		}(name)
	}
	wg.Wait()
	sort.Strings(failed)
	return failed
}

// reloadPerSitePHPServiceForEvent reloads one running site's own service
// (restarted once when the reload is refused); "" when it took the settings
// or is stopped (it reads them when it next starts).
func reloadPerSitePHPServiceForEvent(name string) string {
	unit := name + ".service"
	if nodeSiteActive(unit) != "active" {
		return ""
	}
	out, err := appUnitSystemctl(systemctlArgs("reload", unit)...)
	if err == nil {
		return ""
	}
	why := fmt.Sprintf("systemctl reload %s: %v: %s", unit, err, strings.TrimSpace(string(out)))
	resetPerSitePHPStartCount(unit)
	if out, err := appUnitSystemctl(systemctlArgs("restart", unit)...); err != nil {
		why += fmt.Sprintf("; systemctl restart %s: %v: %s; it is not running now (journalctl -u %s says why)", unit, err, strings.TrimSpace(string(out)), name)
	} else {
		why += "; it was restarted instead and runs with the new settings"
	}
	return why
}

// resetPerSitePHPStartCount clears a site's own PHP service's failed state and
// start count just before one of CelikPanel's own restarts of it (R3a third
// fix round, S1). A restart is a start for the unit's start limit (ten in ten
// minutes); the product's own restarts must not use up the limit that stops a
// service whose own start keeps failing, nor meet one that the owner's or the
// packages' restarts of the shared service used up. The limit itself stays.
// Its failure is not the restart's: the restart that follows says what is
// true.
func resetPerSitePHPStartCount(unit string) {
	_, _ = appUnitSystemctl(systemctlArgs("reset-failed", unit)...)
}

// sharedPHPFPMUnit is a version's shared PHP-FPM service (php8.4-fpm).
var sharedPHPFPMUnit = regexp.MustCompile(`^php([0-9]+\.[0-9]+)-fpm$`)

// perSitePHPUnversionedVersion is the installed version where one
// unversioned PHP-FPM service (php-fpm) is installed (a seam).
var perSitePHPUnversionedVersion = phpBinaryVersion

// beforeSharedPHPRestart runs before CelikPanel restarts a version's shared
// PHP-FPM service `name` (R3a third fix round, S1): that restart restarts
// every site's own service of the version (PartOf=), so each of them has its
// start count cleared first. Any other action or service: nothing.
func beforeSharedPHPRestart(name, action string) {
	if action != "restart" {
		return
	}
	version := ""
	if m := sharedPHPFPMUnit.FindStringSubmatch(name); m != nil {
		version = m[1]
	} else if name == "php-fpm" {
		version = perSitePHPUnversionedVersion()
	}
	if version == "" {
		return
	}
	for _, site := range perSitePHPVersionUnits(version) {
		resetPerSitePHPStartCount(site + ".service")
	}
}

// afterPHPServerChange is the step after a change of PHP `version`'s server
// settings succeeded on the shared service: the sites' own services of that
// version take it too. Their failures are logged and never undo the change
// (the shared service and the other sites already have it).
//
// R3a sixth fix round (SF-1): a reload the service refuses is followed by a
// restart, which starts a stopped service; so the step holds the security
// emergency lock's mutex (its callers, the four PHP settings entries, hold no
// lock when they call it): a lock of the version cannot stop a service
// between this step's reading of it running and that restart. A version the
// lock holds never gets here: its shared service is masked, so its reload
// fails and the change is put back before this step.
func afterPHPServerChange(version, what string) {
	defer lockEmergencyForSitePHP()()
	for _, line := range reloadPerSitePHPServicesOfVersion(version) {
		log.Printf("PHP %s %s: a site's own PHP service did not reload: %s", version, what, line)
	}
}
