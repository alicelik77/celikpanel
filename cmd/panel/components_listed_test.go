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

// Nobody has looked: every row stays, the closed ones included.
func TestComponentsListKeepsEveryRowNobodyHasLookedAt(t *testing.T) {
	panel := newManagedServiceCachePanel(t)
	recorder := httptest.NewRecorder()
	panel.handleManagedServices(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/managed-services", nil))
	var payload managedServicesPayload
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if len(payload.Services) != len(core.ManagedServices) {
		t.Fatalf("unchecked server lists %d of %d components", len(payload.Services), len(core.ManagedServices))
	}
	for _, id := range []string{"apache", "exim", "phpmyadmin", "phppgadmin"} {
		if row, ok := listedRow(payload.Services, id); !ok || row.IsInstalled != nil {
			t.Fatalf("%s: %+v", id, row)
		}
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
	if row, _ := listedRow(present, "spamassassin"); row.Unmanaged == nil {
		t.Fatalf("an installed SpamAssassin on Arch does not say CelikPanel does not manage it: %+v", row)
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
	// An unread inventory keeps every row, as before.
	unread := buildServerSetupComponentCatalog(apt, nil, false)
	for _, id := range []string{"apache", "exim"} {
		if !slices.Contains(ids(unread), id) {
			t.Fatalf("an unread inventory dropped %s", id)
		}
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
