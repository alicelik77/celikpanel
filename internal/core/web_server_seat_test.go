package core

import (
	"slices"
	"testing"
)

// D-055 slice A0: the one answer for the web-server seat. Only nginx can be
// installed as a web server CelikPanel writes sites for, so every answer is
// today's: nginx when it is installed, "" for the holder when it is not, and
// nginx for what a setup installs.
func TestWebServerSeatAnswersAreTodays(t *testing.T) {
	if got := SiteWebServers(); !slices.Equal(got, []string{"nginx"}) {
		t.Fatalf("SiteWebServers = %v, want [nginx]", got)
	}
	for id, want := range map[string]bool{"nginx": true, "apache": false, "litespeed": false, "": false} {
		if WritesSitesFor(id) != want {
			t.Errorf("WritesSitesFor(%q) = %v, want %v", id, !want, want)
		}
	}
	installed := func(ids ...string) func(string) bool {
		return func(id string) bool { return slices.Contains(ids, id) }
	}
	cases := []struct {
		name       string
		installed  func(string) bool
		holder     string
		seatFilled string
	}{
		{"nothing known", nil, "", "nginx"},
		{"none installed", installed(), "", "nginx"},
		{"nginx installed", installed("nginx", "php-fpm"), "nginx", "nginx"},
		// A stray Apache is not a web server CelikPanel writes sites for.
		{"only apache installed", installed("apache"), "", "nginx"},
	}
	for _, c := range cases {
		if got := WebServerSeatHolder(c.installed); got != c.holder {
			t.Errorf("%s: WebServerSeatHolder = %q, want %q", c.name, got, c.holder)
		}
		if got := WebServerForSeat(c.installed); got != c.seatFilled {
			t.Errorf("%s: WebServerForSeat = %q, want %q", c.name, got, c.seatFilled)
		}
	}
	if !InstallableTogether("nginx") || InstallableTogether("apache") {
		t.Error("install together must still take nginx and never apache")
	}
	// The list is a copy: a caller cannot change the answer.
	list := SiteWebServers()
	list[0] = "apache"
	if !WritesSitesFor("nginx") || WritesSitesFor("apache") {
		t.Error("SiteWebServers must return a copy")
	}
}
