package core

import "slices"

// The web-server seat's one answer (D-055, slice A0). Every place that asks
// "which web server holds the seat here", "which one does a setup install
// for the seat" or "does CelikPanel write sites for this one" asks it here,
// instead of naming nginx itself: the capabilities the screens read, the
// first setup's and install-together's resolution of the seat, the general
// settings save and the record a new site gets.
//
// siteWebServers are the web servers CelikPanel writes sites for, in the
// order the seat is resolved: the first is the one a setup installs when none
// is installed. Nginx only. Apache's catalogue row stays closed
// (InstallDisabledReason) until its whole work is in main and checked on real
// systems (D-055); adding it to this list is part of that work.
//
// Web sunucusu koltuğunun tek cevabı: koltuğu kimin tuttuğu, kurulumun
// koltuk için neyi kurduğu ve CelikPanel'in hangi web sunucusu için site
// yazdığı burada sorulur. Bugün yalnız Nginx.
var siteWebServers = []string{"nginx"}

// SiteWebServers lists the web servers CelikPanel writes sites for, in the
// order the seat is resolved (a copy).
func SiteWebServers() []string {
	return slices.Clone(siteWebServers)
}

// WritesSitesFor reports whether CelikPanel writes sites for the web server
// id (a value of sites.web_server).
func WritesSitesFor(id string) bool {
	return slices.Contains(siteWebServers, id)
}

// SiteWebServerOnTheWire is a site's recorded web server as the Agent's
// requests carry it (D-055, A1a): "" for nginx and for a record without one,
// the Agent's default, so the requests of a site on Nginx are unchanged; the
// recorded id otherwise, which the Agent writes the site with or refuses with
// a code.
func SiteWebServerOnTheWire(recorded string) string {
	if recorded == "" || recorded == "nginx" {
		return ""
	}
	return recorded
}

// WebServerSeatHolder answers which web server holds the web-server seat
// here: the first installed one CelikPanel writes sites for, or "" when none
// is installed. isInstalled may be nil (nothing is known to be installed).
func WebServerSeatHolder(isInstalled func(id string) bool) string {
	if isInstalled == nil {
		return ""
	}
	for _, id := range siteWebServers {
		if isInstalled(id) {
			return id
		}
	}
	return ""
}

// WebServerForSeat is the web server that fills the seat: the one that holds
// it here, or, when none does, the one a setup installs for it. A plan that
// does not read the server (the first setup's dependency list) passes nil.
func WebServerForSeat(isInstalled func(id string) bool) string {
	if holder := WebServerSeatHolder(isInstalled); holder != "" {
		return holder
	}
	return siteWebServers[0]
}
