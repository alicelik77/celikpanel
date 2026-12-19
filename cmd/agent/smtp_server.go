package main

import (
	"errors"
	"os"
	"os/exec"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostplatform"
)

// Which SMTP server is installed on this server (D-055 slice S2, 19 Dec
// 2026). One place in the Agent answers it, for the code that installs,
// recognises and removes Exim: Postfix, Exim or none.
//
//   - Postfix is present exactly as every Postfix check of the Agent reads it
//     today: its own tools are on the PATH (LookPath("postconf")). Those
//     checks are Postfix's own ("can I run Postfix's tools") and do not ask
//     this chooser; on a server with Exim they keep answering "no Postfix".
//   - Exim on Debian and Ubuntu is one of its daemon packages fully installed
//     (core.EximAptDaemonPackages: CelikPanel's heavy one or Debian's own
//     light one) with its program present. A plain `apt-get remove` (apt's
//     own swap when Postfix is installed by hand) leaves exim4-base's init
//     script, and systemd then generates an exim4.service from it: that state
//     is not Exim installed (measured on Debian 13 and Ubuntu 26.04).
//   - On the other families (Arch) Exim keeps the catalogue's unit answer;
//     nothing new is built for them in this slice.
//
// apt treats the two as alternatives (installing one removes the other), so
// both present is a state made by hand. Postfix then keeps its answer, as
// the panel's seat order already gives it (Postfix first).
//
// Bu sunucuda hangi SMTP sunucusunun kurulu olduğunu tek yer söyler:
// Postfix kendi araçlarıyla, Exim Debian/Ubuntu'da daemon paketi ve
// programıyla. Kaldırılıp temizlenmemiş Exim kurulu sayılmaz.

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
	// packages: the fully installed packages (apt: "install ok installed").
	packages func() (map[string]struct{}, error)
	// program: a regular executable file is at path.
	program func(path string) bool
	// eximUnit: the catalogue's unit answer for Exim (other families).
	eximUnit func() bool
}

// smtpServerReading is what the chooser found.
type smtpServerReading struct {
	postfix, exim bool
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

// eximInstalledFrom is Exim's rule on Debian and Ubuntu over one reading of
// the package database.
func eximInstalledFrom(packages map[string]struct{}, program func(string) bool) bool {
	for _, name := range core.EximAptDaemonPackages {
		if _, ok := packages[name]; ok {
			return program != nil && program(eximProgram)
		}
	}
	return false
}

// readSMTPServer reads the host. An error is a package database that could
// not be read: nothing is claimed about Exim then.
func readSMTPServer(p smtpServerProbe) (smtpServerReading, error) {
	var reading smtpServerReading
	if p.postconf != nil {
		reading.postfix = p.postconf()
	}
	if p.family == "apt" {
		if p.packages == nil {
			return reading, errors.New("the package database cannot be read here")
		}
		packages, err := p.packages()
		if err != nil {
			return reading, err
		}
		reading.exim = eximInstalledFrom(packages, p.program)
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

// hostSMTPServerProbe reads this host: Postfix's tools on the PATH, the
// shared inventory's package reading (strict, fully installed only), the
// program, and on other families the catalogue's unit answer. A variable for
// tests.
var hostSMTPServerProbe = func(a *Agent, profile hostplatform.Profile) smtpServerProbe {
	family := string(profile.PackageManager)
	return smtpServerProbe{
		family: family,
		postconf: func() bool {
			_, err := exec.LookPath("postconf")
			return err == nil
		},
		packages: func() (map[string]struct{}, error) {
			return newStrictServiceStateProbe(profile).InstalledPackages(family)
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

// withoutLeftoverEximUnits drops Exim's units from the Services scan when the
// chooser says Exim is not installed on Debian or Ubuntu. Measured on Debian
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
	if err != nil || !eximRecognisedByPackage(exim, family) || reading.exim {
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
