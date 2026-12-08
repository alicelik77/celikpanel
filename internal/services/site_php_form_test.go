package services

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// R3-0: a site whose record names its own PHP service is read and accepted,
// and nothing of either form is written for it. The fixtures below are made
// by the tests (the per-site configuration as the design describes it: a
// [global] section and the site's pool section, rendered by the same
// functions as the shared pool, without user/group/socket owners, listening
// on /run/celikphp/<id>/php.sock).

// perSiteTestRoots points the PHP and per-site configuration folders at
// temporary folders, with a versioned PHP 8.4 layout.
func perSiteTestRoots(t *testing.T) (etc, perSite string) {
	t.Helper()
	etc, perSite = t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(etc, "8.4", "fpm", "pool.d"), 0o755); err != nil {
		t.Fatal(err)
	}
	oldEtc, oldPerSite := phpEtcDir, perSitePHPConfigDir
	phpEtcDir, perSitePHPConfigDir = etc, perSite
	t.Cleanup(func() { phpEtcDir, perSitePHPConfigDir = oldEtc, oldPerSite })
	return etc, perSite
}

// perSiteFixtureText is a per-site configuration a later release would
// write for site `siteID`.
func perSiteFixtureText(siteID int, own transport.SitePHPSettings, values poolValues) string {
	poolName := sitePoolName(siteID)
	block := sitePHPSettingsBlock(own, transport.SitePHPLimits{}, func() transport.SitePHPServerValues {
		return transport.SitePHPServerValues{}
	}, values.maxChildren)
	body := sitePoolBody(poolName, poolIdentity{user: "x", group: "x", listen: "x", listenOwner: "x", listenGroup: "x", listenMode: "0660"}, values, false, block)
	var lines []string
	for _, line := range strings.Split(body, "\n") {
		switch {
		case strings.HasPrefix(line, "user ="), strings.HasPrefix(line, "group ="),
			strings.HasPrefix(line, "listen.owner ="), strings.HasPrefix(line, "listen.group ="):
			continue
		case strings.HasPrefix(line, "listen ="):
			lines = append(lines, "listen = "+PerSitePHPListenPath(siteID), "listen.acl_users = www-data")
			continue
		}
		lines = append(lines, line)
	}
	return SealManagedTextWith(ManagedHeaderPrefixINI,
		"[global]\nerror_log = /proc/self/fd/2\nprocess_control_timeout = 20s\n\n"+strings.Join(lines, "\n"))
}

func writePerSiteFixture(t *testing.T, dir string, siteID int, text string) string {
	t.Helper()
	path := filepath.Join(dir, strconv.Itoa(siteID)+".conf")
	if err := os.WriteFile(path, []byte(text), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

// poolDirEntries lists the shared form's pool folder (nothing may appear).
func poolDirEntries(t *testing.T, etc string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(etc, "8.4", "fpm", "pool.d"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestSitePHPPlaceOfReadsTheFormFromTheRecordedSocketOnly(t *testing.T) {
	perSiteTestRoots(t)
	shared, err := SitePHPPlaceOf(12, "8.4", "/var/run/php/php8.4-fpm-site12.sock")
	if err != nil || shared.PerSite() || shared.Form != transport.SitePHPFormShared ||
		shared.Socket != "/var/run/php/php8.4-fpm-site12.sock" || shared.Unit != "php8.4-fpm.service" ||
		shared.ConfigPath != poolFilePath("8.4", "site12") || shared.PoolName != "site12" {
		t.Fatalf("shared place = %+v, %v", shared, err)
	}
	none, err := SitePHPPlaceOf(12, "8.4", "")
	if err != nil || none.PerSite() || none.Socket != PHPFPMSocketPath("8.4", "site12") {
		t.Fatalf("no recorded socket = %+v, %v", none, err)
	}
	own, err := SitePHPPlaceOf(12, "8.4", "/run/celikphp/12/php.sock")
	if err != nil || !own.PerSite() || own.Socket != "/run/celikphp/12/php.sock" ||
		own.Unit != "celikphp-12.service" || own.ConfigPath != filepath.Join(perSitePHPConfigDir, "12.conf") || own.PoolName != "site12" {
		t.Fatalf("per-site place = %+v, %v", own, err)
	}
	for _, refused := range []string{
		"/run/celikphp/13/php.sock",       // another site's service
		"/run/celikphp/012/php.sock",      // not the fixed pattern
		"/run/celikphp/12/../13/php.sock", // not the fixed pattern
		"/run/celikphp/12/php.socket",
		"/run/celikphp/12/",
	} {
		if place, err := SitePHPPlaceOf(12, "8.4", refused); err == nil {
			t.Fatalf("%s was read as %+v", refused, place)
		}
	}
	if form := SitePHPFormOf(12, "/run/celikphp/12/php.sock"); form != transport.SitePHPFormPerSite {
		t.Fatalf("form = %q", form)
	}
	if id, ok := PerSitePHPUnitSiteID("celikphp-7.service"); !ok || id != 7 {
		t.Fatalf("unit id = %d %v", id, ok)
	}
	for _, other := range []string{"celikphp-07", "celikphp-x.service", "php8.4-fpm", "celikphp-7.socket"} {
		if _, ok := PerSitePHPUnitSiteID(other); ok {
			t.Fatalf("%s read as a per-site unit", other)
		}
	}
}

func TestPerSitePoolConfigIsReadForThePoolPageAndOnlyForItsOwnSocket(t *testing.T) {
	etc, dir := perSiteTestRoots(t)
	values := poolValues{pm: "ondemand", maxChildren: 7, startServers: 2, minSpare: 1, maxSpare: 3, maxRequests: 500}
	path := writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{}, values))
	before, _ := os.ReadFile(path)

	config, err := NewPHPPoolManager().GetPerSitePoolConfig(12)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if config.Name != "site12" || config.PM != "ondemand" || config.PMMaxChildren != 7 ||
		config.Listen != "/run/celikphp/12/fpm/php.sock" || config.User != "" || config.ListenOwner != "" {
		t.Fatalf("config = %+v", config)
	}
	// N-B1: an earlier build's text, listening at the published path, is
	// read too (never an error page); its state read says Apply.
	earlier := strings.Replace(perSiteFixtureText(12, transport.SitePHPSettings{MemoryMB: 256}, values),
		"listen = "+PerSitePHPListenPath(12), "listen = "+PerSitePHPSocketPath(12), 1)
	writePerSiteFixture(t, dir, 12, earlier)
	if config, err := NewPHPPoolManager().GetPerSitePoolConfig(12); err != nil || config.Listen != PerSitePHPSocketPath(12) {
		t.Fatalf("earlier build's text: %+v %v", config, err)
	}
	if state := NewPHPPoolManager().ReadSitePHPSettings(transport.SitePHPSettingsSite{SiteID: 12, Username: "example",
		PHPVersion: "8.4", PHPForm: transport.SitePHPFormPerSite}); strings.Contains(state.Error, "does not match") || state.Own.MemoryMB != 256 {
		t.Fatalf("earlier build's text on the settings read: %+v", state)
	}
	if !PerSitePHPConfigListensEarlier(12) {
		t.Fatal("the earlier text is not recognised")
	}
	writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{}, values))
	if PerSitePHPConfigListensEarlier(12) {
		t.Fatal("this release's text is taken for an earlier build's")
	}
	before, _ = os.ReadFile(path)
	// The shared form's read of the same site finds no pool file.
	if _, err := NewPHPPoolManager().GetPoolConfig("8.4", "site12"); err == nil {
		t.Fatal("the shared read found a pool for a per-site site")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) || len(poolDirEntries(t, etc)) != 0 {
		t.Fatal("a read wrote something")
	}

	// Another site's socket, a second pool, an unknown section: not read.
	for name, text := range map[string]string{
		"other socket":   strings.Replace(perSiteFixtureText(12, transport.SitePHPSettings{}, values), "/run/celikphp/12/", "/run/celikphp/13/", 1),
		"second pool":    perSiteFixtureText(12, transport.SitePHPSettings{}, values) + "\n[site13]\nlisten = /run/celikphp/13/php.sock\n",
		"unknown":        perSiteFixtureText(12, transport.SitePHPSettings{}, values) + "\n[www]\nlisten = /run/php/x.sock\n",
		"no own section": "[global]\nerror_log = /proc/self/fd/2\n",
	} {
		writePerSiteFixture(t, dir, 12, text)
		if config, err := NewPHPPoolManager().GetPerSitePoolConfig(12); err == nil {
			t.Fatalf("%s: read as %+v", name, config)
		}
	}
}

func TestInspectSitePoolOfAPerSiteSiteReadsItsOwnConfiguration(t *testing.T) {
	etc, dir := perSiteTestRoots(t)
	values := defaultPoolValues()
	path := writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{}, values))
	before, _ := os.ReadFile(path)
	request := transport.SitePoolRequest{SiteID: 12, Username: "example", PHPVersion: "8.4",
		Operation: transport.SitePoolOperationInspect, PHPForm: transport.SitePHPFormPerSite}

	file, diff, _, err := NewPHPPoolManager().InspectSitePool(request)
	if err != nil {
		t.Fatal(err)
	}
	if file.Path != path || file.Kind != transport.SiteFileKindPHPPool || file.State != transport.SiteFileManagedUnchanged ||
		file.FileSHA256 != sha256Hex(before) || file.RenderSHA256 != "" || diff != "" {
		t.Fatalf("inspect = %+v diff %q", file, diff)
	}
	// An owner's line in it: shown as the owner's, still not written.
	if err := os.WriteFile(path, append(before, []byte("php_admin_value[upload_max_filesize] = 1G\n")...), 0o640); err != nil {
		t.Fatal(err)
	}
	if file, _, _, _ = NewPHPPoolManager().InspectSitePool(request); file.State == transport.SiteFileManagedUnchanged || file.State == transport.SiteFileAbsent {
		t.Fatalf("an edited configuration read as %s", file.State)
	}
	if len(poolDirEntries(t, etc)) != 0 {
		t.Fatal("an inspection wrote a pool file")
	}
}

func TestEveryPoolWriteOfAPerSiteSiteIsRefusedAndWritesNothing(t *testing.T) {
	etc, dir := perSiteTestRoots(t)
	path := writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{MemoryMB: 256}, defaultPoolValues()))
	before, _ := os.ReadFile(path)
	for _, operation := range []string{
		transport.SitePoolOperationSave, transport.SitePoolOperationSettings, transport.SitePoolOperationTake,
		transport.SitePoolOperationRecreate, transport.SitePoolOperationApply, transport.SitePoolOperationCreate,
		transport.SitePoolOperationSwitch,
	} {
		request := transport.SitePoolRequest{SiteID: 12, Username: "example", PHPVersion: "8.4", NewPHPVersion: "8.3",
			Operation: operation, PHPForm: transport.SitePHPFormPerSite,
			Values: &transport.SitePoolValues{PM: "static", PMMaxChildren: 9}, PHPSettings: transport.SitePHPSettings{MemoryMB: 64}}
		result, err := NewPHPPoolManager().ApplySitePool(request)
		if err != nil || result.Outcome != transport.SiteFileOutcomeRefused || result.Reason != transport.SiteFileReasonPerSitePHP ||
			result.Path != path || SiteFileApplied(result.Outcome) {
			t.Fatalf("%s: %+v, %v", operation, result, err)
		}
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatal("the per-site configuration was written")
	}
	if names := poolDirEntries(t, etc); len(names) != 0 {
		t.Fatalf("the shared form was written: %v", names)
	}
	if _, err := os.Stat(filepath.Join(etc, "8.3")); err == nil {
		t.Fatal("a switch wrote the target version's pool")
	}
}

func TestSitePHPSettingsOfAPerSiteSiteAreReadFromItsOwnConfiguration(t *testing.T) {
	etc, dir := perSiteTestRoots(t)
	values := poolValues{pm: "ondemand", maxChildren: 7, startServers: 2, minSpare: 1, maxSpare: 3, maxRequests: 500}
	writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{MemoryMB: 256, TimeS: 90}, values))
	if err := os.WriteFile(filepath.Join(etc, "8.4", "fpm", "php.ini"), []byte("memory_limit = 128M\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	state := NewPHPPoolManager().ReadSitePHPSettings(transport.SitePHPSettingsSite{SiteID: 12, Username: "example",
		PHPVersion: "8.4", PHPForm: transport.SitePHPFormPerSite})
	if state.Error != "" || state.PoolState != transport.SiteFileManagedUnchanged || state.Own.MemoryMB != 256 ||
		state.Own.TimeS != 90 || state.Processes != 7 || state.Server.MemoryLimit != "128M" {
		t.Fatalf("state = %+v", state)
	}
	// The same site read as the shared form finds no pool (what an earlier
	// release would have shown).
	shared := NewPHPPoolManager().ReadSitePHPSettings(transport.SitePHPSettingsSite{SiteID: 12, Username: "example", PHPVersion: "8.4"})
	if shared.PoolState != transport.SiteFileAbsent || shared.Own.MemoryMB != 0 {
		t.Fatalf("shared read = %+v", shared)
	}
	if len(poolDirEntries(t, etc)) != 0 {
		t.Fatal("a read wrote a pool file")
	}
	// Fix round (5c): a pool section that listens on another socket is not
	// read as the site's, as on the pool page.
	other := strings.Replace(perSiteFixtureText(12, transport.SitePHPSettings{MemoryMB: 256}, values),
		"listen = "+PerSitePHPListenPath(12), "listen = "+PerSitePHPListenPath(13), 1)
	writePerSiteFixture(t, dir, 12, other)
	if state := NewPHPPoolManager().ReadSitePHPSettings(transport.SitePHPSettingsSite{SiteID: 12, Username: "example",
		PHPVersion: "8.4", PHPForm: transport.SitePHPFormPerSite}); !strings.Contains(state.Error, "does not match managed socket") || state.Own.MemoryMB != 0 {
		t.Fatalf("another socket read = %+v", state)
	}
}

// Fix round (5c): the per-site configuration's size is bounded before it is
// read; a larger file is refused from its size.
func TestAnOversizedPerSiteConfigurationIsRefusedFromItsSize(t *testing.T) {
	_, dir := perSiteTestRoots(t)
	path := writePerSiteFixture(t, dir, 12, perSiteFixtureText(12, transport.SitePHPSettings{}, defaultPoolValues()))
	if err := os.Truncate(path, maxManagedSiteFileBytes+1); err != nil {
		t.Fatal(err)
	}
	if _, err := NewPHPPoolManager().GetPerSitePoolConfig(12); err == nil || !strings.Contains(err.Error(), "larger than CelikPanel reads") {
		t.Fatalf("oversized: %v", err)
	}
	if _, err := readManagedConfigUpTo(path, 10); !errors.Is(err, errManagedConfigTooLarge) {
		t.Fatalf("bound: %v", err)
	}
	if content, err := readManagedConfig(path); err != nil || len(content) != maxManagedSiteFileBytes+1 {
		t.Fatalf("the unbounded read changed: %d %v", len(content), err)
	}
}
