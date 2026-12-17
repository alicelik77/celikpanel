package dnsengineartifact

import (
	"regexp"
	"strings"

	"github.com/alicelik/celikpanel/internal/debversion"
)

// The first setup of one server that keeps its own DNS installs PowerDNS with
// Server -> DNS's own install (topology standalone; never the fresh paired
// primary build above, which is a paired primary's only). On Ubuntu 26.04 that
// install was measured with Ubuntu's own pdns-server 5.0.2-1build1 (17 December
// 2026); the setup offers it there only when the build the server would
// install is Ubuntu's own archive build of that 5.0 series, the same guarantee
// Debian 13's one-server choice has. This is not a native catalog tenure: no
// plan kind, no state marker, nothing an update or the recovery binary reads.
//
// Tek sunucunun kendi DNS'i olarak Ubuntu 26.04'te yalnız Ubuntu arşivinin
// PowerDNS 5.0 yapısı sunulur; yerel katalog işareti değildir.

// PDNSOwnDNSUbuntuSeries is the PowerDNS series measured on Ubuntu 26.04.
const PDNSOwnDNSUbuntuSeries = "5.0"

// pdnsUbuntuArchiveRevision is a revision Ubuntu's archive gives a package:
// Debian's ("1"), a rebuild ("1build1"), a later rebuild inside the stable
// release ("1build1.1", "1build0.26.04.1"), an Ubuntu change or stable update
// ("1ubuntu1", "1ubuntu0.1", "0ubuntu0.26.04.1"). A PPA ("~ppa1"), a backport
// ("~26.04.1", "~bpo"), the PowerDNS repository's builds ("1pdns.resolute")
// and Debian's own ("+deb13u1") carry other revisions.
var pdnsUbuntuArchiveRevision = regexp.MustCompile(`^[0-9]+(build[0-9]+(\.[0-9]+)*)?(ubuntu[0-9]+(\.[0-9]+)*)?$`)

// PDNSOwnDNSUbuntuVersion reports whether a full package version is an Ubuntu
// archive build of a release of the measured 5.0 series: a valid Debian
// version with no epoch, an Ubuntu archive revision and an upstream
// 5.0.<numeric patch>.
func PDNSOwnDNSUbuntuVersion(version string) bool {
	if !debversion.Valid(version) {
		return false
	}
	v, ok := debversion.Parse(version)
	if !ok || v.Epoch != "" || !pdnsUbuntuArchiveRevision.MatchString(v.Revision) {
		return false
	}
	patch, ok := strings.CutPrefix(v.Upstream, PDNSOwnDNSUbuntuSeries+".")
	return ok && allDigits(patch)
}

// PDNSOfficialUbuntuArchive: every archive APT names for the candidate is
// Ubuntu's own (origin "Ubuntu": the release, -updates and -security
// pockets). -proposed, -backports, a PPA, a vendor repository or no archive at
// all (an unreadable index) is not.
func PDNSOfficialUbuntuArchive(archives []PDNSArchive) bool {
	if len(archives) == 0 {
		return false
	}
	for _, archive := range archives {
		if archive.Origin != "Ubuntu" {
			return false
		}
		suite := strings.ToLower(archive.Suite)
		for _, refused := range []string{"backports", "proposed", "experimental", "unstable", "testing", "sid"} {
			if strings.Contains(suite, refused) {
				return false
			}
		}
	}
	return true
}

// PDNSOfficialArchiveFor applies the distribution's own archive rule: Ubuntu's
// on Ubuntu, Debian's everywhere else (unchanged).
func PDNSOfficialArchiveFor(distroID string, archives []PDNSArchive) bool {
	if distroID == "ubuntu" {
		return PDNSOfficialUbuntuArchive(archives)
	}
	return PDNSOfficialDebianArchive(archives)
}
