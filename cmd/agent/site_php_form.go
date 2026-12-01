package main

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's own PHP service, as the Agent reads it (R3-0, 1 Dec 2026).
//
// A later release gives each PHP site a PHP service of its own,
// `celikphp-<id>.service`, which runs the version's FPM program
// (`ExecStart=/usr/sbin/php-fpm<ver> … -y /etc/celikpanel-php/<id>.conf`;
// R3 design addendum §2.2 A). This release writes no such unit; it only
// recognises one: restart-needs counts it as PHP, and a security emergency
// on a PHP version stops the version's per-site services too.
//
// Sitenin kendi PHP hizmeti: bu sürüm onu yazmaz, yalnız tanır.

// perSitePHPUnitDir is where the per-site PHP units live (a test seam).
var perSitePHPUnitDir = services.PerSitePHPUnitFileDir

// perSitePHPServiceFiles reads (R3-0 fix round) whether site `siteID`'s own
// PHP service is still on the server: its unit file and its configuration.
// Both paths come from the site number alone, through this file's and the
// services package's seams, so a request cannot point the read at another
// site's files. It reads only: anything at a path (a file, a link, a folder,
// one that cannot be read) counts as there; only "does not exist" is gone.
func perSitePHPServiceFiles(siteID int) transport.SitePHPServiceFiles {
	unit := services.PerSitePHPUnit(siteID)
	return transport.SitePHPServiceFiles{
		SiteID: siteID, Unit: unit,
		UnitFile:   perSitePHPPathThere(filepath.Join(perSitePHPUnitDir, unit)),
		ConfigFile: perSitePHPPathThere(services.PerSitePHPConfigPath(siteID)),
	}
}

func perSitePHPPathThere(path string) bool {
	_, err := os.Lstat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

// perSitePHPUnitReadCap bounds the read of one unit file.
const perSitePHPUnitReadCap = 64 * 1024

// perSitePHPUnit says whether a unit name (with or without `.service`) is a
// site's own PHP service.
func perSitePHPUnit(name string) bool {
	_, ok := services.PerSitePHPUnitSiteID(name)
	return ok
}

// perSitePHPUnitsOfVersion lists, sorted and without `.service`, the
// per-site PHP units whose unit file starts PHP `version`'s FPM program. It
// reads only: a unit file that is a link, not a regular file or unreadable
// is not counted. The version's program is this host's
// (services.PHPFPMProgram): php-fpm<ver>, or php-fpm where one unversioned
// PHP-FPM is installed.
func perSitePHPUnitsOfVersion(version string) []string {
	entries, err := os.ReadDir(perSitePHPUnitDir)
	if err != nil {
		return nil
	}
	program := services.PHPFPMProgram(version)
	var units []string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, ".service") || !perSitePHPUnit(name) {
			continue
		}
		if perSitePHPUnitProgram(filepath.Join(perSitePHPUnitDir, name)) == program {
			units = append(units, strings.TrimSuffix(name, ".service"))
		}
	}
	sort.Strings(units)
	return units
}

// perSitePHPUnitProgram is the base name of the program the unit file's last
// ExecStart line starts ("" when none can be read).
//
// The form later releases must write (fixed here, fix round 2 Dec 2026): in
// /etc/systemd/system/celikphp-<id>.service, under [Service], exactly one
// line `ExecStart=/usr/sbin/php-fpm<ver> -F -O -y /etc/celikpanel-php/<id>.conf`
// (on a host with one unversioned PHP-FPM its program, /usr/bin/php-fpm),
// with no spaces around "=", and no drop-in that sets ExecStart (drop-ins
// are not read here). With that one line its first and last ExecStart are
// the same. The reader is more tolerant than the form: spaces around "="
// are accepted, systemd's prefixes (-@:+!) are skipped, and of several
// ExecStart lines the last one counts (an empty `ExecStart=` resets the
// list, as in systemd).
func perSitePHPUnitProgram(path string) string {
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	file, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, perSitePHPUnitReadCap))
	if err != nil {
		return ""
	}
	program := ""
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.TrimSpace(key) != "ExecStart" {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) == 0 {
			program = ""
			continue
		}
		program = filepath.Base(strings.TrimLeft(fields[0], "-@:+!"))
	}
	return program
}
