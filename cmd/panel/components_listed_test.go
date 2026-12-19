package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
)

// D-055: Components lists only what can be installed here, or is installed.
// D-055: Bileşenler yalnız burada kurulabileni ya da kurulu olanı listeler.

// componentsAnswerFor seeds one fresh scan in which every catalogue component
// was observed, the installed ones present and every other one absent, and
// returns what GET /api/v1/managed-services answers on a Debian-family host.
func componentsAnswerFor(t *testing.T, installed ...string) managedServicesPayload {
	t.Helper()
	panel := newManagedServiceCachePanel(t)
	observations := make([]serviceObservation, 0, len(core.ManagedServices))
	for _, managed := range core.ManagedServices {
		if slices.Contains(installed, managed.ID) {
			observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: true, Status: "active (running)"})
		} else {
			observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: false, Status: "not_installed"})
		}
	}
	raw, err := json.Marshal(scanCacheDoc{Observations: observations})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := panel.db.GetDB().Exec(`INSERT INTO service_scan_cache (id, data, scanned_at) VALUES (1, ?, ?)`,
		string(raw), time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	panel.handleManagedServices(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/managed-services", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("GET = %d %s", recorder.Code, recorder.Body.String())
	}
	var payload managedServicesPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func listedRow(services []ManagedServiceResponse, id string) (ManagedServiceResponse, bool) {
	for _, service := range services {
		if service.ID == id {
			return service, true
		}
	}
	return ManagedServiceResponse{}, false
}

// Every profile and bundle of the answer names only rows the answer carries,
// which is what the page's decoder requires.
func assertAnswerNamesOnlyItsRows(t *testing.T, payload managedServicesPayload) {
	t.Helper()
	for _, profile := range payload.Profiles {
		for _, id := range profile.Services {
			if _, ok := listedRow(payload.Services, id); !ok {
				t.Fatalf("mail profile %s names %s, which is not listed", profile.ID, id)
			}
		}
	}
	for _, bundle := range payload.Bundles {
		for _, id := range append(append([]string{}, bundle.Components...), bundle.MissingComponents...) {
			if _, ok := listedRow(payload.Services, id); !ok {
				t.Fatalf("bundle %s names %s, which is not listed", bundle.ID, id)
			}
		}
	}
}

func TestComponentsListLeavesOutWhatCannotBeInstalledOnDebian(t *testing.T) {
	payload := componentsAnswerFor(t)
	for _, id := range []string{"apache", "exim", "phpmyadmin", "phppgadmin"} {
		if row, ok := listedRow(payload.Services, id); ok {
			t.Fatalf("%s is listed on a Debian server where it cannot be installed and is not installed: %+v", id, row)
		}
	}
	for _, id := range []string{"nginx", "postfix", "mariadb", "postgresql", "vsftpd", core.DBManagerServiceID} {
		if _, ok := listedRow(payload.Services, id); !ok {
			t.Fatalf("%s is missing from the list", id)
		}
	}
	for _, service := range payload.Services {
		if service.Unmanaged != nil {
			t.Fatalf("%s says it is not managed with nothing installed: %+v", service.ID, service)
		}
		if service.NotOffered && service.ID != core.DBManagerServiceID {
			t.Fatalf("%s is listed as not offered: %+v", service.ID, service)
		}
	}
	assertAnswerNamesOnlyItsRows(t, payload)
}

func TestComponentsListKeepsAnInstalledEximAndSaysWhatItBlocks(t *testing.T) {
	payload := componentsAnswerFor(t, "exim")
	exim, ok := listedRow(payload.Services, "exim")
	if !ok || !exim.Installed() {
		t.Fatalf("an installed Exim lost its row: %+v", exim)
	}
	if exim.Unmanaged == nil || !slices.Equal(exim.Unmanaged.Blocks, []string{"postfix"}) {
		t.Fatalf("the Exim row does not say it is not managed and blocks Postfix: %+v", exim.Unmanaged)
	}
	postfix, ok := listedRow(payload.Services, "postfix")
	if !ok || postfix.ConflictWith != "Exim" || postfix.NotOffered {
		t.Fatalf("Postfix is not closed by the conflict alone: %+v", postfix)
	}
	if _, ok := listedRow(payload.Services, "apache"); ok {
		t.Fatal("Apache is listed beside an installed Exim")
	}
	// The answer as JSON: the page reads "unmanaged" and its "blocks".
	raw, err := json.Marshal(exim)
	if err != nil {
		t.Fatal(err)
	}
	var wire map[string]any
	if err := json.Unmarshal(raw, &wire); err != nil {
		t.Fatal(err)
	}
	if unmanaged, ok := wire["unmanaged"].(map[string]any); !ok || len(unmanaged["blocks"].([]any)) != 1 {
		t.Fatalf("wire form of the Exim row: %s", raw)
	}
	assertAnswerNamesOnlyItsRows(t, payload)
}

func TestComponentsListWithPostfixInstalledHasNoEximRow(t *testing.T) {
	payload := componentsAnswerFor(t, "postfix")
	if row, ok := listedRow(payload.Services, "exim"); ok {
		t.Fatalf("Exim is listed beside an installed Postfix: %+v", row)
	}
	if postfix, ok := listedRow(payload.Services, "postfix"); !ok || postfix.Unmanaged != nil {
		t.Fatalf("the Postfix row: %+v", postfix)
	}
}

func TestComponentsListKeepsAnInstalledPHPToolAsBefore(t *testing.T) {
	payload := componentsAnswerFor(t, "phpmyadmin")
	tool, ok := listedRow(payload.Services, "phpmyadmin")
	if !ok || !tool.Installed() || tool.Unmanaged != nil {
		t.Fatalf("an installed phpMyAdmin must keep its row as before: %+v", tool)
	}
	if _, ok := listedRow(payload.Services, "phppgadmin"); ok {
		t.Fatal("phpPgAdmin is listed though it is not installed")
	}
}

// componentsClosedOnApt are the catalogue rows the panel cannot install on a
// Debian-family server (D-055): they are listed only when installed.
var componentsClosedOnApt = []string{"apache", "exim", "phpmyadmin", "phppgadmin"}

// Nobody has looked: a row that can be installed stays in its unknown state;
// a row that cannot be installed here is left out until a look finds it.
func TestComponentsListBeforeTheFirstLookKeepsOnlyWhatCanBeInstalled(t *testing.T) {
	panel := newManagedServiceCachePanel(t)
	recorder := httptest.NewRecorder()
	panel.handleManagedServices(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/managed-services", nil))
	var payload managedServicesPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Services) != len(core.ManagedServices)-len(componentsClosedOnApt) {
		t.Fatalf("unchecked server lists %d of %d components", len(payload.Services), len(core.ManagedServices))
	}
	for _, id := range componentsClosedOnApt {
		if row, ok := listedRow(payload.Services, id); ok {
			t.Fatalf("%s is listed before anybody looked: %+v", id, row)
		}
	}
	for _, id := range []string{"nginx", "postfix", "vsftpd", core.DBManagerServiceID} {
		if row, ok := listedRow(payload.Services, id); !ok || (id != core.DBManagerServiceID && row.IsInstalled != nil) {
			t.Fatalf("%s before the first look: %+v", id, row)
		}
	}
	assertAnswerNamesOnlyItsRows(t, payload)
}

// An installed Apache the owner put there keeps its row, says the panel does
// not manage it and that Nginx cannot be installed beside it; with Nginx also
// installed it blocks nothing.
func TestComponentsListKeepsAnInstalledApacheAndSaysItBlocksNginx(t *testing.T) {
	payload := componentsAnswerFor(t, "apache")
	apache, ok := listedRow(payload.Services, "apache")
	if !ok || !apache.Installed() || apache.Unmanaged == nil || !slices.Equal(apache.Unmanaged.Blocks, []string{"nginx"}) {
		t.Fatalf("installed Apache: %+v %+v", apache, apache.Unmanaged)
	}
	if nginx, ok := listedRow(payload.Services, "nginx"); !ok || nginx.ConflictWith != "Apache" || nginx.NotOffered {
		t.Fatalf("Nginx beside an installed Apache: %+v", nginx)
	}
	both := componentsAnswerFor(t, "apache", "nginx")
	if apache, _ := listedRow(both.Services, "apache"); apache.Unmanaged == nil || len(apache.Unmanaged.Blocks) != 0 {
		t.Fatalf("Apache beside an installed Nginx: %+v", apache.Unmanaged)
	}
	assertAnswerNamesOnlyItsRows(t, payload)
}

// The scan endpoint answers through the same rule in both its branches: a
// fresh stored scan, and a new reading of the host. The stored-scan branch
// reads the host the rows were built from (a pacman host here, where
// SpamAssassin is closed by the package family alone).
func TestComponentsScanAnswersThroughTheRule(t *testing.T) {
	t.Run("fresh stored scan", func(t *testing.T) {
		panel := newManagedServiceCachePanel(t)
		panel.pkgFamilyVal = "pacman"
		observations := []serviceObservation{}
		for _, managed := range core.ManagedServices {
			observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: false, Status: "not_installed"})
		}
		raw, err := json.Marshal(scanCacheDoc{Observations: observations})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := panel.db.GetDB().Exec(`INSERT INTO service_scan_cache (id, data, scanned_at) VALUES (1, ?, ?)`,
			string(raw), time.Now().UTC().Add(-time.Minute).Format(time.RFC3339)); err != nil {
			t.Fatal(err)
		}
		recorder := httptest.NewRecorder()
		panel.handleManagedServicesScan(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/managed-services/scan?max_age_seconds=300", nil))
		var payload managedServicesPayload
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &payload) != nil {
			t.Fatalf("scan = %d %s", recorder.Code, recorder.Body.String())
		}
		for _, id := range []string{"spamassassin", "apache", "exim", "phppgadmin"} {
			if _, ok := listedRow(payload.Services, id); ok {
				t.Fatalf("%s is listed on Arch where it cannot be installed", id)
			}
		}
		if _, ok := listedRow(payload.Services, "rspamd"); !ok {
			t.Fatal("Rspamd left the Arch list")
		}
		assertAnswerNamesOnlyItsRows(t, payload)
	})
	t.Run("new reading", func(t *testing.T) {
		panel, _, _, userID := newServiceStateAtomicPanel(t)
		recorder := httptest.NewRecorder()
		panel.handleManagedServicesScan(recorder, serviceStateAtomicRequest(http.MethodPost, "/api/v1/managed-services/scan", "", userID))
		var payload managedServicesPayload
		if recorder.Code != http.StatusOK || json.Unmarshal(recorder.Body.Bytes(), &payload) != nil {
			t.Fatalf("scan = %d %s", recorder.Code, recorder.Body.String())
		}
		for _, id := range componentsClosedOnApt {
			if _, ok := listedRow(payload.Services, id); ok {
				t.Fatalf("%s is listed after a reading found it absent", id)
			}
		}
		if redis, ok := listedRow(payload.Services, "redis"); !ok || !redis.Installed() {
			t.Fatalf("the installed Redis of the reading: %+v", redis)
		}
		assertAnswerNamesOnlyItsRows(t, payload)
	})
}

// The "not managed" mark on hosts outside Debian and Arch: on a platform not
// verified yet only the catalogue's own closure counts (installed Exim is
// marked, installed Nginx is not); on a dnf preview host an installed program
// the panel cannot install there is marked.
func TestComponentsListMarksUnmanagedOnUnverifiedAndDnfHosts(t *testing.T) {
	answer := func(host core.ManagedServiceHostProfile, installed ...string) []ManagedServiceResponse {
		observations := []serviceObservation{}
		for _, managed := range core.ManagedServices {
			present := slices.Contains(installed, managed.ID)
			observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: present, Status: map[bool]string{true: "active (running)", false: "not_installed"}[present]})
		}
		payload := managedServicesPayload{Services: catalogViewForHost(observations, host)}
		payload.leaveOutWhatCannotBeInstalled(host)
		return payload.Services
	}
	unverified := answer(core.ManagedServiceHostProfile{}, "exim", "nginx")
	if exim, ok := listedRow(unverified, "exim"); !ok || exim.Unmanaged == nil {
		t.Fatalf("installed Exim on an unverified platform: %+v", exim)
	}
	if nginx, ok := listedRow(unverified, "nginx"); !ok || nginx.Unmanaged != nil {
		t.Fatalf("installed Nginx on an unverified platform: %+v", nginx)
	}
	dnf := answer(core.ManagedServiceHostProfile{PackageFamily: "dnf", DistroFamily: "rhel", ServiceManager: "systemd", Architecture: "amd64"}, "redis")
	if redis, ok := listedRow(dnf, "redis"); !ok || !redis.Installed() || redis.Unmanaged == nil {
		t.Fatalf("installed Redis on a dnf preview host: %+v", redis)
	}
}

func TestComponentsListOnArchLeavesOutWhatArchCannotCarry(t *testing.T) {
	pacman := core.ManagedServiceHostProfile{PackageFamily: "pacman"}
	closed := []string{}
	for index := range core.ManagedServices {
		managed := &core.ManagedServices[index]
		if managed.ID != core.DBManagerServiceID && componentClosedHere(managed, pacman) {
			closed = append(closed, managed.ID)
		}
	}
	for _, id := range []string{"spamassassin", "phppgadmin", "exim", "apache"} {
		if !slices.Contains(closed, id) {
			t.Fatalf("%s is expected closed on Arch; closed = %v", id, closed)
		}
	}
	answer := func(installed map[string]bool) []ManagedServiceResponse {
		observations := []serviceObservation{}
		for _, managed := range core.ManagedServices {
			observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: installed[managed.ID], Status: map[bool]string{true: "active (running)", false: "not_installed"}[installed[managed.ID]]})
		}
		payload := managedServicesPayload{Services: catalogViewForHost(observations, pacman)}
		payload.leaveOutWhatCannotBeInstalled(pacman)
		return payload.Services
	}
	absent := answer(map[string]bool{})
	for _, id := range closed {
		if _, ok := listedRow(absent, id); ok {
			t.Fatalf("%s is listed on Arch though Arch cannot carry it and it is not installed", id)
		}
	}
	everything := map[string]bool{}
	for _, id := range closed {
		everything[id] = true
	}
	present := answer(everything)
	for _, id := range closed {
		row, ok := listedRow(present, id)
		if !ok || !row.Installed() {
			t.Fatalf("installed %s lost its row on Arch", id)
		}
	}
	if row, _ := listedRow(present, "spamassassin"); row.Unmanaged == nil || !slices.Equal(row.Unmanaged.Blocks, []string{"rspamd"}) {
		t.Fatalf("an installed SpamAssassin on Arch must say CelikPanel does not manage it and that it blocks Rspamd: %+v %+v", row, row.Unmanaged)
	}
	if row, _ := listedRow(present, "redis"); slices.Contains(closed, "redis") && (row.Unmanaged == nil || !slices.Equal(row.Unmanaged.Blocks, []string{"valkey"})) {
		t.Fatalf("an installed Redis on Arch must say it blocks Valkey: %+v %+v", row, row.Unmanaged)
	}
	// Installed blockers whose rival is installed too block nothing.
	both := map[string]bool{"spamassassin": true, "rspamd": true}
	if row, _ := listedRow(answer(both), "spamassassin"); row.Unmanaged == nil || len(row.Unmanaged.Blocks) != 0 {
		t.Fatalf("SpamAssassin beside an installed Rspamd: %+v", row.Unmanaged)
	}
}

// A platform that is not verified yet is not a fact about the system: only
// the rows' own closures count then.
func TestComponentsListOnAnUnverifiedPlatformKeepsAllButClosedRows(t *testing.T) {
	unverified := core.ManagedServiceHostProfile{}
	observations := []serviceObservation{}
	for _, managed := range core.ManagedServices {
		observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: false, Status: "not_installed"})
	}
	payload := managedServicesPayload{Services: catalogViewForHost(observations, unverified)}
	payload.leaveOutWhatCannotBeInstalled(unverified)
	if _, ok := listedRow(payload.Services, "exim"); ok {
		t.Fatal("Exim, closed in the catalogue, is listed on an unverified platform")
	}
	nginx, ok := listedRow(payload.Services, "nginx")
	if !ok || !nginx.NotOffered || nginx.NotOfferedKind != core.ManagedServiceInstallBlockDistribution {
		t.Fatalf("Nginx on an unverified platform: %+v", nginx)
	}
}

// A component a mail profile or a bundle names stays, so the answer stays
// whole on a preview family that can install none of them.
func TestComponentsListKeepsWhatAMailSetupNames(t *testing.T) {
	dnf := core.ManagedServiceHostProfile{PackageFamily: "dnf", DistroFamily: "rhel", ServiceManager: "systemd", Architecture: "amd64"}
	observations := []serviceObservation{}
	for _, managed := range core.ManagedServices {
		observations = append(observations, serviceObservation{ID: managed.ID, IsInstalled: false, Status: "not_installed"})
	}
	payload := managedServicesPayload{
		Services: catalogViewForHost(observations, dnf),
		Profiles: []MailProfileResponse{{ID: core.MailProfileCore, Services: []string{"postfix", "dovecot"}}},
		Bundles:  []BundleResponse{{ID: "web.nginx_php", Components: []string{"nginx", "php-fpm"}, MissingComponents: []string{"nginx", "php-fpm"}}},
	}
	payload.leaveOutWhatCannotBeInstalled(dnf)
	for _, id := range []string{"postfix", "dovecot", "nginx", "php-fpm"} {
		if _, ok := listedRow(payload.Services, id); !ok {
			t.Fatalf("%s, named by the answer, left the list", id)
		}
	}
	for _, id := range []string{"exim", "redis", "apache"} {
		if _, ok := listedRow(payload.Services, id); ok {
			t.Fatalf("%s is listed on a dnf preview host", id)
		}
	}
}

func TestServerSetupListLeavesOutWhatCannotBeInstalled(t *testing.T) {
	ids := func(catalog serverSetupComponentCatalog) []string {
		out := []string{}
		for _, row := range catalog.Components {
			out = append(out, row.ID)
		}
		return out
	}
	apt := core.ManagedServiceHostProfile{PackageFamily: "apt"}
	empty := buildServerSetupComponentCatalog(apt, nil, true)
	for _, id := range []string{"apache", "exim", "phpmyadmin", "phppgadmin"} {
		if slices.Contains(ids(empty), id) {
			t.Fatalf("the first setup lists %s on a Debian server where it cannot be installed", id)
		}
	}
	for _, id := range []string{"nginx", "postfix", "nftables", "certbot"} {
		if !slices.Contains(ids(empty), id) {
			t.Fatalf("the first setup lost %s", id)
		}
	}
	// Exim installed keeps its row and its existing note.
	withExim := buildServerSetupComponentCatalog(apt, []string{"exim"}, true)
	for _, row := range withExim.Components {
		if row.ID == "exim" && (!row.Installed || !slices.Contains(row.Blocks, "postfix") || row.RemoveCommand == "") {
			t.Fatalf("installed Exim row: %+v", row)
		}
	}
	if !slices.Contains(ids(withExim), "exim") || slices.Contains(ids(withExim), "apache") {
		t.Fatalf("with Exim installed: %v", ids(withExim))
	}
	// An unread inventory knows of nothing installed: what cannot be installed
	// here is left out; what can stays, waiting for the inventory.
	unread := buildServerSetupComponentCatalog(apt, nil, false)
	for _, id := range []string{"apache", "exim"} {
		if slices.Contains(ids(unread), id) {
			t.Fatalf("an unread inventory lists %s", id)
		}
	}
	for _, row := range unread.Components {
		if row.ID == "nginx" && (row.Supported || row.Reason != "server_setup_inventory_unavailable") {
			t.Fatalf("Nginx with an unread inventory: %+v", row)
		}
	}
	if !slices.Contains(ids(unread), "nginx") {
		t.Fatal("an unread inventory dropped Nginx")
	}
	// Arch: what Arch cannot carry leaves, and comes back when installed.
	pacman := core.ManagedServiceHostProfile{PackageFamily: "pacman"}
	if slices.Contains(ids(buildServerSetupComponentCatalog(pacman, nil, true)), "spamassassin") {
		t.Fatal("the first setup lists SpamAssassin on Arch")
	}
	if !slices.Contains(ids(buildServerSetupComponentCatalog(pacman, []string{"spamassassin"}, true)), "spamassassin") {
		t.Fatal("an installed SpamAssassin left the first setup's list on Arch")
	}
	// Every list still names only rows it carries.
	for _, catalog := range []serverSetupComponentCatalog{empty, withExim, buildServerSetupComponentCatalog(pacman, nil, true),
		buildServerSetupComponentCatalog(core.ManagedServiceHostProfile{PackageFamily: "dnf", DistroFamily: "rhel", ServiceManager: "systemd", Architecture: "amd64"}, nil, true)} {
		listed := ids(catalog)
		for _, preset := range catalog.Presets {
			for _, id := range preset {
				if !slices.Contains(listed, id) {
					t.Fatalf("a preset names %s, which is not listed", id)
				}
			}
		}
		for _, id := range catalog.RequiredComponents {
			if !slices.Contains(listed, id) {
				t.Fatalf("required %s is not listed", id)
			}
		}
		for _, row := range catalog.Components {
			for _, id := range row.Dependencies {
				if !slices.Contains(listed, id) {
					t.Fatalf("%s depends on %s, which is not listed", row.ID, id)
				}
			}
		}
	}
}
