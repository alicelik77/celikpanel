package main

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// InstalledServiceIDs reports which catalogue services have their package
// present, independent of whether the unit is currently running. This closes
// the gap where a service is installed but not started — most visibly
// WireGuard, whose wg-quick@wg0 template unit only starts once a config
// exists, so a "running units" scan alone would keep calling it "not
// installed". firstPresentUnit already handles template units via
// list-unit-files, so we reuse it here.
//
// InstalledServiceIDs, hangi katalog servislerinin paketinin var olduğunu
// bildirir — unit'in şu an çalışıp çalışmadığından bağımsız. Bu, bir servis
// kurulu ama başlatılmamışken oluşan boşluğu kapatır — en görünür örnek
// WireGuard: wg-quick@wg0 şablon unit'i ancak bir config varken başlar, bu
// yüzden yalnız "çalışan unit" taraması onu sürekli "kurulu değil" sanardı.
func (a *Agent) InstalledServiceIDs(_ *transport.Empty, reply *[]string) error {
	profile, err := readHostProfile()
	if err != nil {
		return fmt.Errorf("strict service discovery: host platform is not verified: %w", err)
	}
	// The shared inventory (alpha.125): narrowed unit-file listing, one
	// batched canonical-name read, the scan's one package query.
	ids, err := discoverInstalledServiceIDsStrict(newStrictServiceStateProbe(profile), string(profile.PackageManager))
	if err != nil {
		return err
	}
	*reply = ids
	return nil
}

func (a *Agent) installedServiceIDsBestEffort(_ *transport.Empty, reply *[]string) error {
	profile, err := detectHostPlatform()
	if err != nil {
		*reply = []string{}
		return nil
	}
	var ids []string
	for i := range core.ManagedServices {
		svc := &core.ManagedServices[i]
		// serviceInstalled also covers daemonless tools (no unit, package
		// presence decides) — phpMyAdmin and friends.
		// serviceInstalled, daemon'suz araçları da kapsar (unit yok, paket
		// varlığı belirler) — phpMyAdmin ve benzerleri.
		if a.serviceInstalledWithProfile(svc, profile) {
			ids = append(ids, svc.ID)
		}
	}
	*reply = ids
	return nil
}

// strictServiceStateProbe is the fail-closed discovery surface used only for
// firewall policy calculation. The ordinary Services scan remains tolerant;
// a firewall refresh cannot be tolerant because an incomplete installed set
// would close ports that active services still need.
//
// strictServiceStateProbe yalnız güvenlik duvarı politikası hesabında kullanılan
// hata-kapalı keşif yüzeyidir. Normal Servisler taraması toleranslı kalır;
// firewall yenilemesi toleranslı olamaz çünkü eksik kurulu seti, çalışan
// servislerin hâlâ ihtiyaç duyduğu portları kapatır.
type strictServiceStateProbe interface {
	UnitFiles() (map[string]struct{}, error)
	CanonicalUnit(string) (string, error)
	InstalledPackages(string) (map[string]struct{}, error)
	RoundcubeInstalled() (bool, error)
	// CarriedInstalled reads the Agent's own record of a program the panel
	// carries (core.EvidenceCarried; the database tool, slice S3). Fix round
	// 1 of S3 (decision 3): an unreadable record reads "not installed" (the
	// tool's own reading names it); an error is a probe that could not run.
	CarriedInstalled(id string) (bool, error)
}

type hostStrictServiceStateProbe struct{ profile hostplatform.Profile }

func (p hostStrictServiceStateProbe) UnitFiles() (map[string]struct{}, error) {
	systemctl, err := executableForProfile(p.profile, string(p.profile.PackageManager), "systemctl")
	if err != nil {
		return nil, err
	}
	out, err := serviceMutationCommand(context.Background(), systemctl, "list-unit-files", "--type=service", "--no-legend", "--no-pager").Output()
	if err != nil {
		return nil, fmt.Errorf("list systemd unit files: %w", err)
	}
	units := make(map[string]struct{})
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		units[strings.TrimSuffix(fields[0], ".service")] = struct{}{}
	}
	return units, nil
}

func (p hostStrictServiceStateProbe) CanonicalUnit(unit string) (string, error) {
	systemctl, err := executableForProfile(p.profile, string(p.profile.PackageManager), "systemctl")
	if err != nil {
		return "", err
	}
	out, err := serviceMutationCommand(context.Background(), systemctl, "show", unit+".service", "-p", "Id", "--value").Output()
	if err != nil {
		return "", fmt.Errorf("resolve systemd unit %s: %w", unit, err)
	}
	canonical := strings.TrimSuffix(strings.TrimSpace(string(out)), ".service")
	if canonical == "" {
		return "", fmt.Errorf("resolve systemd unit %s: empty canonical name", unit)
	}
	return canonical, nil
}

func (p hostStrictServiceStateProbe) InstalledPackages(family string) (map[string]struct{}, error) {
	var out []byte
	var err error
	switch family {
	case "apt":
		dpkgQuery, pathErr := executableForProfile(p.profile, family, "dpkg-query")
		if pathErr != nil {
			return nil, pathErr
		}
		out, err = serviceMutationCommand(context.Background(), dpkgQuery, "-W", "-f=${binary:Package}\t${Status}\n").Output()
	case "pacman":
		pacman, pathErr := executableForProfile(p.profile, family, "pacman")
		if pathErr != nil {
			return nil, pathErr
		}
		out, err = serviceMutationCommand(context.Background(), pacman, "-Qq").Output()
	case "dnf":
		rpm, pathErr := executableForProfile(p.profile, family, "rpm")
		if pathErr != nil {
			return nil, pathErr
		}
		out, err = serviceMutationCommand(context.Background(), rpm, "-qa", "--qf", "%{NAME}\n").Output()
	default:
		return nil, fmt.Errorf("query installed packages: unsupported package family %q", family)
	}
	if err != nil {
		return nil, fmt.Errorf("query installed packages with %s: %w", family, err)
	}

	packages := make(map[string]struct{})
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		name := line
		if family == "apt" {
			fields := strings.Fields(line)
			// A held package is installed (dpkg_status.go).
			if len(fields) < 4 || !dpkgStatusInstalled(strings.Join(fields[len(fields)-3:], " ")) {
				continue
			}
			name = fields[0]
			if colon := strings.IndexByte(name, ':'); colon > 0 {
				name = name[:colon]
			}
		}
		packages[name] = struct{}{}
	}
	return packages, nil
}

// PackageStatuses is the dpkg Status of every package dpkg knows (apt only).
func (p hostStrictServiceStateProbe) PackageStatuses(family string) (map[string]string, error) {
	if family != "apt" {
		return nil, fmt.Errorf("package states: unsupported package family %q", family)
	}
	dpkgQuery, err := executableForProfile(p.profile, family, "dpkg-query")
	if err != nil {
		return nil, err
	}
	out, err := serviceMutationCommand(context.Background(), dpkgQuery, "-W", "-f=${Package}\t${Status}\n").Output()
	if err != nil {
		return nil, fmt.Errorf("query package states with dpkg: %w", err)
	}
	statuses := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		name, status, found := strings.Cut(strings.TrimRight(line, "\r"), "\t")
		if found && name != "" {
			statuses[name] = status
		}
	}
	return statuses, nil
}

func (hostStrictServiceStateProbe) RoundcubeInstalled() (bool, error) {
	return roundcubeInstallState()
}

func (hostStrictServiceStateProbe) CarriedInstalled(id string) (bool, error) {
	return carriedInstalled(id)
}

// InstalledServiceIDsStrict is the firewall-safe counterpart of
// InstalledServiceIDs. Probe failures are returned to the panel instead of
// being converted into an incomplete "not installed" answer.
//
// InstalledServiceIDsStrict, InstalledServiceIDs'nin firewall için güvenli
// karşılığıdır. Yoklama hataları eksik bir "kurulu değil" cevabına çevrilmez,
// panele geri döndürülür.
func (a *Agent) InstalledServiceIDsStrict(_ *transport.Empty, reply *[]string) error {
	profile, err := readHostProfile()
	if err != nil {
		return err
	}
	ids, err := discoverInstalledServiceIDsStrict(newStrictServiceStateProbe(profile), string(profile.PackageManager))
	if err != nil {
		return err
	}
	*reply = ids
	return nil
}

func discoverInstalledServiceIDsStrict(probe strictServiceStateProbe, family string) ([]string, error) {
	switch family {
	case `apt`, `pacman`, `dnf`:
	default:
		return nil, fmt.Errorf(`strict service discovery: unsupported package family %q`, family)
	}

	units, err := probe.UnitFiles()
	if err != nil {
		return nil, fmt.Errorf("strict service discovery: %w", err)
	}

	var packages map[string]struct{}
	packagesLoaded := false
	var ids []string
	for i := range core.ManagedServices {
		svc := &core.ManagedServices[i]
		installed := false

		// The branch taken here IS the question this scan answers about the
		// service, and core.InstalledEvidenceFor is its single name. The panel
		// labels every row with that same call, so `installed_evidence` on the
		// wire can never claim a probe that did not run — which matters
		// because the DNS engine surface asks the package database instead and
		// may legitimately answer differently for a masked engine.
		// Buradaki dal, taramanın servis hakkında yanıtladığı SORUnun ta
		// kendisidir ve core.InstalledEvidenceFor onun tek adıdır. Panel her
		// satırı aynı çağrıyla etiketler; böylece teldeki `installed_evidence`
		// koşmamış bir yoklamayı asla iddia edemez.
		switch core.InstalledEvidenceFor(svc, family) {
		case core.EvidenceApplicationFiles:
			installed, err = probe.RoundcubeInstalled()
			if err != nil {
				return nil, fmt.Errorf(`strict service discovery for %s: %w`, svc.ID, err)
			}
		case core.EvidenceCarried:
			// Slice S3: the database tool is installed when the Agent's own
			// record says its four files are present and sealed. Fix round 1
			// (decision 3): a record that cannot be read reads "not
			// installed", so the scan answers every other service and its
			// port leaves the firewall; a probe that cannot run stops the
			// scan (the firewall keeps every current rule).
			installed, err = probe.CarriedInstalled(svc.ID)
			if err != nil {
				return nil, fmt.Errorf("strict service discovery for %s: %w", svc.ID, err)
			}
		case core.EvidenceSystemdUnit:
			installed, err = strictUnitsProveInstalled(probe, svc, units)
			if err != nil {
				return nil, err
			}
		case core.EvidencePackage:
			if svc.ID == core.EximServiceID {
				// D-055 slice S2: the chooser's rule over the package states
				// (smtp_server.go). Fix round 1 (M1): an Exim whose state
				// cannot be told (a daemon package in between two states, a
				// read that failed) keeps the unit's answer, the one the
				// firewall had before this slice: its ports never close for
				// an unknown.
				statuses, readErr := strictPackageStatuses(probe, family)
				exim, unknown := false, ""
				if readErr != nil {
					unknown = readErr.Error()
				} else {
					exim, unknown = eximPresenceFrom(statuses, smtpServerProgramPresent)
				}
				if unknown == "" {
					installed = exim
					break
				}
				installed, err = strictUnitsProveInstalled(probe, svc, units)
				if err != nil {
					return nil, err
				}
				break
			}
			if !packagesLoaded {
				packages, err = probe.InstalledPackages(family)
				if err != nil {
					return nil, fmt.Errorf("strict service discovery: %w", err)
				}
				packagesLoaded = true
			}
			for _, candidate := range svc.Packages[family] {
				if _, ok := packages[candidate]; ok {
					installed = true
					break
				}
			}
		}

		if installed {
			ids = append(ids, svc.ID)
		}
	}
	return ids, nil
}

// strictUnitsProveInstalled is the unit evidence of one service: one of its
// units is present and resolves to itself, or a unit matches its pattern.
func strictUnitsProveInstalled(probe strictServiceStateProbe, svc *core.ManagedService, units map[string]struct{}) (bool, error) {
	for _, unit := range svc.SystemNames {
		lookup := unit
		if at := strings.IndexByte(unit, '@'); at >= 0 {
			lookup = unit[:at+1]
		}
		if _, ok := units[lookup]; !ok {
			continue
		}
		canonical, err := probe.CanonicalUnit(unit)
		if err != nil {
			return false, fmt.Errorf("strict service discovery for %s: %w", svc.ID, err)
		}
		if unitProvesInstalled(unit, canonical, svc.SystemNames) {
			return true, nil
		}
	}
	if svc.SystemNamePattern != "" {
		re, err := regexp.Compile(svc.SystemNamePattern)
		if err != nil {
			return false, fmt.Errorf("strict service discovery for %s: invalid unit pattern: %w", svc.ID, err)
		}
		for unit := range units {
			if re.MatchString(unit) {
				return true, nil
			}
		}
	}
	return false, nil
}
