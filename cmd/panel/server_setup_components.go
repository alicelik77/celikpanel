package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/dnsengineartifact"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A nil customization preserves the exact legacy preset and serialized plan.
// An explicit empty selection is meaningful and never falls back to a preset.
// Versions (alpha.111) is additive and omitted when empty: a component id ->
// the exact package the owner chose instead of the distribution's default
// (php8.3-fpm, postgresql-17). It becomes the service step's Package
// qualifier; the install preflight still requires the vendor repository.
// Versions: bilesen -> secilen tam paket; bossa yazilmaz.
type serverSetupCustomization struct {
	Components []string          `json:"components"`
	Versions   map[string]string `json:"versions,omitempty"`
}

type serverSetupComponentChoice struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Category     string   `json:"category"`
	Dependencies []string `json:"dependencies"`
	Conflicts    []string `json:"conflicts"`
	Supported    bool     `json:"supported"`
	Installed    bool     `json:"installed"`
	Reason       string   `json:"reason,omitempty"`
	// Additive (alpha.111). Wizard says what the wizard does with the row:
	// "choice" (the owner ticks it), "required" (every setup installs it),
	// "automatic" (prepared only when the selection needs it), "dns" (the
	// DNS step chooses the DNS software), "unavailable" (CelikPanel has no
	// integration yet) or "components" (installs from the Components page,
	// for example after its required vendor repository is enabled).
	// Wizard: sihirbazin satirla ne yaptigi.
	Wizard           string                        `json:"wizard"`
	InstalledVersion string                        `json:"installed_version,omitempty"`
	CandidateVersion string                        `json:"candidate_version,omitempty"`
	Repo             *serverSetupComponentRepo     `json:"repo,omitempty"`
	Versions         []serverSetupComponentVersion `json:"versions,omitempty"`
	// Additive (bag 1). Blocks: on an installed component that holds the
	// seat a setup choice needs (Exim for Postfix), the choices it keeps
	// from being set up. RemoveCommand: the command the server's owner runs
	// on this server to remove it, only where it was checked; the panel
	// never runs that command (D-022). RemoveDeletes: the settings directory
	// that command also deletes (correction round, S2).
	// Blocks: bu kurulu bilesenin kurulmasini engelledigi secimler.
	Blocks        []string `json:"blocks,omitempty"`
	RemoveCommand string   `json:"remove_command,omitempty"`
	RemoveDeletes string   `json:"remove_deletes,omitempty"`
	// RemoveOffer (additive, D-055's amendment of 19 December 2026): the
	// setup offers to remove this blocker itself, on the owner's
	// confirmation on the screen after the removal preview has shown what is
	// deleted (core.SetupOffersMailServerRemoval: an installed Exim holding
	// the SMTP-server seat on Debian or Ubuntu). The removal is Components'
	// Uninstall. An answer without it shows the owner's command only.
	// RemoveOffer: kurulum bu engeli sahibin onayıyla kaldırmayı önerir.
	RemoveOffer bool `json:"remove_offer,omitempty"`
	// Advice (additive, 23 Dec 2026): why an offered row is not chosen
	// beforehand (server_setup_antivirus.go).
	Advice string `json:"advice,omitempty"`
}

// serverSetupComponentRepo is the vendor repository a component can take
// other versions from, with its state on this server: "enabled", "disabled"
// or "unknown" (not read; never shown as disabled).
type serverSetupComponentRepo struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Required bool   `json:"required,omitempty"`
	State    string `json:"state"`
}

// serverSetupComponentVersion is one version the wizard can offer. The
// distribution's (empty package) is first and recommended. A vendor version is
// available only from an enabled repository; a locked entry carries the reason
// ("repository_disabled", "repository_unknown") and names no package.
type serverSetupComponentVersion struct {
	Package   string `json:"package"`
	Version   string `json:"version,omitempty"`
	Source    string `json:"source"`
	Available bool   `json:"available"`
	Reason    string `json:"reason,omitempty"`
}

// serverSetupDNSEngineChoice says whether the DNS step may offer one DNS
// software for one role ("main" = a pair's primary, "backup" = secondary,
// "own" = one server keeping its own DNS) on this server, and why not. It
// mirrors the review's own blockers; the review stays the authority.
type serverSetupDNSEngineChoice struct {
	ID               string `json:"id"`
	Role             string `json:"role"`
	Offered          bool   `json:"offered"`
	Reason           string `json:"reason,omitempty"`
	InstalledVersion string `json:"installed_version,omitempty"`
	CandidateVersion string `json:"candidate_version,omitempty"`
	// Active (alpha.114): this is the DNS software the server runs now. Setup
	// never switches it, so the wizard shows it as one fixed line instead of
	// a choice whose other card explains the refusal (owner report, Boston).
	// Sunucunun su an calistirdigi DNS yazilimi; sihirbaz sabit satir gosterir.
	Active bool `json:"active,omitempty"`
}

type serverSetupComponentCatalog struct {
	Version            int                          `json:"version"`
	InventoryState     string                       `json:"inventory_state"`
	Presets            map[string][]string          `json:"presets"`
	RequiredComponents []string                     `json:"required_components"`
	Components         []serverSetupComponentChoice `json:"components"`
	// Additive (alpha.111).
	DNSEngines []serverSetupDNSEngineChoice `json:"dns_engines,omitempty"`
	Host       *serverSetupCatalogHost      `json:"host,omitempty"`
}

// serverSetupCatalogHost names the verified system the versions come from.
type serverSetupCatalogHost struct {
	DistroID  string `json:"distro_id,omitempty"`
	VersionID string `json:"version_id,omitempty"`
}

type serverSetupPlanComponent struct {
	ID        string `json:"id"`
	Selected  bool   `json:"selected"`
	Required  bool   `json:"required"`
	Installed bool   `json:"installed"`
}

var serverSetupRequiredComponents = []string{"nftables", "certbot"}

// serverSetupReplacedComponents (slice S4, 13 December 2026, D-050): the PHP
// database tools are no longer a choice of the wizard; the database tool the
// panel carries takes their place. A draft saved with one keeps loading (the
// wizard then asks to take the saved choice out of the plan), setup never
// installs one and never waits for one, and an installed copy is left
// exactly as it is.
// PHP veritabanı araçları artık sihirbazın seçimi değildir; kaydedilmiş
// taslak yüklenmeye devam eder, kurulum onları kurmaz ve beklemez.
var serverSetupReplacedComponents = []string{"phpmyadmin", "phppgadmin"}

func serverSetupReplacedComponent(id string) bool {
	return slices.Contains(serverSetupReplacedComponents, id)
}

// serverSetupComponentWizardRole decides, from the catalogue alone, what the
// wizard does with a component (owner decision 2026-10-26: the wizard's list
// comes from the same catalogue as the Components page). A component added to
// the catalogue becomes a choice by itself unless the catalogue says why not:
// DNS software has its own ownership workflow, cron is prepared only when a
// site needs it, an integration-pending service stays closed, and a service
// that exists only in a vendor repository installs from Components, where
// that repository is reviewed and enabled. Mail's core services remain
// installed only by the audited mail profiles (buildServerSetupPlan).
// Sihirbazin bir bilesenle ne yaptigi yalniz katalogdan cikar.
func serverSetupComponentWizardRole(service *core.ManagedService) string {
	switch {
	case service == nil:
		return "unavailable"
	case slices.Contains(serverSetupRequiredComponents, service.ID):
		return "required"
	case service.ID == core.NativeCronServiceID:
		return "automatic"
	case managedDNSEngineService(service) || service.Category == "dns":
		return "dns"
	case service.AdminOnly:
		// Developer toolchains: the administrator installs them from Components.
		return "components"
	case serverSetupReplacedComponent(service.ID):
		return "replaced"
	case service.InstallDisabledReason != "":
		return "unavailable"
	case service.Repo != nil && service.Repo.Required:
		return "components"
	case !serverSetupHelperUnitsObservable(service):
		return "components"
	default:
		return "choice"
	}
}

// serverSetupHelperUnitsObservable: setup's final check proves every helper
// unit of a chosen service running (server_setup_readiness.go), so a helper
// the service scanner cannot see (SpamAssassin's spamass-milter today) would
// leave setup waiting for ever. Such a service installs from Components.
// Tarayicinin goremedigi yardimci birimli servis Bilesenler'den kurulur.
func serverSetupHelperUnitsObservable(service *core.ManagedService) bool {
	for _, helper := range service.HelperUnits {
		if core.ServiceForUnit(helper) == nil && core.HelperUnitOwner(helper) != service {
			return false
		}
	}
	return true
}

func serverSetupSelectableFromCatalogue() []string {
	ids := []string{}
	for index := range core.ManagedServices {
		if serverSetupComponentWizardRole(&core.ManagedServices[index]) == "choice" {
			ids = append(ids, core.ManagedServices[index].ID)
		}
	}
	return ids
}

// The components the wizard can install, generated from the catalogue.
var serverSetupSelectableComponents = serverSetupSelectableFromCatalogue()

func serverSetupPresetComponents(draft serverSetupDraft) []string {
	switch draft.Purpose {
	case "web":
		return []string{"nginx", "php-fpm", "mariadb"}
	case "web_mail":
		return []string{"nginx", "php-fpm", "mariadb", core.SMTPServerForSeat(nil), "dovecot", "roundcube", "rspamd"}
	case "application":
		ids := []string{"nginx", "node"}
		if draft.Database != "" {
			ids = append(ids, draft.Database)
		}
		return ids
	default:
		return []string{}
	}
}

const serverSetupMaxVersionChoices = 8

func canonicalServerSetupCustomization(value *serverSetupCustomization) (*serverSetupCustomization, error) {
	if value == nil {
		return nil, nil
	}
	if len(value.Components) > len(serverSetupSelectableComponents)+len(serverSetupReplacedComponents) {
		return nil, errors.New("too many setup components")
	}
	ids := append([]string{}, value.Components...)
	for i, id := range ids {
		id = strings.TrimSpace(id)
		// A replaced tool is kept in a saved draft (S4), never added by setup.
		if !slices.Contains(serverSetupSelectableComponents, id) && !serverSetupReplacedComponent(id) {
			return nil, errors.New("unsupported setup component")
		}
		ids[i] = id
	}
	slices.Sort(ids)
	ids = slices.Compact(ids)
	result := &serverSetupCustomization{Components: ids}
	if len(value.Versions) > serverSetupMaxVersionChoices {
		return nil, errors.New("too many setup version choices")
	}
	for id, pkg := range value.Versions {
		id, pkg = strings.TrimSpace(id), strings.TrimSpace(pkg)
		if pkg == "" {
			continue
		}
		if !serverSetupVersionPackageAllowed(id, pkg) {
			return nil, errors.New("unsupported setup version choice")
		}
		if result.Versions == nil {
			result.Versions = map[string]string{}
		}
		result.Versions[id] = pkg
	}
	return result, nil
}

// serverSetupVersionPackageAllowed accepts only a package the component's own
// vendor repository pattern names (the Components page's rule): never an
// arbitrary package name.
func serverSetupVersionPackageAllowed(id, pkg string) bool {
	service := core.GetManagedServiceByID(id)
	if service == nil || !slices.Contains(serverSetupSelectableComponents, id) || service.Repo == nil || strings.TrimSpace(service.Repo.PackagePattern) == "" || len(pkg) > 64 {
		return false
	}
	pattern, err := regexp.Compile(service.Repo.PackagePattern)
	return err == nil && pattern.FindString(pkg) == pkg
}

// serverSetupVersionChoicesSelected refuses a version for a component the
// resolved selection does not contain.
func serverSetupVersionChoicesSelected(draft serverSetupDraft) error {
	if draft.Customization == nil || len(draft.Customization.Versions) == 0 {
		return nil
	}
	resolved, err := serverSetupResolvedComponents(draft)
	if err != nil {
		return err
	}
	for id := range draft.Customization.Versions {
		if !slices.Contains(resolved, id) {
			return errors.New("a version was chosen for a component that is not selected")
		}
	}
	return nil
}

// Resolve catalogue role dependencies to the supported setup provider. Existing
// competing providers are never replaced: the shared conflict check blocks the
// reviewed plan instead. Mail's complete lifecycle adds the paired mailbox
// services even though the individual package catalogue does not require them.
func serverSetupComponentDependencies(id string) []string {
	dependencies := []string{}
	managed := core.GetManagedServiceByID(id)
	if managed == nil {
		return dependencies
	}
	for _, dependency := range managed.Requires {
		// Every setup installs its required components (nftables) itself.
		if slices.Contains(serverSetupRequiredComponents, dependency) {
			continue
		}
		switch dependency {
		case core.SeatWebServer:
			// The plan reads no server here: the web server a setup
			// installs for the seat (web_server_seat.go).
			dependency = core.WebServerForSeat(nil)
		case core.SeatSMTPServer:
			// Likewise the SMTP server a setup installs for the seat
			// (smtp_server_seat.go).
			dependency = core.SMTPServerForSeat(nil)
		case "imap-server":
			dependency = "dovecot"
		}
		dependencies = append(dependencies, dependency)
	}
	switch {
	case core.ManagesMailFor(id):
		dependencies = append(dependencies, "dovecot")
	case id == "dovecot":
		dependencies = append(dependencies, core.SMTPServerForSeat(nil))
	}
	slices.Sort(dependencies)
	return slices.Compact(dependencies)
}

// serverSetupRequiredDependent reports a service that requires a component
// every setup installs (alpha.123: Fail2ban requires nftables); its step
// follows that component's.
func serverSetupRequiredDependent(id string) bool {
	managed := core.GetManagedServiceByID(id)
	if managed == nil {
		return false
	}
	for _, requirement := range managed.Requires {
		if slices.Contains(serverSetupRequiredComponents, requirement) {
			return true
		}
	}
	return false
}

// serverSetupMailDependent reports a generic service whose catalogue
// requirement is a mail server (SpamAssassin): it can be installed only after
// the mail profile that installs Postfix and Dovecot.
// Posta sunucusuna ihtiyac duyan genel servis; posta profilinden sonra kurulur.
func serverSetupMailDependent(id string) bool {
	if serverSetupMailProfileComponent(id) {
		return false
	}
	managed := core.GetManagedServiceByID(id)
	if managed == nil {
		return false
	}
	// 23 Dec 2026: mail is connected to the antivirus when it is installed, so
	// it follows mail too.
	if core.FillsSeat(id, core.SeatAntivirus) {
		return true
	}
	for _, requirement := range managed.Requires {
		if stringIn(requirement, "smtp-server", "imap-server", "postfix", "dovecot") {
			return true
		}
	}
	return false
}

func serverSetupResolvedComponents(draft serverSetupDraft) ([]string, error) {
	selected := serverSetupPresetComponents(draft)
	if draft.Customization != nil {
		canonical, err := canonicalServerSetupCustomization(draft.Customization)
		if err != nil {
			return nil, err
		}
		selected = canonical.Components
	}
	result := []string{}
	seen := map[string]bool{}
	var visit func(string) error
	visit = func(id string) error {
		if seen[id] {
			return nil
		}
		if !slices.Contains(serverSetupSelectableComponents, id) && !slices.Contains(serverSetupRequiredComponents, id) && !serverSetupReplacedComponent(id) {
			return errors.New("unsupported setup dependency")
		}
		seen[id] = true
		for _, dependency := range serverSetupComponentDependencies(id) {
			if err := visit(dependency); err != nil {
				return err
			}
		}
		result = append(result, id)
		return nil
	}
	for _, id := range selected {
		if err := visit(id); err != nil {
			return nil, err
		}
	}
	return result, nil
}

func serverSetupHasComponent(draft serverSetupDraft, id string) bool {
	resolved, err := serverSetupResolvedComponents(draft)
	return err == nil && slices.Contains(resolved, id)
}

// serverSetupHasSMTPServer reports whether the reviewed selection holds the
// SMTP-server seat (smtp_server_seat.go): it installs, or keeps, an SMTP
// server CelikPanel manages mail for.
func serverSetupHasSMTPServer(draft serverSetupDraft) bool {
	resolved, err := serverSetupResolvedComponents(draft)
	return err == nil && serverSetupResolvedSMTPServer(resolved) != ""
}

// serverSetupResolvedSMTPServer is the SMTP server that holds the seat among
// resolved components ("" when none does).
func serverSetupResolvedSMTPServer(resolved []string) string {
	return core.SMTPServerSeatHolder(func(id string) bool { return slices.Contains(resolved, id) })
}

// serverSetupNeedsNativeCron reports whether the reviewed profile hosts sites,
// whose Scheduled tasks screen writes native user crontabs. Those profiles
// prepare the platform's own cron (cron on Debian/Ubuntu, cronie on Arch)
// through the ordinary component step; the Agent installs it only when no
// cron implementation is present and otherwise leaves the owner's untouched
// (D-022). A DNS-only profile hosts no site and gets no cron change.
//
// serverSetupNeedsNativeCron, incelenen profilin site barındırıp
// barındırmadığını bildirir; site Zamanlanmış görevler ekranı yerel kullanıcı
// crontab'larına yazar. Bu profiller platformun kendi cron'unu olağan bileşen
// adımıyla hazırlar; Agent onu yalnız hiçbir cron yokken kurar (D-022).
func serverSetupNeedsNativeCron(draft serverSetupDraft) bool {
	if draft.Customization == nil {
		return stringIn(draft.Purpose, "web", "web_mail", "application")
	}
	return serverSetupHasComponent(draft, "nginx")
}

func serverSetupMailProfileIDs(draft serverSetupDraft) []string {
	if draft.Customization == nil {
		if draft.Purpose == "web_mail" {
			return []string{core.MailProfileWebmail, core.MailProfileProtected}
		}
		return nil
	}
	resolved, err := serverSetupResolvedComponents(draft)
	if err != nil || serverSetupResolvedSMTPServer(resolved) == "" {
		return nil
	}
	profiles := []string{}
	if slices.Contains(resolved, "roundcube") {
		profiles = append(profiles, core.MailProfileWebmail)
	}
	if slices.Contains(resolved, "rspamd") {
		profiles = append(profiles, core.MailProfileProtected)
	}
	if len(profiles) == 0 {
		profiles = append(profiles, core.MailProfileCore)
	}
	return profiles
}

func serverSetupNeedsDNSPublisher(draft serverSetupDraft) bool {
	if draft.Customization == nil {
		return draft.Purpose != "dns"
	}
	for _, id := range []string{"nginx", "node", "roundcube"} {
		if serverSetupHasComponent(draft, id) {
			return true
		}
	}
	return serverSetupHasSMTPServer(draft)
}

// serverSetupRepoObservation is one vendor repository as the Agent reported
// it: "enabled" (with the versioned packages it offers now), "disabled" or
// "unknown".
type serverSetupRepoObservation struct {
	State    string
	Packages []string
}

// serverSetupCatalogInputs is everything the catalogue reads from the host.
// Each read is optional: a missing answer leaves its value unknown, never
// "absent" (D-036).
type serverSetupCatalogInputs struct {
	Host              core.ManagedServiceHostProfile
	InstalledIDs      []string
	InventoryReady    bool
	InstalledVersions map[string]string
	CandidateVersions map[string]string
	Repos             map[string]serverSetupRepoObservation
	DNSState          *dnsEngineDBState
	// OwnDNSEngine: the active engine is this setup's own recorded install
	// (serverSetupOwnDNSEngine), not foreign DNS needing a migration.
	OwnDNSEngine bool
	// PDNSCandidate is the Agent's read of the PowerDNS build a fresh paired
	// primary would install (nil when not read).
	PDNSCandidate *transport.PDNSFreshPrimaryCandidateResponse
	// MemoryMB is this server's memory; 0 when it could not be read.
	MemoryMB int
}

// serverSetupCatalogLimit bounds one reading of the component list. A server
// with a quarter of a processor needed 6 to 16 s for it (25 December 2026) and
// the 15 s it had until then ended about every second reading. The page waits
// a little longer (web: setupCatalogRequestLimit) and reads again by itself
// while the list is not read.
const serverSetupCatalogLimit = 45 * time.Second

func (p *Panel) handleServerSetupComponents(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if !requireServerSetupAdmin(w, r) {
		return
	}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), serverSetupCatalogLimit)
	defer cancel()
	_ = json.NewEncoder(w).Encode(buildServerSetupComponentCatalogFrom(p.readServerSetupCatalogInputs(ctx)))
}

// readServerSetupCatalogInputs performs read-only Agent and database reads.
// Nothing here installs, enables or writes anything.
// Yalniz okuma: hicbir sey kurulmaz, acilmaz, yazilmaz.
func (p *Panel) readServerSetupCatalogInputs(ctx context.Context) serverSetupCatalogInputs {
	inputs := serverSetupCatalogInputs{Host: p.managedServiceHostProfile(), MemoryMB: hostMemoryMB(), InstalledVersions: map[string]string{}, CandidateVersions: map[string]string{}, Repos: map[string]serverSetupRepoObservation{}}
	inventoryErr := p.callAgentContext(ctx, "Agent.InstalledServiceIDsStrict", &transport.Empty{}, &inputs.InstalledIDs)
	var nodeVersions transport.NodeVersionsResponse
	if inventoryErr == nil {
		inventoryErr = p.callAgentContext(ctx, "Agent.ListNodeVersions", &transport.Empty{}, &nodeVersions)
		if inventoryErr == nil && len(nodeVersions.Installed) > 0 {
			inputs.InstalledIDs = append(inputs.InstalledIDs, "node")
			inputs.InstalledVersions["node"] = strings.TrimPrefix(nodeVersions.Installed[0], "v")
		}
	}
	inputs.InventoryReady = inventoryErr == nil
	if !inputs.InventoryReady {
		return inputs
	}
	if state, err := readDNSEngineDBState(ctx, p.db.GetDB()); err == nil {
		inputs.DNSState = &state
		inputs.OwnDNSEngine, _ = p.serverSetupOwnDNSEngine(ctx, state)
		if state.ActiveEngine == "" && (serverSetupPDNSMainSystemTested(inputs.Host) || serverSetupPDNSOwnDNSSystemTested(inputs.Host)) {
			inputs.PDNSCandidate = p.readServerSetupPDNSCandidate(ctx)
		}
	}
	for id, observed := range p.readPackageVersionsForScan(ctx, nil, time.Now()) {
		if _, short, _ := packageVersionView(observed.Packages); short != "" {
			inputs.InstalledVersions[id] = short
		}
	}
	// The distribution's version of each component that would be installed,
	// within one bounded budget; what is not read stays unknown.
	candidates, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	var candidateIDs []string
	for index := range core.ManagedServices {
		service := &core.ManagedServices[index]
		role := serverSetupComponentWizardRole(service)
		if (role != "choice" && role != "dns") || slices.Contains(inputs.InstalledIDs, service.ID) || len(service.Packages[inputs.Host.PackageFamily]) == 0 {
			continue
		}
		candidateIDs = append(candidateIDs, service.ID)
	}
	// One Agent call and one `apt-cache policy` for every candidate
	// (alpha.125); an Agent that does not know the call yet is asked one
	// service at a time, as before.
	// Tüm adaylar için tek çağrı; çağrıyı bilmeyen Agent'a tek tek sorulur.
	var batch transport.ServiceCandidateVersionsResponse
	batchErr := errors.New("no candidates")
	if len(candidateIDs) > 0 {
		batchErr = p.callAgentContext(candidates, "Agent.ServiceCandidateVersions", &transport.ServiceCandidateVersionsRequest{IDs: candidateIDs}, &batch)
	}
	for _, id := range candidateIDs {
		version, ok := batch.Versions[id]
		if batchErr != nil {
			if candidates.Err() != nil || !agentRPCMethodUnavailable(batchErr, "Agent.ServiceCandidateVersions") {
				break
			}
			if err := p.callAgentContext(candidates, "Agent.ServiceCandidateVersion", &transport.InstallServiceRequest{ID: id}, &version); err != nil {
				continue
			}
			ok = true
		}
		if !ok {
			continue
		}
		if short := upstreamPackageVersion(panelPackageVersion(version)); short != "" {
			inputs.CandidateVersions[id] = short
		}
	}
	for index := range core.ManagedServices {
		service := &core.ManagedServices[index]
		if serverSetupComponentWizardRole(service) != "choice" || service.Repo == nil || strings.TrimSpace(service.Repo.PackagePattern) == "" || inputs.Host.PackageFamily != "apt" {
			continue
		}
		if _, read := inputs.Repos[service.Repo.ID]; read {
			continue
		}
		inputs.Repos[service.Repo.ID] = p.readServerSetupRepoObservation(ctx, service.Repo.ID)
	}
	return inputs
}

// readServerSetupRepoObservation reads one vendor repository's state and, when
// it is enabled, the packages it offers. A failed read is "unknown".
// Yalniz okuma: deponun durumu ve sundugu paketler.
func (p *Panel) readServerSetupRepoObservation(ctx context.Context, repoID string) serverSetupRepoObservation {
	observation := serverSetupRepoObservation{State: "unknown"}
	var status transport.RepoStatusResponse
	if err := p.callAgentContext(ctx, "Agent.RepoStatus", &transport.EnableRepoRequest{RepoID: repoID}, &status); err == nil && status.Error == "" {
		observation.State = "disabled"
		if status.Enabled {
			var packages transport.RepoPackagesResponse
			if err := p.callAgentContext(ctx, "Agent.RepoPackages", &transport.RepoPackagesRequest{RepoID: repoID}, &packages); err == nil && packages.Error == "" {
				observation = serverSetupRepoObservation{State: "enabled", Packages: packages.Packages}
			} else {
				observation.State = "unknown"
			}
		}
	}
	return observation
}

// buildServerSetupComponentCatalog keeps the established call shape.
func buildServerSetupComponentCatalog(host core.ManagedServiceHostProfile, installedIDs []string, inventoryReady bool) serverSetupComponentCatalog {
	return buildServerSetupComponentCatalogFrom(serverSetupCatalogInputs{Host: host, InstalledIDs: installedIDs, InventoryReady: inventoryReady})
}

// buildServerSetupComponentCatalogFrom lists every catalogue component, in
// catalogue order, with what the wizard does with it and why.
func buildServerSetupComponentCatalogFrom(inputs serverSetupCatalogInputs) serverSetupComponentCatalog {
	host, installedIDs, inventoryReady := inputs.Host, inputs.InstalledIDs, inputs.InventoryReady
	catalog := serverSetupComponentCatalog{Version: 1, InventoryState: "ready", Presets: map[string][]string{}, RequiredComponents: append([]string{}, serverSetupRequiredComponents...), Components: []serverSetupComponentChoice{}}
	if host.DistroID != "" {
		catalog.Host = &serverSetupCatalogHost{DistroID: host.DistroID, VersionID: host.VersionID}
	}
	if !inventoryReady {
		catalog.InventoryState = "unknown"
	}
	for _, purpose := range []string{"web", "web_mail", "application", "dns", "custom"} {
		catalog.Presets[purpose] = serverSetupPresetComponents(serverSetupDraft{Purpose: purpose, Database: "mariadb"})
	}
	installed := map[string]bool{}
	if inventoryReady {
		for _, installedID := range installedIDs {
			installed[installedID] = true
		}
	}
	// The installed seat holder of each choice it blocks (filled below).
	blocks := map[string][]string{}
	named := serverSetupCatalogNamed(catalog)
	for index := range core.ManagedServices {
		managed := &core.ManagedServices[index]
		if managed.AdminOnly {
			continue // developer toolchains are not a server purpose: Components, administrator only
		}
		if serverSetupReplacedComponent(managed.ID) {
			continue // S4: replaced by the database tool; the wizard does not list them
		}
		// D-055: a program that cannot be installed on this server is listed
		// only when it is known to be installed (components_listed.go, the same
		// rule as Components; an unread inventory knows of nothing installed).
		// One the catalogue's presets, required components or a choice's
		// dependencies name stays, so the list keeps naming only rows it
		// carries; on Debian, Ubuntu and Arch they can all be installed.
		// Bu sunucuda kurulamayan program yalnız kurulu olduğu biliniyorsa
		// listelenir.
		if !named[managed.ID] && componentLeftOut(managed, installed[managed.ID], host) {
			continue
		}
		id := managed.ID
		role := serverSetupComponentWizardRole(managed)
		choice := serverSetupComponentChoice{ID: id, Name: managed.Name, Category: managed.Category, Dependencies: serverSetupComponentDependencies(id), Conflicts: []string{}, Installed: installed[id], Supported: true, Wizard: role}
		if role != "choice" && role != "required" {
			// Only reviewed setup choices carry dependencies the wizard resolves.
			choice.Dependencies = []string{}
		}
		if installed[id] {
			choice.InstalledVersion = inputs.InstalledVersions[id]
		} else {
			choice.CandidateVersion = inputs.CandidateVersions[id]
		}
		for _, other := range core.ManagedServices {
			if managed.ConflictGroup != "" && managed.ConflictGroup == other.ConflictGroup && id != other.ID {
				choice.Conflicts = append(choice.Conflicts, other.ID)
			}
		}
		slices.Sort(choice.Conflicts)
		switch role {
		case "dns":
			choice.Supported, choice.Reason = false, "server_setup_component_dns_step"
		case "automatic":
			choice.Supported, choice.Reason = false, "server_setup_component_automatic"
		case "unavailable":
			choice.Supported, choice.Reason = false, "server_setup_service_integration:"+id
		case "components":
			choice.Supported, choice.Reason = false, "server_setup_component_after_setup:"+id
			if managed.Repo != nil && managed.Repo.Required {
				choice.Reason = "server_setup_repository_required:" + id
			}
		default:
			resolved, _ := serverSetupResolvedComponents(serverSetupDraft{Customization: &serverSetupCustomization{Components: []string{id}}})
			if role == "required" {
				resolved = []string{id}
			}
			for _, dependency := range resolved {
				managedDependency := core.GetManagedServiceByID(dependency)
				if holder := core.SeatHolder(managedDependency, installed); holder != nil {
					choice.Supported, choice.Reason = false, "server_setup_service_conflict:"+dependency+":"+holder.Name
					if role == "choice" && !slices.Contains(blocks[holder.ID], id) {
						blocks[holder.ID] = append(blocks[holder.ID], id)
					}
					break
				}
				if _, reason := core.ManagedServiceInstallBlockForHost(managedDependency, host); reason != "" {
					choice.Supported, choice.Reason = false, "server_setup_service_unsupported:"+dependency
					break
				}
			}
			if role == "choice" && !installed[id] {
				choice.Repo, choice.Versions = serverSetupComponentVersions(managed, choice.CandidateVersion, host, inputs.Repos)
			}
		}
		if !inventoryReady {
			choice.Supported, choice.Reason, choice.Installed = false, "server_setup_inventory_unavailable", false
			choice.InstalledVersion = ""
		}
		catalog.Components = append(catalog.Components, choice)
	}
	// An installed component that keeps a choice from being set up says so,
	// with the owner's own command to remove it (bag 1: an installed Exim
	// blocked mail and the wizard only said it "stays installed"), and, for
	// the mail server the system came with, the setup's own offer to remove
	// it on his confirmation (D-055's amendment of 19 December 2026).
	// Bir secimi engelleyen kurulu bilesen bunu ve sahibin komutunu soyler.
	for index := range catalog.Components {
		row := &catalog.Components[index]
		if blocked := blocks[row.ID]; len(blocked) > 0 && row.Installed {
			row.Blocks = blocked
			managed := core.GetManagedServiceByID(row.ID)
			row.RemoveCommand = core.OwnerRemovalCommand(managed, host.PackageFamily)
			row.RemoveDeletes = core.OwnerRemovalDeletes(managed, host.PackageFamily)
			row.RemoveOffer = row.RemoveCommand != "" && core.SetupOffersMailServerRemoval(managed, host.PackageFamily)
		}
	}
	serverSetupCatalogAntivirus(&catalog, inputs.MemoryMB)
	catalog.DNSEngines = serverSetupDNSEngineChoices(inputs)
	return catalog
}

// serverSetupCatalogNamed is every component the catalogue names outside its
// own rows: its presets, its required components and the dependencies of its
// choices. The wizard's page refuses a catalogue that names a row it does not
// carry.
// Katalogun satırları dışında adını verdiği bileşenler.
func serverSetupCatalogNamed(catalog serverSetupComponentCatalog) map[string]bool {
	named := map[string]bool{}
	for _, ids := range catalog.Presets {
		for _, id := range ids {
			named[id] = true
		}
	}
	for _, id := range catalog.RequiredComponents {
		named[id] = true
	}
	for index := range core.ManagedServices {
		managed := &core.ManagedServices[index]
		if role := serverSetupComponentWizardRole(managed); role == "choice" || role == "required" {
			for _, id := range serverSetupComponentDependencies(managed.ID) {
				named[id] = true
			}
		}
	}
	return named
}

// serverSetupComponentVersions lists the distribution's version and, for a
// component with a vendor repository, either that repository's versions
// (enabled) or one locked entry saying it is not enabled (the owner enables
// it on the Components page; setup never enables a repository).
func serverSetupComponentVersions(managed *core.ManagedService, candidate string, host core.ManagedServiceHostProfile, repos map[string]serverSetupRepoObservation) (*serverSetupComponentRepo, []serverSetupComponentVersion) {
	if managed.Repo == nil || strings.TrimSpace(managed.Repo.PackagePattern) == "" || host.PackageFamily != "apt" {
		return nil, nil
	}
	observation, read := repos[managed.Repo.ID]
	if !read || observation.State == "" {
		observation.State = "unknown"
	}
	repo := &serverSetupComponentRepo{ID: managed.Repo.ID, Name: managed.Repo.Name, Required: managed.Repo.Required, State: observation.State}
	versions := []serverSetupComponentVersion{{Package: "", Version: candidate, Source: "distribution", Available: true}}
	switch observation.State {
	case "enabled":
		packages := append([]string(nil), observation.Packages...)
		slices.Sort(packages)
		for _, pkg := range slices.Compact(packages) {
			if len(versions) > serverSetupMaxVersionChoices*2 {
				break
			}
			if serverSetupVersionPackageAllowed(managed.ID, pkg) {
				versions = append(versions, serverSetupComponentVersion{Package: pkg, Version: serverSetupPackageVersionLabel(pkg), Source: "vendor", Available: true})
			}
		}
	case "disabled":
		versions = append(versions, serverSetupComponentVersion{Source: "vendor", Reason: "repository_disabled"})
	default:
		versions = append(versions, serverSetupComponentVersion{Source: "vendor", Reason: "repository_unknown"})
	}
	return repo, versions
}

var serverSetupPackageVersionDigits = regexp.MustCompile(`[0-9]+(?:\.[0-9]+)?`)

// serverSetupPackageVersionLabel is the version a versioned package name
// carries ("php8.3-fpm" -> "8.3", "postgresql-17" -> "17").
func serverSetupPackageVersionLabel(pkg string) string {
	return serverSetupPackageVersionDigits.FindString(pkg)
}

// serverSetupPDNSMainSystemTested reports whether PowerDNS as the main (paired
// primary) DNS server was measured on this system: Debian 13 amd64, or Arch
// Linux x86_64 (D-028 amendment, 2026-10-30). The catalogue and the plan
// review use the same rule as the Agent's host preflight.
// PowerDNS ana sunucu olarak yalniz olculen sistemde (Debian 13 amd64, Arch x86_64).
func serverSetupPDNSMainSystemTested(host core.ManagedServiceHostProfile) bool {
	debian13 := host.DistroID == "debian" && host.VersionID == "13" && host.Architecture == "amd64"
	arch := host.DistroID == "arch" && host.PackageFamily == "pacman" && host.Architecture == "amd64"
	return debian13 || arch
}

// pdnsSystemCertified reports whether this system's own PowerDNS package
// installs a service unit the Agent certifies (internal/pdnsvendor: Debian
// 13, Ubuntu 24.04 and Ubuntu 26.04, and Arch's extra/powerdns). Debian 12
// (4.7) and Ubuntu 22.04 (4.5) ship other units, so a PowerDNS install there
// fails at the unit identity check after its packages arrive (alpha.123 lab).
// Ubuntu 26.04's pdns-server 5.0.2-1build1 ships Debian 13's unit byte for
// byte (measured 17 Dec 2026) and is measured in the roles Ubuntu 24.04 has;
// the setup offers it as one server's own DNS server too
// (serverSetupPDNSOwnDNSSystemTested), and the main-server rule
// (serverSetupPDNSMainSystemTested) still refuses it as the main DNS server
// of a pair. One rule for every PowerDNS
// install: the setup catalogue and review (main and backup), the setup DNS
// step, the join by code and Server -> DNS.
// PowerDNS yalniz birim dosyasi sertifikali sistemlerde kurulur.
func pdnsSystemCertified(host core.ManagedServiceHostProfile) bool {
	switch {
	case host.DistroID == "debian" && host.VersionID == "13":
	case host.DistroID == "ubuntu" && host.VersionID == "24.04":
	case host.DistroID == "ubuntu" && host.VersionID == "26.04":
	case host.DistroID == "arch" && host.PackageFamily == "pacman":
	default:
		return false
	}
	return true
}

const serverSetupPDNSUntestedSystemCode = "server_setup_pdns_untested_system"

// serverSetupPDNSOwnDNSSystemTested reports a system where PowerDNS was
// measured as the own DNS server of one server (Server -> DNS's install, the
// very operation the setup's one-server DNS step runs) but not as the main of
// a pair: Ubuntu 26.04 amd64 (pdns-server 5.0.2-1build1, 17 December 2026;
// owner's decision of that day: the first setup offers it). Debian 13 and
// Arch keep the main rule for one server as well.
// Ubuntu 26.04: PowerDNS tek sunucunun kendi DNS'i olarak sunulur, çiftin anası olarak değil.
func serverSetupPDNSOwnDNSSystemTested(host core.ManagedServiceHostProfile) bool {
	return host.DistroID == "ubuntu" && host.VersionID == "26.04" && host.Architecture == "amd64"
}

// serverSetupPDNSSystemBlocker is the system rule for PowerDNS in a setup
// role: "main" (the main DNS server of a pair), "own" (one server keeping its
// own DNS) or "backup". A system whose PowerDNS is not certified at all is
// refused for every role (use BIND there); a certified one that was not
// measured as the main server is refused as the main of a pair, and as one
// server's own DNS server unless it was measured in that role.
func serverSetupPDNSSystemBlocker(host core.ManagedServiceHostProfile, role string) string {
	if !pdnsSystemCertified(host) {
		return serverSetupPDNSUntestedSystemCode
	}
	if role == "backup" || serverSetupPDNSMainSystemTested(host) {
		return ""
	}
	if !serverSetupPDNSOwnDNSSystemTested(host) {
		return "server_setup_pdns_main_untested_system"
	}
	if role == "own" {
		return ""
	}
	return "server_setup_pdns_pair_main_untested_system"
}

// setupPDNSRole is the setup role of a draft: one server keeping its own DNS
// is "own", a pair's primary "main", its secondary "backup".
func setupPDNSRole(draft serverSetupDraft) string {
	switch {
	case draft.DNSRole == transport.DNSPairRoleSecondary:
		return "backup"
	case serverSetupStandaloneDNS(draft):
		return "own"
	}
	return "main"
}

// setupPDNSSystemBlocker applies serverSetupPDNSSystemBlocker to a draft.
func setupPDNSSystemBlocker(draft serverSetupDraft, host core.ManagedServiceHostProfile) string {
	if transport.DNSEngine(draft.DNSEngine) != transport.DNSEnginePowerDNS {
		return ""
	}
	return serverSetupPDNSSystemBlocker(host, setupPDNSRole(draft))
}

// serverSetupPDNSCandidateBlocker applies the build rule of this system to the
// PowerDNS build the server would install, for the main or the own role. On
// Ubuntu 26.04 (own role only; the main role is refused by the system rule
// before) it is Ubuntu's own archive build of the 5.0 series; everywhere else
// the package family's rule below, unchanged. An unread candidate is not
// refused: only a paired primary and Arch read the build again (see below).
// Bu sistemde kurulacak PowerDNS yapısına sistemin kuralı uygulanır.
func serverSetupPDNSCandidateBlocker(host core.ManagedServiceHostProfile, candidate *transport.PDNSFreshPrimaryCandidateResponse) string {
	if !serverSetupPDNSOwnDNSSystemTested(host) {
		return serverSetupPDNSMainCandidateBlockerFor(host.PackageFamily, candidate)
	}
	switch {
	case candidate == nil || candidate.State != "known":
		return ""
	case !candidate.Official:
		return "server_setup_pdns_own_not_ubuntu_archive"
	case !dnsengineartifact.PDNSOwnDNSUbuntuVersion(candidate.Version):
		return "server_setup_pdns_own_untested_version"
	}
	return ""
}

// serverSetupPDNSMainCandidateBlocker applies the Agent's own rules to the
// PowerDNS build this server would install, so the wizard offers PowerDNS as
// the main DNS server only when the DNS step will accept it: Debian's archive
// build of the tested series (dnsengineartifact), from Debian's own archive.
// An unread candidate stays unknown, not refused. For a paired primary and on
// Arch the Agent reads the build again before any effect; one server's own
// install takes the distribution's candidate (the unit's identity is checked,
// the build is not read again).
// Sihirbazin sundugu yapi, DNS adiminin kabul ettigi kuraldan gelir.
func serverSetupPDNSMainCandidateBlocker(candidate *transport.PDNSFreshPrimaryCandidateResponse) string {
	return serverSetupPDNSMainCandidateBlockerFor("apt", candidate)
}

// serverSetupPDNSMainCandidateBlockerFor applies the package family's rule:
// on Arch the build must be the official extra repository's powerdns of the
// tested 5.1 series.
func serverSetupPDNSMainCandidateBlockerFor(packageFamily string, candidate *transport.PDNSFreshPrimaryCandidateResponse) string {
	switch {
	case candidate == nil || candidate.State != "known":
		return ""
	// The origin first (Beta-1 re-run): a vendor, backports or other
	// repository build says where it comes from, whatever its version.
	case !candidate.Official && packageFamily == "pacman":
		return "server_setup_pdns_main_not_official_repository"
	case !candidate.Official:
		return "server_setup_pdns_main_not_debian_archive"
	case !dnsengineartifact.PDNSFreshPrimaryVersionInTestedSeriesFor(packageFamily, candidate.Version):
		return "server_setup_pdns_main_untested_version"
	}
	return ""
}

// readServerSetupPDNSCandidate asks the Agent, read-only (nil when it cannot
// answer).
func (p *Panel) readServerSetupPDNSCandidate(ctx context.Context) *transport.PDNSFreshPrimaryCandidateResponse {
	var candidate transport.PDNSFreshPrimaryCandidateResponse
	if err := p.callAgentContext(ctx, "Agent.PDNSFreshPrimaryCandidateV1", &transport.Empty{}, &candidate); err != nil {
		return nil
	}
	return &candidate
}

// serverSetupDNSEngineChoices applies the review's DNS rules per software and
// role: a server runs one DNS software and an active one is never switched by
// setup; PowerDNS as the main (paired primary) server is offered only by the
// product gate, only on a server without DNS software and only on the
// measured system (Debian 13 amd64, Arch: the Agent's own preflight); as one
// server's own DNS server also on Ubuntu 26.04 amd64 (Server -> DNS's
// measured install, serverSetupPDNSOwnDNSSystemTested).
// DNS yazilimi secenekleri incelemenin kurallariyla.
func serverSetupDNSEngineChoices(inputs serverSetupCatalogInputs) []serverSetupDNSEngineChoice {
	choices := []serverSetupDNSEngineChoice{}
	for _, engine := range []transport.DNSEngine{transport.DNSEngineBIND, transport.DNSEnginePowerDNS} {
		managed := core.GetManagedServiceByID(string(engine))
		// "own" (Beta 1): one server keeping its own DNS; on every system
		// but Ubuntu 26.04 it answers as "main" does.
		for _, role := range []string{"main", "backup", "own"} {
			choice := serverSetupDNSEngineChoice{ID: string(engine), Role: role, Offered: true}
			choice.Active = inputs.InventoryReady && inputs.DNSState != nil && inputs.DNSState.ActiveEngine == engine
			if inputs.InventoryReady && slices.Contains(inputs.InstalledIDs, string(engine)) {
				choice.InstalledVersion = inputs.InstalledVersions[string(engine)]
			} else {
				choice.CandidateVersion = inputs.CandidateVersions[string(engine)]
			}
			_, blocked := core.ManagedServiceInstallBlockForHost(managed, inputs.Host)
			switch {
			case !inputs.InventoryReady || inputs.DNSState == nil:
				choice.Offered, choice.Reason = false, "server_setup_inventory_unavailable"
			case managed == nil || blocked != "":
				choice.Offered, choice.Reason = false, "server_setup_dns_engine_unsupported"
			case inputs.DNSState.ActiveEngine != "" && inputs.DNSState.ActiveEngine != engine && inputs.OwnDNSEngine:
				choice.Offered, choice.Reason = false, serverSetupDNSInstalledDiffersCode
			case inputs.DNSState.ActiveEngine != "" && inputs.DNSState.ActiveEngine != engine:
				choice.Offered, choice.Reason = false, "server_setup_existing_dns_requires_migration"
			case engine == transport.DNSEnginePowerDNS && inputs.DNSState.ActiveEngine == "":
				// Main and backup are refused on the same data by the same
				// system rule (alpha.123 lab: the backup role was offered on
				// Debian 12 and Ubuntu 22.04, where PowerDNS is untested).
				gate := ""
				if role != "backup" {
					// The review applies it to one server as well
					// (setupPDNSPairedPrimaryBlocker: a primary DNS role).
					gate, _ = pdnsPairedPrimaryBlocker(dnsEngineSnapshot{Topology: transport.DNSTopologyPaired, PairRole: transport.DNSPairRolePrimary, EngineEpoch: inputs.DNSState.EngineEpoch}, engine, "install")
				}
				if gate != "" {
					choice.Offered, choice.Reason = false, gate
				} else if code := serverSetupPDNSSystemBlocker(inputs.Host, role); code != "" {
					choice.Offered, choice.Reason = false, code
				} else if role != "backup" {
					if code := serverSetupPDNSCandidateBlocker(inputs.Host, inputs.PDNSCandidate); code != "" {
						choice.Offered, choice.Reason = false, code
						if serverSetupPDNSOwnDNSSystemTested(inputs.Host) {
							// The refusal names the build it found (D-024).
							choice.CandidateVersion = inputs.PDNSCandidate.Version
						}
					}
				}
			}
			choices = append(choices, choice)
		}
	}
	return choices
}
