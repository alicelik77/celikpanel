package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Which SMTP server is installed on this server (D-055 slice S2, 19 Dec
// 2026). One place in the Agent answers it, for the code that installs,
// recognises and removes Exim: Postfix, Exim, none, or for Exim "unknown".
//
//   - Postfix is present exactly as every Postfix check of the Agent reads it
//     today: its own tools are on the PATH (LookPath("postconf")). Those
//     checks are Postfix's own ("can I run Postfix's tools") and do not ask
//     this chooser; on a server with Exim they keep answering "no Postfix".
//   - Exim on Debian and Ubuntu is read from the dpkg state of its daemon
//     packages (core.EximAptDaemonPackages: CelikPanel's heavy one or
//     Debian's own light one). Not installed, or removed with its
//     configuration left ("rc", apt's own swap when Postfix is installed by
//     hand): no Exim, although exim4-base's init script makes systemd
//     generate an exim4.service (measured on Debian 13 and Ubuntu 26.04).
//     Installed, wanted "install" or "hold": Exim, when its program is
//     present. Every state in between (half-configured, unpacked,
//     half-installed, triggers pending, a reinstall required, selected for
//     removal) and every read that fails is UNKNOWN (fix round 1, M1).
//     Unknown is never "not installed" (D-024): every reader then keeps the
//     answer the server had before this slice, the unit's (the Services row,
//     the firewall ports, the seat).
//   - On the other families (Arch) Exim keeps the catalogue's unit answer;
//     nothing new is built for them in this slice.
//
// apt treats the two as alternatives (installing one removes the other), so
// both present is a state made by hand. Postfix then keeps its answer, as
// the panel's seat order already gives it (Postfix first).
//
// Bu sunucuda hangi SMTP sunucusunun kurulu olduğunu tek yer söyler:
// Postfix kendi araçlarıyla, Exim Debian/Ubuntu'da daemon paketinin dpkg
// durumuyla. Kaldırılıp temizlenmemiş Exim kurulu sayılmaz; yarım kalmış
// ya da okunamayan durum "bilinmiyor"dur ve birimin yanıtı korunur.

const (
	smtpServerPostfix = "postfix"
	smtpServerExim    = core.EximServiceID
	// eximProgram is the daemon packages' program on Debian and Ubuntu.
	eximProgram = "/usr/sbin/exim4"
)

// smtpServerProbe is what the chooser reads from the host.
type smtpServerProbe struct {
	family string
	// postconf: Postfix's tools are on the PATH.
	postconf func() bool
	// statuses: the dpkg Status ("want error state") of every package the
	// package database knows (apt).
	statuses func() (map[string]string, error)
	// program: a regular executable file is at path.
	program func(path string) bool
	// eximUnit: the catalogue's unit answer for Exim (other families).
	eximUnit func() bool
}

// smtpServerReading is what the chooser found.
type smtpServerReading struct {
	postfix, exim bool
	// eximUnknown is the reason Exim's state on Debian or Ubuntu could not be
	// told ("" when it could): a daemon package in between two states, an
	// installed one without its program, or a package database that could
	// not be read. exim is false then and means nothing.
	eximUnknown string
}

// installed is the SMTP server of this server: "postfix", "exim" or "".
func (r smtpServerReading) installed() string {
	switch {
	case r.postfix:
		return smtpServerPostfix
	case r.exim:
		return smtpServerExim
	}
	return ""
}

// eximAbsent: the reading says, as a fact, that Exim is not installed.
func (r smtpServerReading) eximAbsent() bool { return !r.exim && r.eximUnknown == "" }

// eximDaemonPackageState classifies one daemon package's dpkg Status:
// "installed", "absent" or "between" (any other state; an unreadable status
// too).
func eximDaemonPackageState(status string, listed bool) string {
	if !listed {
		return "absent"
	}
	want, flag, state, ok := dpkgStatusFields(status)
	switch {
	case !ok:
		return "between"
	case state == "not-installed" || state == "config-files":
		return "absent"
	case state == "installed" && flag == "ok" && (want == "install" || want == "hold"):
		return "installed"
	}
	return "between"
}

// eximPresenceFrom is Exim's rule on Debian and Ubuntu over one reading of
// the package database: installed, or the reason it cannot be told ("" with
// exim false: not installed).
func eximPresenceFrom(statuses map[string]string, program func(string) bool) (exim bool, unknown string) {
	var between []string
	for _, name := range core.EximAptDaemonPackages {
		status, listed := statuses[name]
		switch eximDaemonPackageState(status, listed) {
		case "installed":
			if program != nil && program(eximProgram) {
				return true, ""
			}
			return false, fmt.Sprintf("%s is installed but %s is missing", name, eximProgram)
		case "between":
			between = append(between, fmt.Sprintf("%s is %q in the package database", name, status))
		}
	}
	if len(between) > 0 {
		return false, strings.Join(between, "; ")
	}
	return false, ""
}

// readSMTPServer reads the host. An error is a package database that could
// not be read: Exim is unknown then (eximUnknown says so too).
func readSMTPServer(p smtpServerProbe) (smtpServerReading, error) {
	var reading smtpServerReading
	if p.postconf != nil {
		reading.postfix = p.postconf()
	}
	if p.family == "apt" {
		if p.statuses == nil {
			err := errors.New("the package database cannot be read here")
			reading.eximUnknown = err.Error()
			return reading, err
		}
		statuses, err := p.statuses()
		if err != nil {
			reading.eximUnknown = "the package database could not be read: " + err.Error()
			return reading, err
		}
		reading.exim, reading.eximUnknown = eximPresenceFrom(statuses, p.program)
		return reading, nil
	}
	if p.eximUnit != nil {
		reading.exim = p.eximUnit()
	}
	return reading, nil
}

// smtpServerProgramPresent: a regular file with an execute bit (a variable
// for tests).
var smtpServerProgramPresent = func(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
}

// packageStatusProbe is a strict probe that can also say the dpkg Status of
// every package (both of the Agent's probes can).
type packageStatusProbe interface {
	PackageStatuses(family string) (map[string]string, error)
}

// strictPackageStatuses reads the statuses through probe; a probe that
// cannot is an error (Exim is unknown then, never "not installed").
func strictPackageStatuses(probe strictServiceStateProbe, family string) (map[string]string, error) {
	if statusProbe, ok := probe.(packageStatusProbe); ok {
		return statusProbe.PackageStatuses(family)
	}
	return nil, errors.New("this reading of the server cannot say the packages' states")
}

// hostSMTPServerProbe reads this host: Postfix's tools on the PATH, the
// shared inventory's package statuses, the program, and on other families
// the catalogue's unit answer. A variable for tests.
var hostSMTPServerProbe = func(a *Agent, profile hostplatform.Profile) smtpServerProbe {
	family := string(profile.PackageManager)
	return smtpServerProbe{
		family: family,
		postconf: func() bool {
			_, err := exec.LookPath("postconf")
			return err == nil
		},
		statuses: func() (map[string]string, error) {
			return strictPackageStatuses(newStrictServiceStateProbe(profile), family)
		},
		program: smtpServerProgramPresent,
		eximUnit: func() bool {
			svc := core.GetManagedServiceByID(core.EximServiceID)
			return svc != nil && a.firstPresentUnitWithProfile(svc, profile) != ""
		},
	}
}

// smtpServerOnHost is the chooser's reading of this host.
func (a *Agent) smtpServerOnHost(profile hostplatform.Profile) (smtpServerReading, error) {
	return readSMTPServer(hostSMTPServerProbe(a, profile))
}

// eximInstalledOr is the installed answer for Exim on Debian and Ubuntu: the
// chooser's when it knows, otherwise the unit's answer (unitAnswer), which
// is what the server had before this slice (fix round 1, M1 and S2).
// Exim'in kurulu yanıtı: seçici biliyorsa onunki, bilmiyorsa birimin yanıtı.
func eximInstalledOr(reading smtpServerReading, err error, unitAnswer func() bool) bool {
	if err == nil && reading.eximUnknown == "" {
		return reading.exim
	}
	return unitAnswer != nil && unitAnswer()
}

// withoutLeftoverEximUnits drops Exim's units from the Services scan when the
// chooser says, as a fact, that Exim is not installed on Debian or Ubuntu
// (an unknown keeps them). Measured on Debian
// 13 with the shipped Agent: after apt removed Exim for a Postfix installed
// by hand, systemd still lists the exim4.service it generates from the init
// script ("LSB: exim Mail Transport Agent", inactive), the Panel read it as
// "Exim installed, stopped" and Postfix's row as in conflict with Exim. A
// scan that cannot read the package database keeps the units as they are.
// Kaldırılıp temizlenmemiş Exim'in birimi taramada Exim sayılmaz.
func (a *Agent) withoutLeftoverEximUnits(services []core.Service) []core.Service {
	return dropLeftoverEximUnits(services, func() (string, smtpServerReading, error) {
		profile, err := readHostProfile()
		if err != nil {
			return "", smtpServerReading{}, err
		}
		reading, err := a.smtpServerOnHost(profile)
		return string(profile.PackageManager), reading, err
	})
}

// dropLeftoverEximUnits is the rule over a reading of the host, which is made
// only when an Exim unit is listed.
func dropLeftoverEximUnits(services []core.Service, read func() (family string, reading smtpServerReading, err error)) []core.Service {
	exim := core.GetManagedServiceByID(core.EximServiceID)
	listed := false
	for _, s := range services {
		listed = listed || core.UnitBelongsTo(s.Name, exim)
	}
	if !listed {
		return services
	}
	family, reading, err := read()
	if err != nil || !eximRecognisedByPackage(exim, family) || !reading.eximAbsent() {
		return services
	}
	kept := make([]core.Service, 0, len(services))
	for _, s := range services {
		if !core.UnitBelongsTo(s.Name, exim) {
			kept = append(kept, s)
		}
	}
	return kept
}

// eximRemovalPackages are the members of the catalogue's removal set for
// this family that are installed, in the catalogue's order: whichever of the
// daemons is there with exim4-base and exim4-config. Nothing installed gives
// nil (the removal then answers "cannot be removed").
// Exim kaldırmasında, kaldırma kümesinin kurulu üyeleri.
func eximRemovalPackages(svc *core.ManagedService, family string, installed func(string) bool) []string {
	if svc == nil || installed == nil {
		return nil
	}
	var pkgs []string
	for _, name := range svc.RemovalPackages[family] {
		if installed(name) {
			pkgs = append(pkgs, name)
		}
	}
	return pkgs
}

// eximRecognisedByPackage: on this family Exim's presence is the chooser's
// package rule, not a unit (core.InstalledEvidenceFor says the same).
func eximRecognisedByPackage(svc *core.ManagedService, family string) bool {
	return svc != nil && svc.ID == core.EximServiceID && core.InstalledEvidenceFor(svc, family) == core.EvidencePackage
}

// ---- Where mail leaves from -------------------------------------------------

// smtpSendingAddress is one address of this server mail can leave from.
type smtpSendingAddress struct {
	family string // transport.MailFamilyIPv4 or MailFamilyIPv6
	ip     string
}

// smtpSendingHost is what the answer is read from. Tests replace it.
type smtpSendingHost struct {
	// postconf: one Postfix setting, with every $name in it expanded.
	postconf func(ctx context.Context, name string) (string, error)
	// source: the address the kernel picks towards the internet, "" without a
	// route of that family.
	source func(ctx context.Context, family string) string
}

var hostSMTPSending = smtpSendingHost{
	postconf: func(ctx context.Context, name string) (string, error) {
		ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, "postconf", "-x", "-h", name).Output()
		return strings.TrimSpace(string(out)), err
	},
	source: func(_ context.Context, family string) string {
		if family == transport.MailFamilyIPv6 {
			return detectPublicIPv6()
		}
		return detectPublicIP()
	},
}

// smtpSendingAddresses is the mail server role's answer to "which addresses
// can mail leave this server from" (D-056, 23 Dec 2026): one place turns the
// installed program's own settings into it. Postfix: inet_protocols says the
// families, smtp_bind_address and smtp_bind_address6 a chosen source,
// otherwise the kernel's. An IPv6 address is named only when it is public. A
// program that cannot be read, or that this does not know (Exim), answers
// nothing, and nothing is then said about its addresses. Read only.
//
// Posta bu sunucudan hangi adreslerden cikabilir: posta sunucusu gorevinin
// yaniti. Okunamayan ya da taninmayan program icin bir sey soylenmez.
func smtpSendingAddresses(ctx context.Context) []smtpSendingAddress {
	return hostSMTPSending.addresses(ctx)
}

func (h smtpSendingHost) addresses(ctx context.Context) []smtpSendingAddress {
	protocols, err := h.postconf(ctx, "inet_protocols")
	if err != nil {
		return nil
	}
	families := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(protocols), func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		if word == "all" {
			families[transport.MailFamilyIPv4], families[transport.MailFamilyIPv6] = true, true
		}
		families[word] = true
	}
	var addresses []smtpSendingAddress
	for _, family := range []struct{ name, bind string }{
		{transport.MailFamilyIPv4, "smtp_bind_address"}, {transport.MailFamilyIPv6, "smtp_bind_address6"},
	} {
		if !families[family.name] {
			continue
		}
		address := ""
		if bound, err := h.postconf(ctx, family.bind); err == nil {
			if ip := net.ParseIP(strings.Trim(bound, "[]")); ip != nil && !ip.IsUnspecified() {
				address = ip.String()
			}
		}
		if address == "" {
			address = h.source(ctx, family.name)
		}
		ip := net.ParseIP(address)
		v6 := family.name == transport.MailFamilyIPv6
		if ip == nil || (ip.To4() == nil) != v6 || (v6 && !publicIPv6(ip)) {
			continue
		}
		addresses = append(addresses, smtpSendingAddress{family: family.name, ip: ip.String()})
	}
	return addresses
}

// hostMailPortsIPv6: do the mail services listen on IPv6 wherever they listen?
// Phones and mail programs use the mail server's IPv6 address as soon as its
// name has one. Read from the kernel's own list of listening ports.
func hostMailPortsIPv6() string {
	ipv4, err := os.ReadFile("/proc/net/tcp")
	if err != nil {
		return ""
	}
	ipv6, err := os.ReadFile("/proc/net/tcp6")
	if err != nil {
		return ""
	}
	return mailPortsIPv6(string(ipv4), string(ipv6))
}

// mailPortsIPv6 decides over /proc/net/tcp and tcp6: port 25 must listen on
// every IPv6 address, and so must 465, 587 and 993 where they are on. A
// listener on one address only is not counted.
func mailPortsIPv6(tcp, tcp6 string) string {
	listening := func(content, anyAddress string) (all, some map[int]bool) {
		all, some = map[int]bool{}, map[int]bool{}
		for _, line := range strings.Split(content, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 || fields[3] != "0A" {
				continue
			}
			address, portHex, _ := strings.Cut(fields[1], ":")
			port, err := strconv.ParseInt(portHex, 16, 32)
			if err != nil {
				continue
			}
			some[int(port)] = true
			if address == anyAddress {
				all[int(port)] = true
			}
		}
		return all, some
	}
	_, ipv4 := listening(tcp, strings.Repeat("0", 8))
	ipv6, ipv6Some := listening(tcp6, strings.Repeat("0", 32))
	for _, port := range []int{25, 465, 587, 993} {
		if !ipv6[port] && (port == 25 || ipv4[port] || ipv6Some[port]) {
			return transport.MailPortsIPv6Missing
		}
	}
	return transport.MailPortsIPv6Listen
}
