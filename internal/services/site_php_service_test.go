package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/sitesandbox"
	"github.com/alicelik/celikpanel/internal/transport"
)

// R3a part 1: the texts of a site's own PHP service, pinned for one fixture
// site, and the pool settings shared with the shared form's pool file.

const perSiteFixtureHome = "/var/www/celikpanel/sites/shop.example.com"

func perSiteFixtureHost(t *testing.T) {
	t.Helper()
	etc := t.TempDir()
	if err := os.MkdirAll(filepath.Join(etc, "8.4", "fpm", "pool.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	previousEtc, previousGroup := phpEtcDir, phpLookupGroup
	phpEtcDir = etc
	phpLookupGroup = func(name string) bool { return name == "www-data" }
	// The configuration folder stays /etc/celikpanel-php (the pinned texts
	// name it); nothing is there in a test guest, so the renders read nothing.
	if _, err := os.Lstat(PerSitePHPConfigPath(12)); err == nil {
		t.Skip("this machine has a site 12 PHP service configuration")
	}
	t.Cleanup(func() { phpEtcDir, phpLookupGroup = previousEtc, previousGroup })
}

func perSiteFixtureService() PerSitePHPService {
	return PerSitePHPService{
		SiteID: 12, Version: "8.4", User: "shop_example_com", Group: "shop_example_com", Home: perSiteFixtureHome,
		Caps: sitesandbox.Caps{SystemdVersion: 257, BPFFramework: true, CgroupV2: true, NFTSocketCgroup: true},
	}
}

const perSiteFixtureUnit = `# The PHP service of site 12 (PHP 8.4), written by CelikPanel (docs/SITE-SANDBOX.md).
# It runs inside the site's limits and protection, and without CelikPanel:
#   systemctl status celikphp-12 ; journalctl -u celikphp-12 ; systemctl reload celikphp-12
# Its PHP-FPM settings are in /etc/celikpanel-php/12.conf. Your own unit settings go in
# /etc/systemd/system/celikphp-12.service.d/*.conf (systemd drop-ins); CelikPanel never writes or removes them.
# It starts with the server and with php8.4-fpm.service; a stop or restart of php8.4-fpm.service stops or restarts it; systemctl disable celikphp-12 keeps it from starting with either.
# An edit to this file is kept: CelikPanel then shows the difference and asks before writing it again.
# Sitenin kendi PHP hizmeti; CelikPanel olmadan da calisir. Bu dosyadaki bir degisiklik korunur.
# celikpanel-sandbox-generation: 3
# celikpanel-php-site: 8.4
[Unit]
Description=CelikPanel PHP 8.4 of site 12
After=network.target
PartOf=php8.4-fpm.service
StartLimitIntervalSec=600
StartLimitBurst=10
Requires=celikpanel-sitebind@celikphp-12.service
After=celikpanel-sitebind@celikphp-12.service

[Service]
Type=notify
User=shop_example_com
Group=shop_example_com
ReadWritePaths=-/run/celikphp/12
ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-site-helper egress-add --unit=celikphp-12.service
ExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-prepare --site=12
ExecStart=/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/12.conf
ExecStartPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-lock --site=12
ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-site-helper egress-remove --unit=celikphp-12.service
ExecStopPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-unpublish --site=12
ExecReload=/bin/kill -USR2 $MAINPID
Restart=on-failure
RestartSec=3
KillSignal=SIGQUIT
TimeoutStopSec=40
OOMPolicy=continue
Slice=celiksite_12.slice
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
PrivateDevices=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectKernelLogs=yes
ProtectClock=yes
ProtectHostname=yes
ProtectProc=invisible
PrivateIPC=yes
RestrictRealtime=yes
RestrictNamespaces=yes
LockPersonality=yes
RemoveIPC=yes
CapabilityBoundingSet=
AmbientCapabilities=
SystemCallArchitectures=native
SystemCallFilter=@system-service
SystemCallFilter=~@debug @mount @raw-io @reboot @swap @module @cpu-emulation @obsolete @keyring process_vm_readv process_vm_writev
SystemCallFilter=~io_uring_setup io_uring_enter io_uring_register
SystemCallErrorNumber=EPERM
RestrictAddressFamilies=AF_INET AF_INET6 AF_UNIX AF_NETLINK
UMask=0022
TemporaryFileSystem=/var/www/celikpanel:ro
BindPaths=/run/celikpanel-sandbox/celikphp-12.service/app:/var/www/celikpanel/sites/shop.example.com
BindReadOnlyPaths=/etc/celikpanel-passwd/shop_example_com/passwd:/etc/passwd /etc/celikpanel-passwd/shop_example_com/group:/etc/group
InaccessiblePaths=-/run/celikpanel -/run/php -/run/php-fpm -/etc/celikpanel -/var/lib/celikpanel -/var/lib/celikpanel-agent -/var/lib/celikpanel-agent-private -/var/log/celikpanel -/root -/opt/celikpanel/toolchains -/var/spool/postfix -/etc/nginx -/etc/apache2 -/etc/httpd -/var/log -/etc/postfix -/etc/exim4 -/var/spool/exim4 -/var/lib/exim4 -/etc/exim -/etc/mail -/var/spool/exim -/etc/postfwd -/etc/dovecot -/etc/opendkim -/var/mail -/etc/letsencrypt -/etc/bind -/var/cache/bind -/etc/named.conf -/var/named -/etc/powerdns -/var/lib/powerdns -/etc/systemd/system -/run/systemd/transient -/run/systemd/userdb -/run/dbus -/etc/ssh/sshd_config.d -/etc/vsftpd -/etc/cron.allow -/etc/at.allow -/etc/passwd- -/etc/group- -/var/backups -/etc/subuid -/etc/subuid- -/etc/subgid -/etc/subgid- -/etc/celikpanel-reach -/run/celikpanel-reach -/var/cache/celikpanel -/var/lib/celikpanel-dkim -/var/lib/celikpanel-site-certificates -/var/lib/celikpanel-acme -/var/lib/celikpanel-postfwd -/var/lib/celikpanel-quota-warning -/var/lib/celikpanel-mail-renewal -/var/lib/celikpanel-imports -/var/lib/celikpanel-webmail -/run/systemd/units -/run/systemd/sessions -/run/systemd/users -/run/utmp -/etc/ssl/celikpanel -/var/www/celikpanel/access -/run/celikpanel-sandbox -/run/celikpanel-ftp
IPAddressDeny=169.254.0.0/16 fe80::/10 fd00:ec2::254/128 100.100.100.200/32
LogRateLimitIntervalSec=30s
LogRateLimitBurst=1000
LimitNOFILE=8192
LimitCORE=0
SocketBindDeny=any
ProtectControlGroups=strict

[Install]
WantedBy=multi-user.target php8.4-fpm.service
`

func TestThePerSitePHPUnitTextIsPinned(t *testing.T) {
	perSiteFixtureHost(t)
	text, err := RenderPerSitePHPUnit(perSiteFixtureService())
	if err != nil {
		t.Fatal(err)
	}
	if text != perSiteFixtureUnit {
		t.Fatalf("unit text changed:\n%s", text)
	}
	// The load-bearing settings and the ones the php kind must not carry.
	for _, want := range []string{"UMask=0022", "OOMPolicy=continue", "Restart=on-failure", "KillSignal=SIGQUIT", "PartOf=php8.4-fpm.service", "Type=notify"} {
		if !strings.Contains(text, want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	// alpha.157 ninth fix round: no RestrictSUIDSGID= (the site's applications
	// make folders in its set-group-ID document folders).
	for _, never := range []string{"MemoryDenyWriteExecute", "ProcSubset", "NoExecPaths", "PrivatePIDs", "Requires=php", "BindsTo=", "MemoryMax=", "CPUQuota=", "TasksMax=", "RestrictSUIDSGID"} {
		if strings.Contains(text, never) {
			t.Errorf("the php kind carries %s", never)
		}
	}
	// R3-0's reader takes the last ExecStart line's program.
	execStarts := 0
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "ExecStart=") {
			execStarts++
		}
	}
	if execStarts != 1 {
		t.Fatalf("%d ExecStart lines, R3-0's form is exactly one", execStarts)
	}
	// R3a fix round: A-B1's root step right after the start (the sites' own
	// helper copy, the site's number only); L-B2: every helper call and the
	// bind unit are the ones no earlier release manages; A-M5: the system bus
	// is hidden; 13 Dec 2026: then the additional logins' closed-in folders;
	// R4b: the bus is in the one list of every kind, which ends with them;
	// R4c: the sandbox helper's folder comes right before the logins' folder.
	for _, want := range []string{
		"ExecStart=/usr/sbin/php-fpm8.4 -F -O -y /etc/celikpanel-php/12.conf\nExecStartPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-lock --site=12\n",
		"Requires=celikpanel-sitebind@celikphp-12.service\n", " -/run/dbus ", " -/var/www/celikpanel/access -/run/celikpanel-sandbox -/run/celikpanel-ftp\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, "/sandbox-helper ") || strings.Contains(text, "celikpanel-sandbox@") {
		t.Errorf("the unit calls a helper copy or bind template an earlier release manages")
	}
	// R3a second fix round (N-B1): the step that publishes comes right after
	// ExecStart, the one that takes the published name away after the egress
	// line (whose failure is ignored, so both always run), and nothing else
	// stops or starts in between. alpha.157 seventh fix round (two lab
	// findings, 4 Dec 2026): NO RuntimeDirectory= (systemd bound the
	// account's folder as a mount of its own, across which the lock's hard
	// link failed with "invalid cross-device link", and a reload gave the
	// folder back to the account); the site's folder is the one writable path
	// WITH the "-" (without it the start fails with 226/NAMESPACE: the
	// namespace is built before the prepare step has made the folder); the
	// prepare step comes right before ExecStart.
	for _, want := range []string{
		"\nGroup=shop_example_com\nReadWritePaths=-/run/celikphp/12\nExecStartPre=",
		"\nExecStartPre=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-prepare --site=12\nExecStart=/usr/sbin/php-fpm8.4 ",
		"ExecStopPost=-+/usr/lib/celikpanel-sandbox/sandbox-site-helper egress-remove --unit=celikphp-12.service\nExecStopPost=+/usr/lib/celikpanel-sandbox/sandbox-site-helper php-socket-unpublish --site=12\nExecReload=",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(text, "RuntimeDirectory") {
		t.Errorf("the unit asks systemd for a runtime folder:\n%s", text)
	}
	if strings.Count(text, "ReadWritePaths=") != 1 || strings.Count(text, "php-socket-prepare") != 1 || strings.Count(text, "php-socket-unpublish") != 1 {
		t.Errorf("one writable path, one prepare and one unpublish line, got:\n%s", text)
	}
}

// R3a second fix round (N-B1): the pool listens in the account's runtime
// folder; the web server's path, the record's and every root reader's stays
// the published one, unchanged since R3-0 (an earlier release's vhosts and
// records name it).
func TestThePoolListensInTheAccountsFolderAndTheWebServersPathIsUnchanged(t *testing.T) {
	if got := PerSitePHPListenPath(12); got != "/run/celikphp/12/fpm/php.sock" {
		t.Fatalf("listen path %q", got)
	}
	if got := PerSitePHPSocketPath(12); got != "/run/celikphp/12/php.sock" {
		t.Fatalf("the web server's path moved: %q", got)
	}
	// alpha.157 seventh fix round: the unit's one writable path, the site's
	// socket folder, holds both names; sitesandbox's proof names the same.
	if got := PerSitePHPSocketFolder(12); got+"/"+sitesandbox.PHPListenFolder+"/php.sock" != PerSitePHPListenPath(12) ||
		got+"/php.sock" != PerSitePHPSocketPath(12) || got != sitesandbox.PHPSocketFolder(12) {
		t.Fatalf("the socket folder %q does not hold the listen path and the published path", got)
	}
	if id, ok := PerSitePHPSocketSiteID(PerSitePHPSocketPath(12)); !ok || id != 12 {
		t.Fatal("the published path is not the per-site socket the readers know")
	}
	if _, ok := PerSitePHPSocketSiteID(PerSitePHPListenPath(12)); ok {
		t.Fatal("the account's listen path is taken as a socket a vhost or record may name")
	}
}

// R3a part 5: the one tie between a site's own PHP service and its version's
// shared PHP-FPM service is PartOf=, so (lab, 2 Dec 2026, item 9) a package
// upgrade's or an owner's restart of php<ver>-fpm restarts the site's service
// when it runs and leaves it stopped when it is stopped, a stop of php<ver>-fpm
// stops it, and a start of php<ver>-fpm never starts it. No Requires=, Wants=,
// BindsTo= or Requisite= on the shared service: the site's service starts at
// boot by its own [Install] line, and a shared service that fails or is
// stopped by its owner never keeps it from starting.
func TestASitesOwnPHPServiceIsTiedToItsVersionByPartOfAlone(t *testing.T) {
	perSiteFixtureHost(t)
	for _, version := range []string{"8.4", "8.3"} {
		if err := os.MkdirAll(filepath.Join(phpEtcDir, version, "fpm", "pool.d"), 0o755); err != nil {
			t.Fatal(err)
		}
		service := perSiteFixtureService()
		service.Version = version
		text, err := RenderPerSitePHPUnit(service)
		if err != nil {
			t.Fatal(err)
		}
		shared := PerSitePHPSharedUnit(version)
		var partOf []string
		for _, line := range strings.Split(text, "\n") {
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			switch key {
			case "PartOf":
				partOf = append(partOf, value)
			case "Requires", "Wants", "BindsTo", "Requisite", "Upholds", "PropagatesStopTo", "PropagatesReloadTo", "StopPropagatedFrom", "ReloadPropagatedFrom":
				if strings.Contains(value, "fpm") {
					t.Errorf("PHP %s: %s=%s ties the site's service to the shared service beyond PartOf=", version, key, value)
				}
			}
		}
		if len(partOf) != 1 || partOf[0] != shared {
			t.Fatalf("PHP %s: PartOf lines %q, want exactly %q", version, partOf, shared)
		}
		// R3a fix round (L-S4): it starts at boot by itself AND with its
		// version's shared service (an owner's stop and start of it, or a
		// package step that does that, brings the site back).
		if !strings.Contains(text, "\n[Install]\nWantedBy=multi-user.target "+shared+"\n") {
			t.Fatalf("PHP %s: the site's service does not start at boot and with %s", version, shared)
		}
		if !strings.Contains(text, "# It starts with the server and with "+shared+"; a stop or restart of "+shared+" stops or restarts it;") {
			t.Fatalf("PHP %s: the unit's header does not say what starts and stops it", version)
		}
	}
}

func TestThePerSitePHPUnitLeavesOutWhatAnOlderSystemdLacks(t *testing.T) {
	perSiteFixtureHost(t)
	service := perSiteFixtureService()
	// Ubuntu 24.04: systemd 255 without the BPF framework.
	service.Caps = sitesandbox.Caps{SystemdVersion: 255, CgroupV2: true, NFTSocketCgroup: true}
	text, err := RenderPerSitePHPUnit(service)
	if err != nil {
		t.Fatal(err)
	}
	for _, never := range []string{"SocketBindDeny", "ProtectControlGroups=strict", "PrivatePIDs"} {
		if strings.Contains(text, never) {
			t.Errorf("systemd 255 without BPF got %s", never)
		}
	}
	// 10 Dec 2026: the address block holds without the BPF framework.
	if !strings.Contains(text, "\n"+sitesandbox.AddressBlockLine()+"\n") {
		t.Errorf("systemd 255 without BPF has no address block")
	}
	for _, want := range []string{"ProtectControlGroups=yes", "OOMPolicy=continue", "ProtectProc=invisible", "PrivateIPC=yes"} {
		if !strings.Contains(text, want+"\n") {
			t.Errorf("missing %s", want)
		}
	}
	// A host whose systemd version is unknown gets no unit at all.
	service.Caps = sitesandbox.Caps{}
	if _, err := RenderPerSitePHPUnit(service); err == nil {
		t.Fatal("rendered a unit for a host whose systemd version is unknown")
	}
}

func TestThePerSitePHPUnitRefusesAnythingButTheSiteHome(t *testing.T) {
	perSiteFixtureHost(t)
	for _, home := range []string{
		perSiteFixtureHome + "/public_html",
		"/var/www/celikpanel/sites",
		"/var/www/celikpanel/sites/Shop.example.com",
		"/var/www/celikpanel/sites/.wordpress-stage-1-x",
		"/home/shop",
	} {
		service := perSiteFixtureService()
		service.Home = home
		if _, err := RenderPerSitePHPUnit(service); err == nil {
			t.Errorf("rendered a unit binding %s", home)
		}
	}
	service := perSiteFixtureService()
	service.User = "root"
	if _, err := RenderPerSitePHPUnit(service); err == nil {
		t.Fatal("rendered a unit running as root")
	}
}

const perSiteFixtureConfig = `; The PHP service of site 12 (celikphp-12), written by CelikPanel. A line you add or change here is kept:
; CelikPanel then shows the difference and asks before writing this file again.
; Buraya eklediğiniz ya da değiştirdiğiniz satır korunur; CelikPanel yeniden yazmadan önce sorar.
[global]
; A master that does not run as root writes its notices to the journal only this way: journalctl -u celikphp-12
error_log = syslog
; A reload or a stop lets the requests in flight finish for up to this long.
process_control_timeout = 20s
[site12]
listen = /run/celikphp/12/fpm/php.sock
listen.acl_users = www-data
listen.mode = 0660
pm = ondemand
pm.max_children = 5
pm.start_servers = 2
pm.min_spare_servers = 1
pm.max_spare_servers = 3
pm.max_requests = 500
chdir = /
catch_workers_output = yes
ping.path = /celikpanel-fpm-ping
php_admin_value[session.save_path] = /var/www/celikpanel/sites/shop.example.com/.php/sessions
php_admin_value[session.gc_probability] = 1
` + sitePHPMailComment + sitePHPMailLineWant + "\n"

func perSiteFixtureRequest() transport.SitePoolRequest {
	return transport.SitePoolRequest{SiteID: 12, Username: "shop_example_com", PHPVersion: "8.4", Operation: transport.SitePoolOperationCreate}
}

func TestThePerSitePHPConfigurationTextIsPinned(t *testing.T) {
	perSiteFixtureHost(t)
	file := perSitePHPConfigFile(perSiteFixtureRequest(), "8.4", perSiteFixtureHome, 0, nil, nil, transport.SiteFileTriggerCreate)
	if file.Body != perSiteFixtureConfig {
		t.Fatalf("configuration text changed:\n%s", file.Body)
	}
	if file.Path != PerSitePHPConfigPath(12) || file.Kind != transport.SiteFileKindPHPPool || file.HeaderPrefix != ManagedHeaderPrefixINI {
		t.Fatalf("file %+v", file)
	}
	// R3-0's readers accept it: only [global] and [site12], the pool section
	// listening on the site's own socket.
	section, err := perSitePoolSection([]byte(SealManagedTextWith(ManagedHeaderPrefixINI, file.Body)), 12)
	if err != nil {
		t.Fatal(err)
	}
	if err := perSitePoolListensOnItsOwnSocket(section, 12); err != nil {
		t.Fatal(err)
	}
}

// The pool settings are the shared form's text with exactly the design's
// differences, also with the site's own settings and the uploads-off line.
func TestThePerSitePoolSettingsAreTheSharedPoolsButForTheListedDifferences(t *testing.T) {
	perSiteFixtureHost(t)
	request := perSiteFixtureRequest()
	request.Uploads = transport.SitePoolUploadsOff
	values := poolValues{pm: "dynamic", maxChildren: 7, startServers: 2, minSpare: 1, maxSpare: 3, maxRequests: 400}
	own := transport.SitePHPSettings{MemoryMB: 256, TimeS: 60, Timezone: "Europe/Istanbul"}
	shared := sitePoolFile(request, "8.4", &values, &own, transport.SiteFileTriggerCreate).Body
	perSite := perSitePHPConfigFile(request, "8.4", perSiteFixtureHome, 0, &values, &own, transport.SiteFileTriggerCreate).Body
	after := func(body string) []string {
		_, rest, ok := strings.Cut(body, "[site12]\n")
		if !ok {
			t.Fatalf("no pool section in\n%s", body)
		}
		return strings.Split(rest, "\n")
	}
	sharedLines, perSiteLines := after(shared), after(perSite)
	removed := map[string]bool{
		"user = shop_example_com": true, "group = shop_example_com": true,
		"listen = /var/run/php/php8.4-fpm-site12.sock": true,
		"listen.owner = www-data":                      true, "listen.group = www-data": true,
	}
	added := map[string]bool{
		"listen = /run/celikphp/12/fpm/php.sock": true, "listen.acl_users = www-data": true,
		"catch_workers_output = yes": true, "ping.path = /celikpanel-fpm-ping": true,
		"php_admin_value[session.save_path] = /var/www/celikpanel/sites/shop.example.com/.php/sessions": true,
		"php_admin_value[session.gc_probability] = 1":                                                   true,
	}
	var keptShared, keptPerSite []string
	for _, line := range sharedLines {
		if !removed[line] {
			keptShared = append(keptShared, line)
		} else {
			delete(removed, line)
		}
	}
	for _, line := range perSiteLines {
		if !added[line] {
			keptPerSite = append(keptPerSite, line)
		} else {
			delete(added, line)
		}
	}
	if len(removed) != 0 || len(added) != 0 {
		t.Fatalf("differences not as listed: not removed %v, not added %v", removed, added)
	}
	if strings.Join(keptShared, "\n") != strings.Join(keptPerSite, "\n") {
		t.Fatalf("the rest differs:\nshared:\n%s\nper-site:\n%s", strings.Join(keptShared, "\n"), strings.Join(keptPerSite, "\n"))
	}
	for _, want := range []string{"pm.max_children = 7", poolUploadsOffLine, sitePHPOwnMarker} {
		if !strings.Contains(perSite, want) {
			t.Errorf("per-site text lacks %q", want)
		}
	}
}
