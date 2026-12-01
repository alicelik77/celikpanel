package main

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/alicelik/celikpanel/internal/services"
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
var perSitePHPUnitDir = "/etc/systemd/system"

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
// ExecStart= line starts ("" when none can be read).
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
		line = strings.TrimSpace(line)
		value, ok := strings.CutPrefix(line, "ExecStart=")
		if !ok {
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
