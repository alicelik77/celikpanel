package services

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Which form a site's PHP is in (R3-0, 1 Dec 2026).
//
// Until now every PHP site ran as a pool of the distribution's shared PHP-FPM
// service of its version (`php<ver>-fpm`, pool file in its pool directory,
// socket `/run/php/php<ver>-fpm-site<id>.sock`, php_layout.go). A later
// release gives each PHP site a PHP service of its own inside the site's
// limits (R3 design addendum §2.2 option A, §2.6):
//
//   - the unit `celikphp-<id>.service`;
//   - its configuration `/etc/celikpanel-php/<id>.conf` (a `[global]` section
//     and the site's pool section `[site<id>]`);
//   - its socket `/run/celikphp/<id>/php.sock`.
//
// This release only READS that form, so that a server taken back to it from a
// later release keeps serving and showing such sites; nothing here writes it.
// The site's recorded socket (`sites.php_fpm_socket`) is the one source that
// says which form a site is in: SitePHPPlaceOf answers the socket, the unit
// and the configuration file of either form, and no caller derives them by
// itself.
//
// Bir sitenin PHP'sinin hangi biçimde çalıştığını sitenin kayıtlı soketi
// söyler. Bu sürüm yeni biçimi (sitenin kendi PHP hizmeti) yalnız okur; onu
// hiçbir yerde yazmaz.

const (
	// PerSitePHPSocketRoot is the folder of the per-site services' socket
	// folders. R3a second fix round (N-B1, 3 Dec 2026) and alpha.157 seventh
	// fix round (4 Dec 2026): the unit's root prepare step makes root's
	// /run/celikphp/<id> (PerSitePHPSocketFolder, the one folder the unit
	// names writable) and in it fpm, the one folder it gives the site's
	// account; the master binds PerSitePHPListenPath there, and the unit's
	// root lock step publishes the checked socket as PerSitePHPSocketPath in
	// root's /run/celikphp/<id>, the path the web server and the panel's
	// record name. The unit asks systemd for no runtime folder.
	PerSitePHPSocketRoot = "/run/celikphp"
	// PerSitePHPUnitPrefix starts every per-site PHP unit's name.
	PerSitePHPUnitPrefix = "celikphp-"
	// PerSitePHPUnitFileDir is where a later release writes the per-site
	// units' files (R3 design addendum §5.2).
	PerSitePHPUnitFileDir = "/etc/systemd/system"
)

// perSitePHPConfigDir holds the per-site masters' configurations (a variable
// so that tests read a folder of their own).
var perSitePHPConfigDir = "/etc/celikpanel-php"

// PerSitePHPConfigDir is the folder of the per-site PHP configurations.
func PerSitePHPConfigDir() string { return perSitePHPConfigDir }

// SetPerSitePHPConfigDirForTest points the per-site configurations at dir
// (another package's tests); the returned function puts it back.
func SetPerSitePHPConfigDirForTest(dir string) func() {
	previous := perSitePHPConfigDir
	perSitePHPConfigDir = dir
	return func() { perSitePHPConfigDir = previous }
}

// PerSitePHPConfigSiteID reads the site number of a per-site configuration
// path; ok is false for any other path.
func PerSitePHPConfigSiteID(path string) (int, bool) {
	name, found := strings.CutPrefix(path, perSitePHPConfigDir+"/")
	if !found {
		return 0, false
	}
	number, found := strings.CutSuffix(name, ".conf")
	if !found || number == "" || number[0] == '0' || len(number) > 10 {
		return 0, false
	}
	id, err := strconv.Atoi(number)
	if err != nil || id < 1 || PerSitePHPConfigPath(id) != path {
		return 0, false
	}
	return id, true
}

var (
	// The only per-site socket: the fixed folder, a positive site number
	// without leading zeros, `php.sock`. Nothing else is the new form.
	perSitePHPSocketPattern = regexp.MustCompile(`^/run/celikphp/([1-9][0-9]{0,9})/php\.sock$`)
	perSitePHPUnitPattern   = regexp.MustCompile(`^celikphp-([1-9][0-9]{0,9})(?:\.service)?$`)
)

// PerSitePHPSocketPath is the socket of site `siteID`'s own PHP service as
// the web server, the panel's record and every root reader name it: the name
// the unit's root step publishes in root's folder (N-B1).
func PerSitePHPSocketPath(siteID int) string {
	return fmt.Sprintf("%s/%d/php.sock", PerSitePHPSocketRoot, siteID)
}

// PerSitePHPSocketFolder is site `siteID`'s socket folder, root's
// /run/celikphp/<id>: the one path its unit names writable
// (ReadWritePaths=-<it>; alpha.157 seventh fix round), which holds the
// published socket and the account's listening folder.
func PerSitePHPSocketFolder(siteID int) string {
	return fmt.Sprintf("%s/%d", PerSitePHPSocketRoot, siteID)
}

// PerSitePHPListenPath is where the site's own master binds its socket (the
// configuration's `listen =`), in the account's listening folder; nothing but
// the unit's root step reads it there (N-B1).
func PerSitePHPListenPath(siteID int) string {
	return fmt.Sprintf("%s/%d/%s/php.sock", PerSitePHPSocketRoot, siteID, sitesandbox.PHPListenFolder)
}

// PerSitePHPUnit is the systemd unit of site `siteID`'s own PHP service.
func PerSitePHPUnit(siteID int) string {
	return fmt.Sprintf("%s%d.service", PerSitePHPUnitPrefix, siteID)
}

// PerSitePHPConfigPath is the configuration file of site `siteID`'s own PHP
// service.
func PerSitePHPConfigPath(siteID int) string {
	return filepath.Join(perSitePHPConfigDir, strconv.Itoa(siteID)+".conf")
}

// PerSitePHPSocketSiteID reads the site number of a per-site socket; ok is
// false for any other path (the shared form's sockets included).
func PerSitePHPSocketSiteID(socket string) (int, bool) {
	match := perSitePHPSocketPattern.FindStringSubmatch(socket)
	if len(match) != 2 {
		return 0, false
	}
	id, err := strconv.Atoi(match[1])
	return id, err == nil && id > 0
}

// PerSitePHPUnitSiteID reads the site number of a per-site unit name (with or
// without `.service`); ok is false for any other unit.
func PerSitePHPUnitSiteID(unit string) (int, bool) {
	match := perSitePHPUnitPattern.FindStringSubmatch(unit)
	if len(match) != 2 {
		return 0, false
	}
	id, err := strconv.Atoi(match[1])
	return id, err == nil && id > 0
}

// SitePHPPlace is where one site's PHP runs: its form, the socket the web
// server names, the systemd unit that serves it and the file CelikPanel reads
// its pool from (the shared form's pool file, or the per-site configuration).
type SitePHPPlace struct {
	SiteID     int
	Form       string
	PoolName   string
	Socket     string
	Unit       string
	ConfigPath string
}

// PerSite says whether the site's PHP runs in a service of its own.
func (p SitePHPPlace) PerSite() bool { return p.Form == transport.SitePHPFormPerSite }

// SitePHPPlaceOf answers the place of site `siteID` from its record: its PHP
// version and its recorded socket. A recorded per-site socket of another site
// is an error (a record that names another site's service is never read as
// this site's). Any other recorded socket, or none, is the shared form; its
// socket is the recorded one, or this host's shared socket when none is
// recorded.
func SitePHPPlaceOf(siteID int, version, recordedSocket string) (SitePHPPlace, error) {
	if siteID < 1 {
		return SitePHPPlace{}, fmt.Errorf("a positive site identity is required")
	}
	poolName := sitePoolName(siteID)
	recorded := strings.TrimSpace(recordedSocket)
	if strings.HasPrefix(recorded, PerSitePHPSocketRoot+"/") {
		id, ok := PerSitePHPSocketSiteID(recorded)
		if !ok {
			return SitePHPPlace{}, fmt.Errorf("the recorded PHP socket of site %d is not a PHP service socket CelikPanel knows", siteID)
		}
		if id != siteID {
			return SitePHPPlace{}, fmt.Errorf("the recorded PHP socket of site %d names the PHP service of site %d", siteID, id)
		}
		return SitePHPPlace{
			SiteID: siteID, Form: transport.SitePHPFormPerSite, PoolName: poolName,
			Socket: PerSitePHPSocketPath(siteID), Unit: PerSitePHPUnit(siteID), ConfigPath: PerSitePHPConfigPath(siteID),
		}, nil
	}
	place := SitePHPPlace{SiteID: siteID, Form: transport.SitePHPFormShared, PoolName: poolName, Socket: recorded}
	if ValidatePHPVersion(version) == nil {
		layout := phpLayoutFor(version)
		place.Unit = layout.unit() + ".service"
		place.ConfigPath = poolFilePath(version, poolName)
		if place.Socket == "" {
			place.Socket = PHPFPMSocketPath(version, poolName)
		}
	}
	return place, nil
}

// SitePHPFormOf is SitePHPPlaceOf's form alone: "" (unknown) when the record
// cannot be read as either form.
func SitePHPFormOf(siteID int, recordedSocket string) string {
	place, err := SitePHPPlaceOf(siteID, "", recordedSocket)
	if err != nil {
		return ""
	}
	return place.Form
}

// PHPFPMProgram is the FPM program of PHP `version` on this host (the
// per-site unit's ExecStart starts it: php-fpm<ver>, or php-fpm on a host
// with one unversioned PHP-FPM).
func PHPFPMProgram(version string) string { return phpLayoutFor(version).program() }

// perSitePoolSection returns the lines of the per-site configuration's pool
// section `[site<id>]` (the `[global]` section is the master's and is left
// out). Any other section, a second pool section or none is an error: the
// file is then not read as CelikPanel's.
func perSitePoolSection(content []byte, siteID int) ([]byte, error) {
	poolName := sitePoolName(siteID)
	var out []string
	section, seen := "", false
	for _, raw := range strings.Split(string(content), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			section = strings.TrimSuffix(strings.TrimPrefix(line, "["), "]")
			switch {
			case section == "global":
			case section == poolName && !seen:
				seen = true
				out = append(out, line)
			default:
				return nil, fmt.Errorf("the PHP service configuration of site %d contains an unexpected section %q", siteID, line)
			}
			continue
		}
		if section == poolName {
			out = append(out, raw)
		}
	}
	if !seen {
		return nil, fmt.Errorf("the PHP service configuration of site %d has no section [%s]", siteID, poolName)
	}
	return []byte(strings.Join(out, "\n")), nil
}

// readPerSitePHPConfig reads the per-site configuration (never through a
// link) and its pool section. The size is bounded before anything is read
// (fix round): a file larger than CelikPanel reads is refused from its size,
// and no more than that bound is ever read.
func readPerSitePHPConfig(siteID int) (whole, section []byte, err error) {
	whole, err = readManagedConfigUpTo(PerSitePHPConfigPath(siteID), maxManagedSiteFileBytes)
	if errors.Is(err, errManagedConfigTooLarge) {
		return nil, nil, fmt.Errorf("the PHP service configuration of site %d is larger than CelikPanel reads", siteID)
	}
	if err != nil {
		return nil, nil, err
	}
	section, err = perSitePoolSection(whole, siteID)
	return whole, section, err
}

// perSitePoolListensOnItsOwnSocket checks a per-site pool section as the pool
// page's read does (GetPerSitePoolConfig): it must listen on the site's own
// socket, and any identity it names must be valid.
func perSitePoolListensOnItsOwnSocket(section []byte, siteID int) error {
	_, err := parsePoolConfig(section, sitePoolName(siteID), perSitePoolExpectedListen(section, siteID), false)
	return err
}

// perSitePoolExpectedListen is the `listen =` a per-site pool section must
// name: PerSitePHPListenPath (N-B1). A section that still names the published
// path PerSitePHPSocketPath was written by an earlier build of this release
// (a lab server; no release wrote it): it is read as well, never an error, and
// the state read says that the next Apply writes it again
// (PerSitePHPConfigListensEarlier).
func perSitePoolExpectedListen(section []byte, siteID int) string {
	if perSitePoolListen(section) == PerSitePHPSocketPath(siteID) {
		return PerSitePHPSocketPath(siteID)
	}
	return PerSitePHPListenPath(siteID)
}

// perSitePoolListen is the section's last `listen =` value ("" when none).
func perSitePoolListen(section []byte) string {
	listen := ""
	for _, raw := range strings.Split(string(section), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, ";") || strings.HasPrefix(line, "[") {
			continue
		}
		if key, value, ok := configPair(line); ok && key == "listen" {
			listen = value
		}
	}
	return listen
}

// PerSitePHPConfigListensEarlier says whether site siteID's own PHP
// configuration still listens at the published path, as an earlier build of
// this release wrote it (N-B1): its master cannot bind there (root's folder),
// so the service does not start again until Apply writes the file anew. A
// read; false when the file cannot be read as CelikPanel's.
func PerSitePHPConfigListensEarlier(siteID int) bool {
	_, section, err := readPerSitePHPConfig(siteID)
	return err == nil && perSitePoolListen(section) == PerSitePHPSocketPath(siteID)
}
