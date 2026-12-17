package dnsengineartifact

import "testing"

// Ubuntu 26.04's own PowerDNS build, measured as pdns-server 5.0.2-1build1
// (.claude/handover/pd26-evidence/20-pdns-identity-on-machine.txt), and a later
// patch of the 5.0 series from Ubuntu's archive are accepted; another series,
// an epoch, a pre-release, a PPA, a backport, the PowerDNS repository's build
// and Debian's own build are not.
func TestPDNSOwnDNSUbuntuVersion(t *testing.T) {
	for version, want := range map[string]bool{
		"5.0.2-1build1":          true,
		"5.0.2-1build2":          true,
		"5.0.2-1":                true,
		"5.0.2-1ubuntu0.1":       true,
		"5.0.3-0ubuntu0.26.04.1": true,
		"5.0.12-1ubuntu1":        true,
		// A later rebuild inside the stable release (review S1).
		"5.0.2-1build1.1":       true,
		"5.0.3-1build0.26.04.1": true,
		"5.0.2-1build":          false,
		"5.0.2-1build1.":        false,
		"5.0.2-1build1..1":      false,
		"5.0.2-1build1.1~ppa1":  false,
		"5.1.0-1build1.1":       false,
		"4.9.18-1build1":        false,
		"5.1.0-1build1":         false,
		"4.9.18-0+deb13u1":      false,
		"1:5.0.2-1build1":       false,
		"5.0.0~rc1-1":           false,
		"5.0.2-1~ppa1":          false,
		"5.0.2-1ubuntu1~ppa1":   false,
		"5.0.2-1build1~26.04.1": false,
		"5.0.2-1~bpo26.04+1":    false,
		"5.0.2-1pdns.resolute":  false,
		"5.0.2-1+deb13u1":       false,
		"5.0-1build1":           false,
		"5.0.x-1build1":         false,
		"":                      false,
	} {
		if got := PDNSOwnDNSUbuntuVersion(version); got != want {
			t.Fatalf("%q: %v, want %v", version, got, want)
		}
	}
}

func TestPDNSOfficialUbuntuArchive(t *testing.T) {
	for name, c := range map[string]struct {
		archives []PDNSArchive
		want     bool
	}{
		"release":           {[]PDNSArchive{{"Ubuntu", "resolute"}}, true},
		"updates, security": {[]PDNSArchive{{"Ubuntu", "resolute-updates"}, {"Ubuntu", "resolute-security"}}, true},
		"proposed":          {[]PDNSArchive{{"Ubuntu", "resolute-proposed"}}, false},
		"backports":         {[]PDNSArchive{{"Ubuntu", "resolute-backports"}}, false},
		"PPA":               {[]PDNSArchive{{"LP-PPA-someone-pdns", "resolute"}}, false},
		"vendor":            {[]PDNSArchive{{"PowerDNS", "resolute-auth-50"}}, false},
		"Debian":            {[]PDNSArchive{{"Debian", "stable"}}, false},
		"one foreign":       {[]PDNSArchive{{"Ubuntu", "resolute"}, {"PowerDNS", "resolute-auth-50"}}, false},
		"none":              {nil, false},
	} {
		if got := PDNSOfficialUbuntuArchive(c.archives); got != c.want {
			t.Fatalf("%s: %v, want %v", name, got, c.want)
		}
	}
	// The distribution decides the rule; Debian's is unchanged.
	debian := []PDNSArchive{{"Debian", "stable"}, {"Debian-Security", "stable-security"}}
	if !PDNSOfficialArchiveFor("debian", debian) || PDNSOfficialArchiveFor("ubuntu", debian) {
		t.Fatal("Debian's archive rule changed")
	}
	if !PDNSOfficialArchiveFor("ubuntu", []PDNSArchive{{"Ubuntu", "resolute"}}) || PDNSOfficialArchiveFor("debian", []PDNSArchive{{"Ubuntu", "resolute"}}) {
		t.Fatal("Ubuntu's archive is not Ubuntu's rule only")
	}
	if PDNSOfficialArchiveFor("arch", []PDNSArchive{{"Ubuntu", "resolute"}}) {
		t.Fatal("another system takes Ubuntu's rule")
	}
}
