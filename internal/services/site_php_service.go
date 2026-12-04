package services

import (
	"errors"
	"fmt"
	"path"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A site's own PHP service (R3a, 2 Dec 2026; R3 design addendum §2.2 A).
//
// A new PHP site runs its PHP in a native systemd service of its own,
// celikphp-<id>.service, inside its site's slice and the site sandbox's php
// kind (internal/sitesandbox): the distribution's php-fpm program as the
// site's account, with its own master configuration
// /etc/celikpanel-php/<id>.conf and its socket /run/celikphp/<id>/php.sock.
// The names are the ones R3-0 fixed and its readers accept (site_php_form.go).
//
// Both texts are rendered here. The configuration's pool section is the
// shared form's pool text with exactly the differences the design lists
// (sitePoolChoose gives both forms the same values, own settings and uploads
// line): no user or group (the master is not root), the site's own socket
// with an ACL for the web server's account instead of an owner (N-B1: bound
// in the account's listening folder, published by root), sessions in
// the site home, the workers' output in the journal and the FPM ping for the
// Agent's probe. New sites start with pm = ondemand.
//
// Sitenin kendi PHP hizmeti: birim ve yapılandırma metni burada üretilir.
// Havuz bölümü paylaşılan biçimin havuz metniyle aynıdır; yalnız tasarımın
// saydığı farklar vardır.

// PerSitePHPPingPath is the FPM ping path of a site's own PHP service. FPM
// answers it itself (no customer code runs); the web server never passes it:
// only PHP files reach FPM through a vhost.
const PerSitePHPPingPath = "/celikpanel-fpm-ping"

// PerSitePHPMarker is the comment line that says a unit is a site's own PHP
// service; its value is the PHP version the unit runs.
const PerSitePHPMarker = "# celikpanel-php-site: "

// PerSitePHPProcessControlTimeout is the master's process_control_timeout: a
// reload or stop lets requests in flight finish for this long (a shared
// master's is 0, which cuts them).
const PerSitePHPProcessControlTimeout = "20s"

// PerSitePHPStopTimeoutSec is the unit's TimeoutStopSec: longer than the
// master's own process_control_timeout, so a graceful stop is not cut by
// systemd first.
const PerSitePHPStopTimeoutSec = 40

// PerSitePHPService is everything one site's own PHP service is made of.
type PerSitePHPService struct {
	SiteID  int
	Version string
	// User and Group are the site's account (the same User= every other
	// per-site unit of the site has: the account the Agent proved owns the
	// site home).
	User  string
	Group string
	// Home is the site home (<subscriptions>/<s>/sites/<d>), the folder the
	// sandbox binds.
	Home string
	Caps sitesandbox.Caps
}

// PerSitePHPSessionDir is where a site's own PHP service keeps its sessions:
// /var/lib/php/sessions is read-only inside the sandbox, and the
// distribution's cron cleaner reads only that folder, so the pool collects its
// own (session.gc_probability = 1).
func PerSitePHPSessionDir(home string) string { return path.Join(home, ".php", "sessions") }

// PerSitePHPProgramPath is the FPM program a site's own PHP service starts:
// /usr/sbin/php-fpm<ver>, or /usr/bin/php-fpm where one unversioned PHP-FPM
// is installed (R3-0's fixed form).
func PerSitePHPProgramPath(version string) string {
	if phpLayoutFor(version).singleUnit {
		return "/usr/bin/php-fpm"
	}
	return "/usr/sbin/" + phpLayoutFor(version).program()
}

// PerSitePHPSharedUnit is the version's shared PHP-FPM unit, which a site's own
// service is PartOf= (a package upgrade's or an emergency's restart or stop of
// it reaches the site's service) and WantedBy= (its start, a restart's too,
// starts every site's service of the version that is ENABLED; a disabled one
// is not started by it).
func PerSitePHPSharedUnit(version string) string { return phpLayoutFor(version).unit() + ".service" }

func (s PerSitePHPService) validate() error {
	if s.SiteID < 1 {
		return errors.New("a positive site identity is required")
	}
	if err := ValidatePHPVersion(s.Version); err != nil {
		return err
	}
	if !sitesandbox.SiteHomeFolder(s.Home) {
		return fmt.Errorf("%s is not a site home", s.Home)
	}
	return nil
}

// Profile is the unit's sandbox profile: the php kind, the site home bound,
// always in the site's slice, at the level this host enforces (as a Node.js
// site's).
func (s PerSitePHPService) Profile() sitesandbox.Profile {
	return sitesandbox.Profile{
		Kind: sitesandbox.KindPHP, Unit: PerSitePHPUnit(s.SiteID), User: s.User, Group: s.Group, AppDir: s.Home,
		Level: sitesandbox.Assess(s.Caps).Level, SiteID: s.SiteID, InSlice: true,
	}
}

// RenderPerSitePHPUnit is the unit's text (the D-031 header is added when the
// file is written). Its one ExecStart line is exactly the form R3-0's reader
// takes: ExecStart=<program> -F -O -y /etc/celikpanel-php/<id>.conf.
func RenderPerSitePHPUnit(s PerSitePHPService) (string, error) {
	if err := s.validate(); err != nil {
		return "", err
	}
	prof := s.Profile()
	if err := sitesandbox.Permit(prof, s.Caps); err != nil {
		return "", err
	}
	sandbox, err := sitesandbox.Directives(prof, s.Caps)
	if err != nil {
		return "", err
	}
	unitLines, pre, post, err := sitesandbox.HelperLines(prof, s.Caps)
	if err != nil {
		return "", err
	}
	unit := strings.TrimSuffix(PerSitePHPUnit(s.SiteID), ".service")
	config := PerSitePHPConfigPath(s.SiteID)
	var b strings.Builder
	fmt.Fprintf(&b, "# The PHP service of site %d (PHP %s), written by CelikPanel (docs/SITE-SANDBOX.md).\n", s.SiteID, s.Version)
	b.WriteString("# It runs inside the site's limits and protection, and without CelikPanel:\n")
	fmt.Fprintf(&b, "#   systemctl status %s ; journalctl -u %s ; systemctl reload %s\n", unit, unit, unit)
	fmt.Fprintf(&b, "# Its PHP-FPM settings are in %s. Your own unit settings go in\n", config)
	fmt.Fprintf(&b, "# %s/%s.service.d/*.conf (systemd drop-ins); CelikPanel never writes or removes them.\n", PerSitePHPUnitFileDir, unit)
	fmt.Fprintf(&b, "# It starts with the server and with %s; a stop or restart of %s stops or restarts it; systemctl disable %s keeps it from starting with either.\n",
		PerSitePHPSharedUnit(s.Version), PerSitePHPSharedUnit(s.Version), unit)
	b.WriteString("# An edit to this file is kept: CelikPanel then shows the difference and asks before writing it again.\n")
	b.WriteString("# Sitenin kendi PHP hizmeti; CelikPanel olmadan da calisir. Bu dosyadaki bir degisiklik korunur.\n")
	fmt.Fprintf(&b, "%s%d\n", sitesandbox.GenerationMarker, sitesandbox.Generation)
	fmt.Fprintf(&b, "%s%s\n", PerSitePHPMarker, s.Version)
	b.WriteString("[Unit]\n")
	fmt.Fprintf(&b, "Description=CelikPanel PHP %s of site %d\n", s.Version, s.SiteID)
	b.WriteString("After=network.target\n")
	// A restart or stop of the version's shared service (a package upgrade,
	// an extension's trigger, an emergency) reaches this one through PartOf=;
	// its start starts this one only through the [Install] section's
	// WantedBy= (below), so only while this one is enabled. Never Requires= or
	// BindsTo=: a shared service that fails must not stop the site.
	fmt.Fprintf(&b, "PartOf=%s\n", PerSitePHPSharedUnit(s.Version))
	// R3a third fix round (S1): its own start limit, ten starts in ten
	// minutes; the shared service's restarts count against it.
	for _, line := range append(sitesandbox.PHPUnitDirectives(), unitLines...) {
		b.WriteString(line + "\n")
	}
	b.WriteString("\n[Service]\nType=notify\n")
	fmt.Fprintf(&b, "User=%s\nGroup=%s\n", s.User, s.Group)
	// alpha.157 seventh fix round (the lab's finding, 4 Dec 2026): no
	// RuntimeDirectory=. With it systemd bound the account's folder as a
	// mount of its own in every step's namespace, so the lock's hard link
	// into the folder above it failed (invalid cross-device link), and a
	// reload gave that folder back to the account and dropped the socket's
	// ACL. The whole site folder is one writable mount instead; the "-" is
	// required: the namespace is built before the prepare step below has
	// made the folder (without it the start fails with 226/NAMESPACE).
	fmt.Fprintf(&b, "ReadWritePaths=-%s\n", PerSitePHPSocketFolder(s.SiteID))
	for _, line := range pre {
		b.WriteString(line + "\n")
	}
	// The root step that makes /run/celikphp/<id> and its listening folder
	// fpm (empty, the account's, 0711) before the master starts
	// (internal/sandboxbind/php_socket_linux.go). It comes after the mail
	// block's step: the two touch different things (the block's table, the
	// socket folder), neither reads what the other made, and a failure of
	// either fails the start and runs both stop steps, so their order
	// changes nothing.
	fmt.Fprintf(&b, "ExecStartPre=+%s %s\n", sitesandbox.SiteHelperPath, strings.Join(sitesandbox.PHPSocketPrepareArgs(s.SiteID), " "))
	fmt.Fprintf(&b, "ExecStart=%s -F -O -y %s\n", PerSitePHPProgramPath(s.Version), config)
	// R3a fix round (A-B1): once the master is ready, root takes the socket
	// folder from the account and checks, following no link, that the
	// master's own socket is the one entry in it; anything else fails the
	// start (internal/sandboxbind/php_socket_linux.go). Second fix round
	// (N-B1): only then is it published, by a hard link in root's folder.
	fmt.Fprintf(&b, "ExecStartPost=+%s %s\n", sitesandbox.SiteHelperPath, strings.Join(sitesandbox.PHPSocketLockArgs(s.SiteID), " "))
	for _, line := range post {
		b.WriteString(line + "\n")
	}
	// N-B1: a stop, a restart and a refused start take the published name
	// away (after the egress line, whose failure is ignored, so both run).
	fmt.Fprintf(&b, "ExecStopPost=+%s %s\n", sitesandbox.SiteHelperPath, strings.Join(sitesandbox.PHPSocketUnpublishArgs(s.SiteID), " "))
	b.WriteString("ExecReload=/bin/kill -USR2 $MAINPID\n")
	b.WriteString("Restart=on-failure\nRestartSec=3\n")
	// A stop is graceful: the master finishes, its workers end their request.
	fmt.Fprintf(&b, "KillSignal=SIGQUIT\nTimeoutStopSec=%d\n", PerSitePHPStopTimeoutSec)
	// A worker killed at the site's memory limit must not stop the whole
	// service (the default is stop); php-fpm starts a new worker itself.
	b.WriteString("OOMPolicy=continue\n")
	for _, line := range sandbox {
		b.WriteString(line + "\n")
	}
	// R3a fix round (L-S4): an owner's stop and start of the version's shared
	// service (or a package step that does that) starts the site's service
	// again natively; a disable removes both links.
	fmt.Fprintf(&b, "\n[Install]\n%s\n", perSitePHPInstallLines(s.Version))
	return b.String(), nil
}

// perSitePHPInstallLines is the unit's [Install] section as RenderPerSitePHPUnit
// writes it (without its heading).
func perSitePHPInstallLines(version string) string {
	return "WantedBy=multi-user.target " + PerSitePHPSharedUnit(version)
}

// PerSitePHPInstallFolders names the folders under /etc/systemd/system in
// which `systemctl enable` makes the unit's own links (R3a fifth fix round,
// SF-a): read from the [Install] lines RenderPerSitePHPUnit writes for
// `version` (WantedBy= gives <target>.wants, RequiredBy= <target>.requires),
// never from a list of its own. A link to the unit in any other folder is not
// one an enable makes.
func PerSitePHPInstallFolders(version string) []string {
	suffixes := map[string]string{"WantedBy": ".wants", "RequiredBy": ".requires"}
	var folders []string
	for _, line := range strings.Split(perSitePHPInstallLines(version), "\n") {
		key, value, ok := strings.Cut(line, "=")
		suffix := suffixes[strings.TrimSpace(key)]
		if !ok || suffix == "" {
			continue
		}
		for _, target := range strings.Fields(value) {
			folders = append(folders, target+suffix)
		}
	}
	return folders
}

// perSitePoolText is the pool section of a site's own PHP service: the shared
// form's pool text (legacyPoolText) with only the design's differences: no
// user or group, the site's socket with the web server's account in its ACL,
// the workers' output and the FPM ping, the sessions in the site home.
func perSitePoolText(poolName, socket, webAccount, sessionDir string, values poolValues) string {
	return fmt.Sprintf("[%s]\n", poolName) +
		"listen = " + socket + "\n" +
		"listen.acl_users = " + webAccount + "\n" +
		"listen.mode = 0660\n" +
		fmt.Sprintf("pm = %s\npm.max_children = %d\npm.start_servers = %d\npm.min_spare_servers = %d\npm.max_spare_servers = %d\npm.max_requests = %d\n",
			values.pm, values.maxChildren, values.startServers, values.minSpare, values.maxSpare, values.maxRequests) +
		"chdir = /\n" +
		"catch_workers_output = yes\n" +
		"ping.path = " + PerSitePHPPingPath + "\n" +
		"php_admin_value[session.save_path] = " + sessionDir + "\n" +
		"php_admin_value[session.gc_probability] = 1\n"
}

// perSitePHPConfigBody is CelikPanel's text of a site's own PHP service's
// configuration (the body under the D-031 header).
func perSitePHPConfigBody(siteID int, webAccount, sessionDir string, choice sitePoolChoice) string {
	unit := strings.TrimSuffix(PerSitePHPUnit(siteID), ".service")
	body := "; The PHP service of site " + strconv.Itoa(siteID) + " (" + unit + "), written by CelikPanel. A line you add or change here is kept:\n" +
		"; CelikPanel then shows the difference and asks before writing this file again.\n" +
		"; Buraya eklediğiniz ya da değiştirdiğiniz satır korunur; CelikPanel yeniden yazmadan önce sorar.\n" +
		"[global]\n" +
		"; A master that does not run as root writes its notices to the journal only this way: journalctl -u " + unit + "\n" +
		"error_log = syslog\n" +
		"; A reload or a stop lets the requests in flight finish for up to this long.\n" +
		"process_control_timeout = " + PerSitePHPProcessControlTimeout + "\n" +
		perSitePoolText(sitePoolName(siteID), PerSitePHPListenPath(siteID), webAccount, sessionDir, choice.values) +
		choice.block
	if choice.uploadsOff {
		body += poolUploadsOffComment + poolUploadsOffLine + "\n"
	}
	return body
}

// defaultPerSitePoolValues are a new site's own PHP service's values: no
// worker runs until a visitor comes (R3a decision), at most five.
func defaultPerSitePoolValues() poolValues {
	values := defaultPoolValues()
	values.pm = "ondemand"
	return values
}

// perSitePHPConfigFile is site request.SiteID's own PHP service configuration
// at PHP version with the given values (nil: CelikPanel's held text, else the
// file's values, else a new site's defaults) and own settings (nil: the same
// order), as a managed file under D-031. home is the site home (the sessions'
// folder) and groupID the site's group, which a new file is given (root:<group>
// 0640: the site's master reads it, no other account does).
func perSitePHPConfigFile(request transport.SitePoolRequest, version, home string, groupID int, values *poolValues, own *transport.SitePHPSettings, trigger string) ManagedSiteFile {
	file := PerSitePHPConfigPath(request.SiteID)
	var content []byte
	if data, err := readManagedConfig(file); err == nil && len(data) <= maxManagedSiteFileBytes {
		content = data
	}
	choice := sitePoolChoose(file, content, request, version, values, own, defaultPerSitePoolValues())
	return ManagedSiteFile{
		Kind:                 transport.SiteFileKindPHPPool,
		Path:                 file,
		HeaderPrefix:         ManagedHeaderPrefixINI,
		Body:                 perSitePHPConfigBody(request.SiteID, phpWebServerAccount(), PerSitePHPSessionDir(home), choice),
		Trigger:              trigger,
		RecordedSHA256:       request.RecordedSHA256,
		ExpectedFileSHA256:   request.ExpectedFileSHA256,
		ExpectedRenderSHA256: request.ExpectedRenderSHA256,
		NewGroupID:           groupID,
	}
}

// PerSitePHPServiceChange is how one change reaches a site's own PHP
// service (R3a part 4; the Agent supplies them): Validate is the version's
// FPM program's own -t, run as the site's account; Reload reloads only that
// site's service, gracefully, and only while it runs (a stopped service
// reads its configuration when it next starts); Active is its systemd
// ActiveState (what follows a put-back).
type PerSitePHPServiceChange struct {
	Home     string
	GroupID  int
	Validate func() error
	Reload   func() error
	Active   func() string
}

// ApplyPerSitePHPConfig is every write of a site's own PHP service's
// configuration but its creation and a version switch (R3a part 4): a save
// of the pool page, the site's own PHP settings, the plan's and the disk's
// re-render (apply) and the configuration page's take and recreate. The
// values come from the same function as the shared form's pool
// (sitePoolFileForOperation), the file is written under D-031 (an owner's
// change kept), checked by the site's own FPM program and taken by a reload
// of that site's service alone: nothing reloads the shared service or any
// other site.
// Sitenin kendi PHP hizmetinin yapılandırmasına her yazım: yalnız o sitenin
// hizmeti yeniden yüklenir.
func ApplyPerSitePHPConfig(request transport.SitePoolRequest, change PerSitePHPServiceChange) (transport.SiteFileResult, error) {
	if err := validateSitePoolRequest(request); err != nil {
		return transport.SiteFileResult{}, err
	}
	if request.PHPForm != transport.SitePHPFormPerSite {
		return transport.SiteFileResult{}, errors.New("the site's PHP does not run in a service of its own")
	}
	if !sitesandbox.SiteHomeFolder(change.Home) {
		return transport.SiteFileResult{}, fmt.Errorf("%s is not a site home", change.Home)
	}
	switch request.Operation {
	case transport.SitePoolOperationCreate, transport.SitePoolOperationSwitch:
		result := inspectPerSitePHPConfig(request.SiteID)
		result.Outcome, result.Reason = transport.SiteFileOutcomeRefused, transport.SiteFileReasonNotApplicable
		result.Detail = "a site's own PHP service is created with the site and moves to another PHP version with its unit"
		return result, nil
	}
	managedConfigMutationMu.Lock()
	defer managedConfigMutationMu.Unlock()
	file, err := sitePoolFileForOperation(request, func(r transport.SitePoolRequest, version string, values *poolValues, own *transport.SitePHPSettings, trigger string) ManagedSiteFile {
		return perSitePHPConfigFile(r, version, change.Home, change.GroupID, values, own, trigger)
	})
	if err != nil {
		return transport.SiteFileResult{}, err
	}
	file.ServiceActive = change.Active
	return ApplyManagedSiteFile(file, change.Validate, change.Reload)
}

// PerSitePHPConfigFileForSwitch is a site's own PHP service's configuration
// at another PHP version (the Agent's switch, trigger "change": an owner's
// change is kept and nothing moves): the values and own settings the file
// holds, the version's server values, the uploads line as the request says.
func PerSitePHPConfigFileForSwitch(request transport.SitePoolRequest, version, home string, groupID int) ManagedSiteFile {
	return perSitePHPConfigFile(request, version, home, groupID, nil, nil, transport.SiteFileTriggerChange)
}

// LockManagedConfigs holds the lock every managed configuration write takes
// (a switch of a site's own PHP service writes two files under it).
func LockManagedConfigs() func() {
	managedConfigMutationMu.Lock()
	return managedConfigMutationMu.Unlock
}

// PerSitePHPConfigFileForService is the configuration a new site's own PHP
// service is written with (the Agent's writer, trigger "create"): the
// request's version and limits, a new site's defaults, no own settings yet.
func PerSitePHPConfigFileForService(request transport.SitePoolRequest, home string, groupID int) ManagedSiteFile {
	return perSitePHPConfigFile(request, request.PHPVersion, home, groupID, nil, nil, transport.SiteFileTriggerCreate)
}
