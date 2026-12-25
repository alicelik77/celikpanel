package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostingpath"
	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/repositories"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// DomainResponse is the API response for domain listing
type DomainResponse struct {
	ID          int               `json:"id"`
	DomainName  string            `json:"domain_name"`
	PHPVersion  *string           `json:"php_version,omitempty"`
	SSLEnabled  *bool             `json:"ssl_enabled,omitempty"`
	Status      string            `json:"status"`
	ProjectType *string           `json:"project_type,omitempty"`
	CreatedAt   string            `json:"created_at"`
	DiskUsage   *int64            `json:"disk_usage,omitempty"`
	Bandwidth   *int64            `json:"bandwidth,omitempty"`
	ParentID    *int              `json:"parent_id,omitempty"`
	Access      map[string]string `json:"access,omitempty"`
	// SiteConfig is the vhost's last observed state (D-031), for an
	// administrator only. Absent when nothing was observed yet.
	SiteConfig *domainSiteConfigSummary `json:"site_config,omitempty"`
	// RightsClosed (alpha.117, D-042): the permissions the domain's
	// subscription may not use now, so the page does not draw their tabs.
	// The server refuses them anyway; absent when nothing is closed and for
	// the administrator, whom the gates do not narrow.
	RightsClosed []string `json:"rights_closed,omitempty"`
	// HoldsProgram and HoldsApp (alpha.138): a program or Python app record,
	// and an AI or automation app record, exist on the domain (deployed,
	// only created or failed). Either keeps the domain from being deleted
	// until it is removed, so the page draws its card whatever the plan or
	// the site type say. Absent when false, and for a team member, who is
	// never shown those cards.
	HoldsProgram bool `json:"holds_program,omitempty"`
	HoldsApp     bool `json:"holds_app,omitempty"`
	// SubdomainsKeepDNS: the domain has subdomains, and deleting it would not
	// take their addresses out of DNS (another provider keeps the records, or
	// the zone stays); the window that refuses its deletion says so
	// (domain_subdomains.go). Absent when false.
	SubdomainsKeepDNS bool `json:"subdomains_keep_dns,omitempty"`
	// Certificate: the active certificate's last day and what is wrong with
	// it, if anything (domain_list_certificate.go). Absent without one, for a
	// viewer who may not see SSL, and when it could not be read.
	Certificate *domainListCertificate `json:"certificate,omitempty"`
}

// domainAppRecords is which domains hold a program record and which an AI
// app record: one query each for the whole list, never one per row.
type domainAppRecords struct{ programs, apps map[int]bool }

func (p *Panel) domainAppRecords(ctx context.Context) (domainAppRecords, error) {
	records := domainAppRecords{programs: map[int]bool{}, apps: map[int]bool{}}
	for _, read := range []struct {
		query string
		into  map[int]bool
	}{
		{`SELECT domain_id FROM runtime_apps`, records.programs},
		{`SELECT domain_id FROM service_app_installs`, records.apps},
	} {
		rows, err := p.db.GetDB().QueryContext(ctx, read.query)
		if err != nil {
			return records, err
		}
		for rows.Next() {
			var id int
			if err := rows.Scan(&id); err != nil {
				_ = rows.Close()
				return records, err
			}
			read.into[id] = true
		}
		if err := rows.Close(); err != nil {
			return records, err
		}
		if err := rows.Err(); err != nil {
			return records, err
		}
	}
	return records, nil
}

const (
	errCodeDNSPublicationPending = "DNS_PUBLICATION_PENDING"
	domainCreateTimeout          = 2 * time.Minute
	domainDNSPublicationTimeout  = dnsPublishTimeout
)

// domainCreatePartialSuccess is deliberately an error-shaped response with
// enough success context for the client to leave the create flow. The domain
// and site already exist, so asking the user to submit Create again would only
// hit the duplicate-domain guard and strand them in the modal.
type domainCreatePartialSuccess struct {
	Error          string `json:"error"`
	Code           string `json:"code"`
	PartialSuccess bool   `json:"partial_success"`
	DomainID       int    `json:"domain_id"`
	Domain         string `json:"domain"`
	ZoneExists     bool   `json:"zone_exists"`
	Action         string `json:"action"`
}

// domainSiteInfoQuery is what the domain list reads about a site. SSL is
// reported only while a certificate is active: sites.ssl_enabled alone is not
// enough, because a row written before a certificate existed (a site created
// with SSL requested used to be one) would otherwise list SSL on while the
// domain's own page says there is no certificate.
// Alan adı listesi SSL'i yalnız etkin bir sertifika varken bildirir.
const domainSiteInfoQuery = `SELECT php_version,
	COALESCE(ssl_enabled, false) AND EXISTS (
		SELECT 1 FROM ssl_certificates sc
		WHERE sc.domain_id = sites.domain_id AND sc.status = 'active'),
	COALESCE(project_type,'php'),
	COALESCE(disk_usage_bytes,0),
	COALESCE((SELECT SUM(t.bytes_out) FROM traffic_daily t
		WHERE t.domain_id = sites.domain_id AND t.day >= strftime('%Y-%m-01', 'now', 'localtime')), 0)
	FROM sites WHERE domain_id = ? LIMIT 1`

func writeDomainCreatePartialSuccess(w http.ResponseWriter, domainID int, domain string, zoneExists bool) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusConflict)
	_ = json.NewEncoder(w).Encode(domainCreatePartialSuccess{
		Error:          "the domain was created, but its DNS setup is incomplete; review it in the domain's DNS management page",
		Code:           errCodeDNSPublicationPending,
		PartialSuccess: true,
		DomainID:       domainID,
		Domain:         domain,
		ZoneExists:     zoneExists,
		Action:         "/domains/" + url.PathEscape(domain) + "?tab=dns",
	})
}

func domainAccessIncludes(access map[string]string, capabilities ...string) bool {
	for _, capability := range capabilities {
		if mode := access[capability]; mode == "view" || mode == "manage" {
			return true
		}
	}
	return false
}

// handleDomains lists all domains
func (p *Panel) handleDomains(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "GET" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Get domains
	domainRepo := repositories.NewPostgresDomainRepository(p.db.GetDB())
	domains, err := domainRepo.List(context.Background())
	if err != nil {
		writeServerError(w, err)
		return
	}

	// Filter to the domains the caller owns (admins see all).
	// Çağıranın sahip olduğu domain'lere filtrele (yöneticiler hepsini görür).
	caller := currentCaller(r)
	additionalUser := caller != nil && caller.isAdditionalUser()
	var visibleOwners map[int]bool
	var visibleDomains map[int]bool
	var all bool
	if additionalUser {
		visibleDomains, err = p.teamMemberVisibleDomainIDs(r.Context(), caller)
	} else {
		visibleOwners, all, err = p.visibleOwnerIDs(r.Context(), caller)
	}
	if err != nil {
		writeServerError(w, err)
		return
	}

	var siteConfigs map[int]domainSiteConfigSummary
	if caller != nil && caller.hasAccountRole(roleAdmin) {
		siteConfigs, err = p.domainSiteConfigSummaries(r.Context())
		if err != nil {
			// The list itself is still known; the files' states are not.
			log.Printf("domains list: read site configuration states: %v", err)
			siteConfigs = nil
		}
	}

	// alpha.138: what holds a program or an app, for everyone but a team
	// member. The list itself is still known if this read fails; the page
	// then draws those cards by the plan and the type, as before.
	var appRecords domainAppRecords
	if !additionalUser {
		if appRecords, err = p.domainAppRecords(r.Context()); err != nil {
			log.Printf("domains list: read program and app records: %v", err)
		}
	}

	// The list itself is still known if this read fails; it then says nothing
	// of the certificates' last days.
	certificates, err := p.domainListCertificates(r.Context(), domainHealthNow())
	if err != nil {
		log.Printf("domains list: read certificates: %v", err)
	}

	// The closed rights of each subscription, read once per subscription.
	var closedRights *closedPermissionsCache
	if caller != nil && !caller.hasAccountRole(roleAdmin) {
		closedRights = p.newClosedPermissionsCache()
	}

	hasSubdomains := map[int]bool{}
	for _, domain := range domains {
		if domain.ParentDomainID != nil {
			hasSubdomains[*domain.ParentDomainID] = true
		}
	}

	// Build response with proper field names for frontend
	response := make([]DomainResponse, 0, len(domains))
	for _, domain := range domains {
		var access map[string]string
		if additionalUser {
			if !visibleDomains[domain.ID] {
				continue
			}
			capabilities, err := p.teamMemberEffectiveDomainCapabilities(r.Context(), caller, domain.ID)
			if errors.Is(err, errNotFound) {
				continue
			}
			if err != nil {
				writeServerError(w, err)
				return
			}
			access = teamMemberAccessResponse(capabilities)
		} else if !all {
			ownerID, err := p.domainOwnerID(r.Context(), domain.ID)
			if err != nil || !visibleOwners[ownerID] {
				continue
			}
		}
		// Query site info from database directly. Usage numbers are the
		// cached measurements — lists never probe the filesystem.
		// Site bilgisini doğrudan veritabanından sorgula. Kullanım sayıları
		// önbellekli ölçümlerdir — listeler asla dosya sistemini yoklamaz.
		showPHP := !additionalUser || domainAccessIncludes(access, "php")
		showSSL := !additionalUser || domainAccessIncludes(access, "ssl")
		showStatistics := !additionalUser || domainAccessIncludes(access, "statistics")
		showProjectType := !additionalUser || domainAccessIncludes(
			access, "files", "php", "cron", "backups", "statistics",
		)

		var phpVersionResponse, projectTypeResponse *string
		var sslEnabledResponse *bool
		var certificateResponse *domainListCertificate
		var diskUsageResponse, bandwidthResponse *int64
		if showPHP || showSSL || showStatistics || showProjectType {
			// Query site info only when at least one authorized response field
			// needs it. Usage numbers are cached measurements; lists never probe
			// the filesystem.
			var phpVersion, projectType string
			var sslEnabled bool
			var diskUsage, bandwidth int64
			err := p.db.GetDB().QueryRowContext(context.Background(), domainSiteInfoQuery, domain.ID).
				Scan(&phpVersion, &sslEnabled, &projectType, &diskUsage, &bandwidth)
			if err != nil {
				// A domain without a site: the legacy full-account defaults, and
				// no PHP version, because nothing is known to run one (it used
				// to answer the literal 8.3).
				// Sitesi olmayan alan adı: bilinen bir PHP sürümü yoktur.
				phpVersion = ""
				sslEnabled = false
				projectType = "php"
			}
			if showPHP {
				phpVersionResponse = &phpVersion
			}
			if showSSL {
				sslEnabledResponse = &sslEnabled
				if certificate, ok := certificates[domain.ID]; ok {
					certificateResponse = &certificate
				}
			}
			if showStatistics {
				diskUsageResponse = &diskUsage
				bandwidthResponse = &bandwidth
			}
			if showProjectType {
				projectTypeResponse = &projectType
			}
		}

		parentID := domain.ParentDomainID
		if additionalUser && parentID != nil && !visibleDomains[*parentID] {
			parentID = nil
		}

		subdomainsKeepDNS := false
		if hasSubdomains[domain.ID] {
			usesDNS, err := p.subdomainsUseDomainDNS(r.Context(), domain.DNSManagement, domain.Name)
			if err != nil {
				writeServerError(w, err)
				return
			}
			subdomainsKeepDNS = !usesDNS
		}

		response = append(response, DomainResponse{
			ID:           domain.ID,
			DomainName:   domain.Name,
			PHPVersion:   phpVersionResponse,
			SSLEnabled:   sslEnabledResponse,
			Status:       domain.Status,
			ProjectType:  projectTypeResponse,
			CreatedAt:    domain.CreatedAt.Format("2006-01-02T15:04:05Z"),
			DiskUsage:    diskUsageResponse,
			Bandwidth:    bandwidthResponse,
			ParentID:     parentID,
			Access:       access,
			SiteConfig:   siteConfigFor(siteConfigs, domain.ID),
			RightsClosed: domainRightsClosed(r.Context(), closedRights, domain.SubscriptionID),
			HoldsProgram: appRecords.programs[domain.ID],
			HoldsApp:     appRecords.apps[domain.ID],

			SubdomainsKeepDNS: subdomainsKeepDNS,
			Certificate:       certificateResponse,
		})
	}

	json.NewEncoder(w).Encode(response)
}

// handleCreateDomain creates a new domain with site
func (p *Panel) handleCreateDomain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method == "OPTIONS" {
		return
	}

	if r.Method != "POST" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req services.CreateSiteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeClientError(w, http.StatusBadRequest, "invalid request")
		return
	}
	canonicalDomain, err := hostname.CanonicalFQDN(req.Domain)
	if err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := hostname.MailFQDN(canonicalDomain); err != nil {
		writeClientError(w, http.StatusBadRequest, err.Error())
		return
	}
	req.Domain = canonicalDomain

	// Requirement preflight FIRST — before anything is created. What a domain
	// needs depends on the ROLE it plays here: a php site needs a web server +
	// PHP-FPM; a static site a web server; and (D-009) every domain needs a DNS
	// server, because this panel serves its own domains' DNS. Doing this before
	// resolving the subscription matters: a rejected request must leave NOTHING
	// behind — the admin-subscription bootstrap below used to run first, so a
	// blocked "add domain" still created a stray subscription (caught in alpha).
	// Gereksinim ön-denetimi İLK — hiçbir şey oluşturulmadan önce. Bir domain'in
	// neye ihtiyacı olduğu buradaki ROLE bağlıdır: php sitesi web sunucusu +
	// PHP-FPM; statik site web sunucusu; ve (D-009) her domain bir DNS sunucusu
	// ister; çünkü bu panel kendi domain'lerinin DNS'ini sunar. Bunu aboneliği
	// çözmeden ÖNCE yapmak önemli: reddedilen istek arkasında HİÇBİR ŞEY
	// bırakmamalı — aşağıdaki admin-abonelik bootstrap'i önce koşuyordu, bu
	// yüzden engellenen "domain ekle" yine de öksüz bir abonelik oluşturuyordu
	// (alfada yakalandı).
	if req.ProjectType == "" {
		req.ProjectType = "php"
	}
	if !services.CreationProjectTypes[req.ProjectType] {
		writeClientError(w, http.StatusBadRequest, "project_type must be php, static, forwarding or dnsonly")
		return
	}
	// 19 December 2026: a forwarding domain is created with its target and
	// kind, checked by the hosting page's own check (forwarding_settings.go)
	// for the web server the new site is recorded on, before anything is
	// created. Every other type carries neither.
	if req.ProjectType == "forwarding" {
		settings, reason := checkForwardingSettings(req.ForwardTo, req.ForwardCode, core.WebServerForSeat(nil))
		if reason != "" {
			writeForwardTargetRefusal(w, reason)
			return
		}
		req.ForwardTo, req.ForwardCode = settings.To, settings.Code
	} else {
		req.ForwardTo, req.ForwardCode = "", 0
	}
	caps, err := p.hostingCaps(r.Context())
	if err != nil {
		if refusedDNSCheckTimedOut(w, err) {
			return
		}
		writeAgentError(w, err, "hosting capabilities")
		return
	}
	// A child keeps its parent's ownership even if the setup default changed.
	// Resolve the prospective subscription read-only so denied prerequisites
	// cannot bootstrap a stray account.
	parentDNSDomain := ""
	remoteConnectionID := ""
	prospectiveSubscription := req.SubscriptionID
	// A subscription named in the request is read only once the caller may
	// use it (security release, 20 November 2026): the parent lookup below
	// must not answer about another account's domains.
	if prospectiveSubscription != 0 {
		if early := currentCaller(r); early == nil || early.Role != roleAdmin {
			if err := p.canAccessSubscription(r.Context(), early, prospectiveSubscription); err != nil {
				writeClientError(w, http.StatusForbidden, "subscription not found or not permitted")
				return
			}
		}
	}
	if prospectiveSubscription == 0 {
		if caller := currentCaller(r); caller != nil {
			err := p.db.GetDB().QueryRowContext(r.Context(), `SELECT id FROM subscriptions WHERE owner_id = ? ORDER BY id LIMIT 1`, caller.ID).Scan(&prospectiveSubscription)
			if err != nil && !errors.Is(err, sql.ErrNoRows) {
				writeServerError(w, err)
				return
			}
		}
	}
	if prospectiveSubscription != 0 {
		_, parentName, child, err := p.resolveParentDomain(r.Context(), prospectiveSubscription, req.Domain)
		if err != nil {
			if errors.Is(err, errParentDomainUnavailable) {
				writeParentDomainUnavailable(w, req.Domain)
				return
			}
			writeServerError(w, err)
			return
		}
		if child {
			parentDNSDomain = parentName
			caps.DNSManagementMode, err = p.domainDNSManagementMode(r.Context(), parentName)
			if err != nil {
				writeServerError(w, err)
				return
			}
		}
	}

	if req.ProjectType == "dnsonly" && parentDNSDomain != "" && caps.DNSManagementMode != setupDNSModeLocal {
		writeCodedError(w, http.StatusConflict, "DNS_ONLY_REQUIRES_LOCAL_AUTHORITY", "a DNS-only child must retain its parent's local DNS authority", "/dns-infrastructure")
		return
	}
	if caps.DNSManagementMode == setupDNSModeExisting && req.ProjectType != "dnsonly" {
		remoteConnectionID, err = p.remoteDNSConnectionForCreation(r.Context(), parentDNSDomain)
		if err != nil {
			writeRemoteDNSUnavailable(w)
			return
		}
	}
	if (caps.DNSManagementMode == setupDNSModeLocal || req.ProjectType == "dnsonly") && caps.DNSServer == "" {
		writeDNSServerRequired(w, caps.DNSServerState, caps.DNSServerEngine, caps.DNSServerPeer,
			"no managed authoritative DNS engine is active; choose and activate BIND or PowerDNS first")
		return
	}
	if (caps.DNSManagementMode == setupDNSModeLocal || req.ProjectType == "dnsonly") && !caps.DNSIdentityReady {
		writeCodedError(w, http.StatusConflict, errCodeDNSSettingsRequired,
			"DNS identity is not configured — save the shared nameserver names and operating mode under Settings before adding a domain",
			"/dns-infrastructure")
		return
	}
	if req.ProjectType == "php" || req.ProjectType == "static" || req.ProjectType == "forwarding" {
		if caps.WebServer == "" {
			writeCodedError(w, http.StatusConflict, errCodeWebServerRequired,
				"no web server is installed — install Nginx or Apache from Components, or choose the DNS-only type",
				adminInstallAction(r, "nginx"))
			return
		}
		if req.ProjectType == "php" && len(caps.PHPVersions) == 0 {
			writeCodedError(w, http.StatusConflict, errCodePHPRequired,
				"PHP-FPM is not installed — install it from Components, or choose the static or DNS-only type",
				adminInstallAction(r, "php-fpm"))
			return
		}
	}

	// Resolve the target subscription and enforce ownership. Admins may
	// create under any subscription (default 1); everyone else must own the
	// subscription they create under.
	// Hedef aboneliği çöz ve sahipliği uygula. Yöneticiler herhangi bir
	// abonelik altında oluşturabilir (varsayılan 1); diğer herkes altında
	// oluşturduğu aboneliğin sahibi olmalıdır.
	caller := currentCaller(r)
	isAdmin := caller != nil && caller.Role == roleAdmin
	// Review S3 (pg_peer_names.go): the site's account is in the register of
	// names being made from before its name check until its creation has
	// ended, so an account-level PostgreSQL user of that name cannot be
	// checked and made in between (and the other way round). Second review
	// m2: the hold is taken right before the name check, after the caller's
	// access check, so a caller who may not add a domain to that
	// subscription never holds a name. (The quota check stays after the name
	// check: the administrator's name is checked before its subscription is
	// made, so the check cannot move after the quota as one block.)
	releaseAccount := func() {}
	defer func() { releaseAccount() }()
	holdAccount := func() bool {
		release, held := holdNewSiteAccount(w, caller, req.Domain)
		releaseAccount = release
		return held
	}
	// One name rule (hostname_claim.go), before anything is created. The
	// administrator's default subscription is its own, made on first use
	// below, so its name is checked before that bootstrap.
	claimChecked := false
	if req.SubscriptionID == 0 && isAdmin {
		if !holdAccount() {
			return
		}
		refusal, err := p.checkHostnameClaim(r.Context(), hostnameClaim{Name: req.Domain, OwnerID: caller.ID, OwnerIsAdmin: true, SiteAccount: true})
		if err != nil {
			writeServerError(w, err)
			return
		}
		if refusal != nil {
			writeHostnameClaimRefusal(w, caller, refusal)
			return
		}
		claimChecked = true
	}
	if req.SubscriptionID == 0 {
		if isAdmin {
			// Admin default: the admin's own subscription — created on first
			// use. A fresh install has NO subscriptions at all (the placeholder
			// admin and its seed subscription are dropped by migration 006), so
			// the old hard-coded "1" made the very first "add my domain" fail
			// with "subscription not found" — caught live on the Debian 13
			// golden path.
			// Admin varsayılanı: admin'in kendi aboneliği — ilk kullanımda
			// oluşturulur. Taze kurulumda HİÇ abonelik yoktur (yer-tutucu admin
			// ve seed aboneliği migration 006 ile silinir); eski sabit "1",
			// ilk "domain'imi ekle"yi "subscription not found" ile bozuyordu —
			// Debian 13 golden path'inde canlı yakalandı.
			// R-067 moved this to ensureAdminSubscription, because the
			// database path needed exactly the same thing and had it in
			// neither place. Find-or-create now happens once, inside a
			// transaction that takes the write lock before it reads, so two
			// first requests arriving together cannot create two.
			// R-067 bunu ensureAdminSubscription'a tasidi; veritabani yolu da
			// tam olarak ayni seye ihtiyac duyuyordu ve ikisinde de yoktu.
			id, created, err := p.ensureAdminSubscription(r.Context(), caller.ID)
			if err != nil {
				writeServerError(w, err)
				return
			}
			req.SubscriptionID = id
			if created {
				p.audit(r, "subscription.bootstrap", "subscription", id)
			}
		} else if caller != nil {
			// Smart default: fall back to the caller's own subscription so a
			// customer never has to know subscription IDs.
			// Akıllı varsayılan: çağıranın kendi aboneliğine düş; müşteri
			// abonelik kimliği bilmek zorunda kalmasın.
			err := p.db.GetDB().QueryRowContext(r.Context(),
				`SELECT id FROM subscriptions WHERE owner_id = ? ORDER BY id LIMIT 1`,
				caller.ID).Scan(&req.SubscriptionID)
			if err != nil {
				writeCodedError(w, http.StatusConflict, errCodeNoSubscription,
					"no subscription on this account; ask your provider to assign a plan", "")
				return
			}
		}
	}
	if !isAdmin {
		if err := p.canAccessSubscription(r.Context(), caller, req.SubscriptionID); err != nil {
			writeClientError(w, http.StatusForbidden, "subscription not found or not permitted")
			return
		}
	}
	if !claimChecked {
		if !holdAccount() {
			return
		}
		refusal, err := p.claimForSubscription(r.Context(), req.SubscriptionID, req.Domain, true)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if refusal != nil {
			writeHostnameClaimRefusal(w, caller, refusal)
			return
		}
	}

	// Quota: one more domain must fit, and the subscription must not already
	// be over its disk quota. Disk is a soft gate at creation — it refuses a
	// new site under an already-full account; it does not (yet) hard-stop a
	// running script from filling the disk (that needs OS filesystem quotas).
	// Kota: bir domain daha sığmalı ve abonelik disk kotasını çoktan aşmış
	// olmamalı. Disk, oluşturmada yumuşak bir kapıdır — zaten dolu bir hesap
	// altında yeni siteyi reddeder; çalışan bir betiğin diski doldurmasını
	// (henüz) sertçe durdurmaz (o, OS dosya sistemi kotası ister).
	if err := p.checkSubscriptionQuota(r.Context(), req.SubscriptionID, quotaDomains); err != nil {
		writeQuotaRefusal(w, err)
		return
	}
	if err := p.checkSubscriptionQuota(r.Context(), req.SubscriptionID, quotaDisk); err != nil {
		writeQuotaRefusal(w, err)
		return
	}

	// The PHP version of a new site is one this server runs, as the Agent
	// reports it (caps.PHPVersions, newest first; never empty here: a PHP site
	// without one was refused above). It used to be read from the Panel's own
	// disk as /etc/php/<version>/fpm, with the literal 8.3 when nothing was
	// found: on a host with one unversioned PHP-FPM (Arch) nothing is found,
	// so a site on PHP 8.5 was recorded as 8.3 and its socket was named
	// php8.3-fpm-site<N>.sock (measured, 12 Oct 2026). A version the request
	// names must be one of them too: a pool cannot be written for a PHP that
	// is not installed, and on such a host the name would be the only place
	// the wrong version lived.
	// Yeni bir sitenin PHP sürümü, Agent'ın bildirdiği ve bu sunucunun
	// çalıştırdığı sürümlerden biridir. Eskiden Panel'in kendi diskinden
	// okunuyor, bir şey bulunamazsa 8.3 yazılıyordu: tek ve sürümsüz PHP-FPM
	// olan bir sunucuda (Arch) PHP 8.5 çalıştıran site 8.3 diye kaydediliyordu.
	if req.ProjectType == "php" {
		if !isAdmin {
			// alpha.108 (D-038 §14): a customer's new site takes a version
			// the administrator offers — the one asked for, or the newest
			// offered one. An administrator is never restricted.
			// alpha.117 (D-042): narrowed by the subscription's rights.
			policy, rights, policyErr := p.subscriptionVersionPolicy(r.Context(), req.SubscriptionID)
			if policyErr != nil {
				writeServerError(w, policyErr)
				return
			}
			chosen, offered := customerSitePHPVersion(req.PHPVersion, caps.PHPVersions, policy)
			if !offered {
				if req.PHPVersion == "" {
					writeNoVersionRefusal(w, rights, "php", caps.PHPVersions)
				} else {
					writeVersionRefusal(w, rights, "php", req.PHPVersion)
				}
				return
			}
			req.PHPVersion = chosen
		}
		if req.PHPVersion == "" {
			// D-043: the default pick skips a version withdrawn for security
			// (with every one withdrawn, the refusal below names it).
			withdrawn, err := withdrawnVersions(r.Context(), p.db.GetDB())
			if err != nil {
				writeServerError(w, err)
				return
			}
			var usable []string
			for _, candidate := range caps.PHPVersions {
				if !versionWithdrawn(withdrawn, "php", candidate) {
					usable = append(usable, candidate)
				}
			}
			if len(usable) > 0 {
				caps.PHPVersions = usable
			}
		}
		version, installed := newSitePHPVersion(req.PHPVersion, caps.PHPVersions)
		if !installed {
			writePHPVersionNotInstalled(w, req.PHPVersion, caps.PHPVersions)
			return
		}
		// alpha.117 (D-043): a version withdrawn for security is never a
		// new site's version, the administrator's either.
		if p.refuseWithdrawnVersion(w, r, "php", "", version) {
			return
		}
		req.PHPVersion = version
	}
	if req.ProjectType != "php" {
		req.PHPVersion = ""
	}

	// Default SSL type
	if req.SSLType == "" {
		req.SSLType = "none"
	}

	// Default access method
	if req.AccessMethod == "" {
		req.AccessMethod = "sftp"
	}

	// Is this a subdomain of an existing domain in the same subscription? If
	// so it shares the site machinery but not the DNS: no new zone, just a
	// record in the parent's zone. Detected before site creation so we can
	// record the parent link.
	// Bu, aynı abonelikteki var olan bir domain'in subdomain'i mi? Öyleyse
	// site makinesini paylaşır ama DNS'i paylaşmaz: yeni zone yok, yalnız ana
	// domain'in zone'una bir kayıt. Ana domain bağını kaydedebilmek için site
	// oluşturmadan önce tespit edilir.
	parentID, parentName, isSubdomain, err := p.resolveParentDomain(
		r.Context(),
		req.SubscriptionID,
		req.Domain,
	)
	if err != nil {
		if errors.Is(err, errParentDomainUnavailable) {
			writeParentDomainUnavailable(w, req.Domain)
			return
		}
		writeServerError(w, err)
		return
	}
	req.DNSManagement = caps.DNSManagementMode
	if req.ProjectType == "dnsonly" {
		req.DNSManagement = setupDNSModeLocal
	}
	if isSubdomain {
		req.ParentDomainID = &parentID
		req.DNSManagement, err = p.domainDNSManagementMode(r.Context(), parentName)
		if err != nil {
			writeServerError(w, err)
			return
		}
		if req.DNSManagement == setupDNSModeLocal && caps.DNSServer == "" {
			writeDNSServerRequired(w, caps.DNSServerState, caps.DNSServerEngine, caps.DNSServerPeer, "the parent domain retains local DNS ownership; its authoritative DNS must be ready")
			return
		}
		if req.DNSManagement == setupDNSModeLocal && !caps.DNSIdentityReady {
			writeCodedError(w, http.StatusConflict, errCodeDNSServerRequired, "the parent domain retains local DNS ownership; its authoritative DNS must be ready", "/dns-infrastructure")
			return
		}
		if req.ProjectType == "dnsonly" && req.DNSManagement != setupDNSModeLocal {
			writeExternalDNSManaged(w)
			return
		}
	}

	if req.DNSManagement == setupDNSModeExisting {
		// Capture the server-selected immutable association; public JSON cannot
		// choose another connector or migrate an existing parent's ownership.
		exactConnectionID, err := p.remoteDNSConnectionForCreation(r.Context(), parentName)
		if err != nil || exactConnectionID != remoteConnectionID {
			writeRemoteDNSUnavailable(w)
			return
		}
		req.DNSRemoteConnectionID = exactConnectionID
	}
	createCtx, cancelCreate := context.WithTimeout(r.Context(), domainCreateTimeout)
	result, err := p.orchestrator.CreateSite(createCtx, &req)
	cancelCreate()
	// The creation has ended: the account exists, or nothing was made.
	releaseAccount()
	// R4a fix round (review A-S1): a new site's account joins the reach
	// table at the next sync even if the Agent's own add failed.
	markReachChanged()
	if err != nil {
		if hostname.IsNamespaceConflict(err) {
			// The database refused the name (migrations 018, 042, 080)
			// although the check above passed: the same answer.
			writeHostnameClaimRefusal(w, caller, genericHostnameClaimRefusal(req.Domain))
			return
		}
		if errors.Is(err, repositories.ErrParentDomainUnavailable) {
			// Its parent's deletion began after the check above.
			writeParentDomainUnavailable(w, req.Domain)
			return
		}
		if errors.Is(err, services.ErrSiteAccountTaken) {
			writeHostnameClaimRefusal(w, caller, &hostnameClaimRefusal{Reason: hostnameClaimAccountTaken, Name: req.Domain, Other: services.SiteUsername(req.Domain)})
			return
		}
		// D-053: the folder of an earlier site with this name is still on
		// the server (only the administrator reads the folder).
		var folderLeft *services.SiteFolderLeftError
		if errors.As(err, &folderLeft) {
			writeHostnameClaimRefusal(w, caller, &hostnameClaimRefusal{Reason: hostnameClaimSiteFolderLeft, Name: req.Domain, Other: folderLeft.Folder})
			return
		}
		// R4a: the Agent found the account's name a PostgreSQL user's, or
		// could not read them (pg_peer_names.go).
		if refusal, ok := siteAccountRoleRefusal(err, req.Domain); ok {
			writeHostnameClaimRefusal(w, caller, refusal)
			return
		}
		if writeSiteHomeMarkRefused(w, r, req.Domain, err) {
			return
		}
		if refusal, ok := hostingRootNotTraversable(err); ok {
			writeHostingRootNotTraversable(w, refusal)
			return
		}
		if refusal, confirmed, ok := webServerRefusedConfig(err); ok {
			writeSiteWebServerRefused(w, caller, req.Domain, refusal, confirmed, false)
			return
		}
		if failed, confirmed, ok := sitePHPServiceFailure(err); ok {
			writeSitePHPServiceFailed(w, caller, req.Domain, req.PHPVersion, failed, confirmed)
			return
		}
		writeServerError(w, err)
		return
	}
	p.audit(r, "domain.create", "domain", result.DomainID)
	// alpha.150 (D-048): a new site is inside its limits from its first
	// start; one its account's cron files kept in cron (a cron.allow that
	// could not be written) is moved by the panel's worker.
	p.pokeSiteAutoMove()
	// 22 Nov 2026 (B2): a reply of another account that still names this
	// name (left from before it was deleted elsewhere) is rewritten now.
	p.reconcileAutoresponderAddressesAfter(context.WithoutCancel(r.Context()), "domain_added")
	// A domain that can send mail from this server gets its DKIM key,
	// signing and (where this server keeps the zone) its record by itself,
	// after this request has published the zone (domain_dkim_automatic.go).
	// It never fails the creation.
	defer p.queueAutomaticDKIMForNewDomain(r.Context(), result.DomainID, req.Domain)()
	if req.DNSManagement == setupDNSModeExternal {
		_ = json.NewEncoder(w).Encode(result)
		return
	}
	dnsCtx, cancelDNS := context.WithTimeout(
		context.WithoutCancel(r.Context()),
		domainDNSPublicationTimeout,
	)
	defer cancelDNS()

	if req.DNSManagement == setupDNSModeExisting {
		if err := p.ensureRemoteDomainDNS(dnsCtx, req.Domain); err != nil {
			log.Printf("remote DNS publication pending for %s: %v", req.Domain, err)
			p.audit(r, "domain.create.dns_pending", "domain", result.DomainID)
			writeDomainCreatePartialSuccess(w, result.DomainID, req.Domain, false)
			return
		}
		// The domain's mail records go to the main DNS server too, like a
		// zone kept here gets them from its template (alpha.114 lab E6).
		p.publishRemoteDomainMailOnCreate(dnsCtx, result.DomainID, req.Domain)
		_ = json.NewEncoder(w).Encode(result)
		return
	}

	if isSubdomain {
		// Link the child to its parent and add its address record to the
		// parent's zone — no separate zone for a subdomain.
		// Çocuğu ana domain'e bağla ve adres kaydını ana domain'in zone'una
		// ekle — subdomain için ayrı zone yok.
		dnsResult, err := p.addSubdomainToParentZone(
			dnsCtx,
			parentName,
			req.Domain,
		)
		if err != nil {
			log.Printf("subdomain DNS publication for %s through %s: %v", req.Domain, parentName, err)
			p.audit(r, "domain.create.dns_pending", "domain", result.DomainID)
			writeDomainCreatePartialSuccess(
				w,
				result.DomainID,
				req.Domain,
				dnsResult.LedgerReady,
			)
			return
		}
	} else {
		// The site already exists, so a DNS failure must not trigger a risky
		// rollback. Return its identity as an explicit partial success: the UI can
		// close Create, refresh the list and continue in this domain's management
		// screen instead of telling the operator to submit a duplicate Create.
		zoneExists, site, err := p.publishTopLevelDomainZone(dnsCtx, req.Domain)
		if err != nil {
			log.Printf("dns zone publication for %s: %v", req.Domain, err)
			writeDomainCreatePartialSuccess(w, result.DomainID, req.Domain, zoneExists)
			return
		}
		if site != nil {
			// The site took over the infrastructure zone: say which of its
			// names were given an address and which already point elsewhere.
			raw, _ := json.Marshal(result)
			answer := map[string]any{}
			_ = json.Unmarshal(raw, &answer)
			answer["site_records"] = site
			_ = json.NewEncoder(w).Encode(answer)
			return
		}
	}

	json.NewEncoder(w).Encode(result)
}

func (p *Panel) publishNewTopLevelDomainZone(ctx context.Context, domain string) (bool, error) {
	exists, _, err := p.publishTopLevelDomainZone(ctx, domain)
	return exists, err
}

// publishTopLevelDomainZone creates the zone from its template or, for the
// infrastructure zone setup made, adds only the site's missing addresses
// (addInfrastructureZoneSiteRecords), then publishes it.
func (p *Panel) publishTopLevelDomainZone(ctx context.Context, domain string) (bool, *infrastructureSiteRecords, error) {
	_, created, err := p.createZoneWithTemplate(ctx, domain)
	if err != nil {
		return false, nil, fmt.Errorf("create DNS zone: %w", err)
	}
	var site *infrastructureSiteRecords
	if !created {
		if site, err = p.addInfrastructureZoneSiteRecords(ctx, domain); err != nil {
			return true, nil, fmt.Errorf("add the site's addresses: %w", err)
		}
	}
	if err := p.syncZoneToDNS(ctx, domain, false); err != nil {
		return true, site, fmt.Errorf("publish DNS zone: %w", err)
	}
	return true, site, nil
}

// handleDeleteDomain deletes a domain
func (p *Panel) handleDeleteDomain(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != "DELETE" {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Extract domain ID from URL path
	idStr := r.URL.Path[len("/api/v1/domains/"):]
	domainID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid domain ID", http.StatusBadRequest)
		return
	}
	// alpha.128 (G15): a deletion sent with an API token names the domain it
	// deletes (confirm_domain); a mistyped id deletes nothing.
	if !p.requireAPITokenDomainConfirmation(w, r, domainID) {
		return
	}
	// alpha.134: the person's choice for the domain's databases ("keep", the
	// default, or "delete"); the same accounts that may delete the domain
	// choose it (domain_delete_cleanup.go).
	requestedDatabases, validChoice := requestedDomainDeletionDatabases(r)
	if !validChoice {
		writeClientError(w, http.StatusBadRequest, "databases must be keep or delete")
		return
	}
	// Another press while this domain's deletion request is still running:
	// answered at once, nothing is started (domain_deletion_already_running.go).
	if p.deletionsRunning.isRunning(domainID) {
		var name string
		_ = p.db.GetDB().QueryRowContext(r.Context(), `SELECT name FROM domains WHERE id = ?`, domainID).Scan(&name)
		writeDomainDeletionAlreadyRunning(w, domainID, name)
		return
	}
	unlock := lockDomainSSLOperation(domainID)
	defer unlock()
	ctx, cancel := sslDurableContext(r.Context())
	defer cancel()

	// Get domain
	domainRepo := repositories.NewPostgresDomainRepository(p.db.GetDB())
	domain, err := domainRepo.GetByID(ctx, domainID)
	if err != nil {
		http.Error(w, "domain not found", http.StatusNotFound)
		return
	}
	// A domain that has subdomains is not deleted; nothing has changed yet
	// (domain_subdomains.go).
	if p.refuseDomainDeleteWithSubdomains(w, r, domainID, domain.Name, domain.DNSManagement) {
		return
	}
	// A joined server's deletion that waits only for the main DNS server
	// continues by itself; a press repeats nothing.
	if continues, name, err := p.domainDeletionContinuesByItself(ctx, domainID); err != nil {
		writeServerError(w, err)
		return
	} else if continues {
		p.writeDomainDeletionContinuing(w, ctx, domainID, name)
		return
	}
	// A retry repeats the accepted plan: one that names the other database
	// choice is refused before anything changes.
	if err := p.checkDomainDeletionPlan(ctx, domainID, domain.Name, requestedDatabases); err != nil {
		writeDomainDeletionPlanFixed(w, err)
		return
	}
	// A person's press runs the deletion again: a kept run of finishing
	// failures ends, so the automatic backoff starts afresh
	// (domain_deletion_finish_backoff.go).
	p.clearDomainDeletionFinish(ctx, domainID)
	// R3a fix round (L-S3, A-M6): not while an application of the site is
	// being set up or removed (the catalogue holds appInstallMutex for its
	// whole operation): the person waits for it to end, then deletes again.
	// Held through the deletion, so none starts meanwhile. A WordPress read,
	// update or copy has no such Panel gate; the Agent's deletion stops its
	// step and refuses the next (site_tool_step.go closeSiteToolSteps).
	installMu := appInstallMutex(domainID)
	if !installMu.TryLock() {
		writeCodedErrorVars(w, http.StatusConflict, errCodeDomainDeleteStepRunning,
			"Nothing was deleted: an application is being set up or removed on "+domain.Name+" right now. Wait until that ends (the domain's Applications section shows it), then delete the domain again.",
			"", nil, map[string]string{"domain": domain.Name})
		return
	}
	defer installMu.Unlock()
	// alpha.118: an AI or automation app on the domain is removed first.
	if p.refuseDomainDeleteWithServiceApp(w, r, domainID) {
		return
	}
	// alpha.119: and a runtime app (uploaded program).
	if p.refuseDomainDeleteWithRuntimeApp(w, r, domainID) {
		return
	}
	// Not while mail is being copied into its mailboxes from another server:
	// Stop first (the copy would go on writing into a deleted mailbox).
	if p.refuseWhileMailCopyActive(w, ctx, "domain_id = ?", domainID) {
		return
	}
	if domain.DNSManagement == setupDNSModeLocal {
		if _, ready := p.requireActiveDNSPublisherForMutation(w, r.Context()); !ready {
			return
		}
	} else if domain.DNSManagement != setupDNSModeExternal && domain.DNSManagement != setupDNSModeExisting {
		writeServerError(w, errors.New("domain DNS ownership is invalid"))
		return
	}
	if err := p.ensureHSTSAllowsHostnameRemoval(ctx, domainID); err != nil {
		if !writeHSTSRemovalRefusal(w, err, "the domain") {
			writeServerError(w, err)
		}
		return
	}

	// A subdomain's DNS lives in its parent's zone, not a zone of its own —
	// resolve the parent so we remove the right record on delete.
	// Bir subdomain'in DNS'i kendi zone'unda değil ana domain'inin
	// zone'undadır — silmede doğru kaydı kaldırmak için ana domain'i çöz.
	var parentDomainID *int
	var parentDomainName string
	if err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT parent_domain_id FROM domains WHERE id = ?`, domainID).
		Scan(&parentDomainID); err != nil {
		writeServerError(w, fmt.Errorf("read domain parent identity: %w", err))
		return
	}
	if parentDomainID != nil {
		if err := p.db.GetDB().QueryRowContext(ctx,
			`SELECT name FROM domains WHERE id = ?`, *parentDomainID).
			Scan(&parentDomainName); err != nil {
			writeServerError(w, fmt.Errorf("read parent domain identity: %w", err))
			return
		}
	}

	var siteID, siteSubscriptionID int
	var docroot, phpVersion, projectType, siteWebServer string
	hasSite := true
	if err := p.db.GetDB().QueryRowContext(ctx,
		`SELECT s.id, d.subscription_id, s.document_root,
		        COALESCE(s.php_version,''), COALESCE(s.project_type,'php'),
		        COALESCE(s.web_server,'')
		 FROM sites s
		 JOIN domains d ON d.id = s.domain_id
		 WHERE s.domain_id = ?`,
		domainID).Scan(&siteID, &siteSubscriptionID, &docroot, &phpVersion, &projectType, &siteWebServer); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Historic DNS-only domains may predate the placeholder site row.
			// They have no OS resources to remove.
			hasSite = false
			projectType = "dnsonly"
		} else {
			writeServerError(w, err)
			return
		}
	}

	if hasSite && projectType != "dnsonly" {
		if err := hostingpath.ValidateDocumentRoot(docroot, domain.Name); err != nil {
			writeServerError(w, fmt.Errorf("stored site identity is inconsistent: %w", err))
			return
		}
		// R3a: a site whose PHP runs in a service of its own is deleted as any
		// site; the Agent's deletion removes that service first.
	}
	// Deletion may ask the privileged agent to converge the domain mail
	// runtime (when the panel's records show one) and to tear down the site.
	// Check the paired build before publishing any durable deletion marker or
	// mail-TLS change.
	if err := p.requireMatchingAgentBuild(ctx); err != nil {
		writeClientError(w, http.StatusServiceUnavailable, err.Error())
		return
	}
	// D-053 review S5 (14 December 2026): a site whose folder exists without
	// CelikPanel's mark, or whose mark cannot be read, is not deleted at all.
	// The Agent checks it before the deletion marker, the mail stage or any
	// step of the site, so the refusal changes nothing; the deletion itself
	// proves it again (cmd/agent/site_rpc.go DeleteSite).
	if hasSite && projectType != "dnsonly" {
		if refused := p.checkSiteDeletion(ctx, w, r, siteID, siteSubscriptionID, domainID, domain.Name, phpVersion, siteWebServer); refused {
			return
		}
	}

	// Capture agent-generated staged lineages before the cascading domain
	// delete removes the certificate ledger. Canonical legacy/domain lineages
	// are handled separately by the agent and never authorize global deletion.
	deleteCanonicalLineage, stagedLineages, err := domainDeletionCertificateLineages(ctx, p.db.GetDB(), domainID, domain.Name)
	if err != nil {
		writeServerError(w, err)
		return
	}

	// From the marker on, a status read of this domain says the deletion is
	// running until this request answers (domain_deletion_running.go).
	defer p.deletionsRunning.begin(domainID)()
	// Each stage is recorded as it starts, so a status read during this
	// request shows the live step (memory only; reads never change it).
	step := func(stage string) { p.deletionsRunning.setStep(domainID, stage) }
	step("mail_tls_cleanup")
	p.mailMutationMu.Lock()
	if p.refuseWhileMailBackRuns(w, ctx, domainID, 0) {
		p.mailMutationMu.Unlock()
		return
	}
	firstDeletionAttempt, err := p.markDomainDeletionPending(ctx, domainID)
	if err != nil {
		p.mailMutationMu.Unlock()
		// A subdomain added since the check above is a refusal, not an error.
		p.writeDomainSubdomainsRefusal(w, r, domain.Name, domain.DNSManagement, err)
		return
	}

	// The accepted plan is saved with the marker; a retry reads it back.
	plan, err := p.acceptDomainDeletionPlan(ctx, domainID, domain.Name, requestedDatabases)
	if err != nil {
		p.mailMutationMu.Unlock()
		if errors.Is(err, errDomainDeletionPlanFixed) {
			writeDomainDeletionPlanFixed(w, err)
			return
		}
		if firstDeletionAttempt {
			if restoreErr := p.restoreDomainDeletionStart(ctx, domainID); restoreErr != nil {
				err = fmt.Errorf("%v; restore domain status: %w", err, restoreErr)
			}
		}
		writeServerError(w, err)
		return
	}
	var kept domainDeletionKept
	kept.planDatabases(plan)
	pending := func(stage string, cause error) {
		p.writeDomainDeletionPendingKept(w, r, domainID, domain.Name, stage, cause, &kept)
	}

	_, err = p.prepareDomainMailTLSRemoval(ctx, domainID)
	if err != nil {
		if !firstDeletionAttempt {
			p.mailMutationMu.Unlock()
			p.writeDomainDeletionPending(
				w, r, domainID, domain.Name, "mail_tls_cleanup", err,
			)
			return
		}
		if restoreErr := p.restoreDomainDeletionStart(ctx, domainID); restoreErr != nil {
			p.mailMutationMu.Unlock()
			p.writeDomainDeletionPending(
				w,
				r,
				domainID,
				domain.Name,
				"mail_tls_cleanup",
				fmt.Errorf("%v; restore domain status: %w", err, restoreErr),
			)
			return
		}
		p.mailMutationMu.Unlock()
		writeServerError(w, err)
		return
	}

	// The mail stage runs only when the panel's own records show a mail
	// runtime for this domain on this server (domain_delete_mail_stage.go).
	step(domainDeletionStageMailRuntime)
	mailRan, keptMail, err := p.runDomainDeletionMailStageLocked(ctx, domainID, domain.Name)
	// 22 Nov 2026 (second review of alpha.143, B2): from the deletion marker
	// on, the domain's forwarders and catch-all no longer count, so an
	// out-of-office reply elsewhere that names an address of this domain is
	// rewritten now, under the same mail lock, whether or not the stage
	// finished (mail_autoresponder_own.go).
	p.reconcileAutoresponderAddressesLocked(context.WithoutCancel(ctx), "domain_deleted")
	if err != nil {
		p.mailMutationMu.Unlock()
		pending(domainDeletionStageMailRuntime, err)
		return
	}
	// alpha.135: the stored mail joins the holding list (30 days).
	if keptMail != nil {
		kept.Mail = p.holdDomainDeletionItem(ctx, r, holdingRecord{
			ID: holdingMailID(keptMail.Name), Kind: transport.HeldItemMail, Name: keptMail.Name,
			DomainID: domainID, Domain: domain.Name, Bytes: keptMail.Bytes, Path: keptMail.Path,
		})
	}
	// 23 Dec 2026: and so do the nightly copies of its mailboxes.
	kept.MailNights = p.holdMailNights(ctx, r, domainID, domain.Name, 0, "")
	// The DKIM key CelikPanel made for this domain goes with it; a key or
	// table line it did not make is kept and named. This never stops the
	// deletion (domain_dkim_automatic.go).
	dkimCleanup := p.removeDomainDKIMLocked(ctx, domainID, domain.Name)
	p.mailMutationMu.Unlock()
	if dkimCleanup.Removed {
		p.kickAutomaticDKIM()
	}
	if dkimCleanup.worthReporting() {
		log.Printf("domain deletion for %s: DKIM cleanup: removed=%t kept_key=%q owner_lines=%d error=%q",
			domain.Name, dkimCleanup.Removed, dkimCleanup.KeptKey, len(dkimCleanup.OwnerTableLines), dkimCleanup.Error)
		p.audit(r, "domain.delete.dkim_kept:"+domain.Name, "domain", domainID)
	}
	if !mailRan {
		log.Printf("domain deletion for %s: mail runtime cleanup skipped: no mail runtime for this domain on this server", domain.Name)
		p.audit(r, "domain.delete.mail_runtime_absent:"+domain.Name, "domain", domainID)
	}
	// alpha.134: the server's sender-limit lists and per-domain mail options
	// are written again without this domain (domain_delete_cleanup.go).
	step(domainDeletionStageMailLists)
	if err := p.runDomainDeletionMailListsStage(ctx); err != nil {
		pending(domainDeletionStageMailLists,
			p.recordDomainDeletionStageFailure(ctx, domainID, domain.Name, domainDeletionStageMailLists, err, false))
		return
	}

	// Tear down the system side first — vhost, PHP pool, app unit, system
	// user, files. If that fails the ledger row stays, the honest error goes
	// out, and the delete can be retried; a row deleted while the site still
	// serves would hide real state.
	// Önce sistem tarafını sök — vhost, PHP havuzu, uygulama unit'i, sistem
	// kullanıcısı, dosyalar. Başarısız olursa defter kaydı kalır, dürüst hata
	// gider ve silme yeniden denenebilir; site sunulmaya devam ederken
	// silinen bir kayıt gerçek durumu gizlerdi.
	// DNS-only domains have nothing on the OS (no user, no files, no vhost) —
	// there is nothing for the agent to tear down, and its path guard would
	// rightly refuse the empty docroot.
	// Yalnız-DNS domain'lerin OS'ta hiçbir şeyi yok (kullanıcı, dosya, vhost
	// yok) — agent'ın sökeceği bir şey yok; yol koruması boş docroot'u zaten
	// haklı olarak reddederdi.
	step("site_cleanup")
	if hasSite && projectType != "dnsonly" {
		siteHome, err := hostingpath.SiteHome(domain.Name)
		if err != nil {
			writeServerError(w, fmt.Errorf("derive stored site home: %w", err))
			return
		}
		var agentResp transport.DeleteSiteResponse
		agentReq := transport.DeleteSiteRequest{
			ExpectedBuildCommit: strings.TrimSpace(buildCommit),
			SiteID:              siteID,
			SubscriptionID:      siteSubscriptionID,
			DomainID:            domainID,
			Domain:              domain.Name,
			Username:            services.SiteUsername(domain.Name),
			PHPVersion:          phpVersion,
			SiteHome:            siteHome,
			WebServer:           core.SiteWebServerOnTheWire(siteWebServer),
		}
		if err := p.callAgentContext(ctx, "Agent.DeleteSite", &agentReq, &agentResp); err != nil {
			pending(domainDeletionStageSite,
				p.recordDomainDeletionStageFailure(ctx, domainID, domain.Name, domainDeletionStageSite, err, false))
			return
		}
		// R4a: the Agent took the account out of the reach table; the next
		// sync follows the records (site_reach.go).
		markReachChanged()
		// S4 R2a: a limits file of the site the server owner had changed is
		// moved aside, not removed; the audit log names where it is.
		if len(agentResp.SliceFilesAside) > 0 {
			p.auditDetailed(r, "site.limits_file_aside", "domain", domainID, map[string]any{
				"site": domain.Name, "files": agentResp.SliceFilesAside,
			})
		}
		// D-053 (14 December 2026): a folder at the site's name that is not
		// proved this site's, and (review B-M1) an owner-changed file access
		// unit file, stayed on the server. The audit log names them; the
		// administrator's answer says where and why, a customer's and a
		// reseller's carry no server path.
		// A deletion the Agent refused before anything was removed (the
		// folder lost its mark after the check) keeps nothing to name: the
		// marker stays and the person's next deletion is checked again.
		if agentResp.NotDeleted == "" && (agentResp.HomeKept != nil || agentResp.AccessUnitKept != "") {
			details := map[string]any{"site": domain.Name}
			if agentResp.HomeKept != nil {
				details["folder"], details["reason"] = agentResp.HomeKept.Folder, agentResp.HomeKept.Reason
			}
			if agentResp.AccessUnitKept != "" {
				details["access_unit"] = agentResp.AccessUnitKept
			}
			p.auditDetailed(r, "site.files_kept:"+domain.Name, "domain", domainID, details)
			if currentCaller(r).hasAccountRole(roleAdmin) {
				if agentResp.HomeKept != nil {
					kept.SiteFolder = &domainDeletionSiteFolderKept{Reason: agentResp.HomeKept.Reason, Path: agentResp.HomeKept.Folder}
				}
				kept.AccessUnit = agentResp.AccessUnitKept
			}
		}
		// alpha.135: the domain's backups on this server join the holding
		// list (30 days); remote backup targets are never touched.
		if backups := agentResp.KeptBackups; backups != nil {
			bytes := backups.Bytes
			if backups.Unknown {
				bytes = -1
			}
			kept.Backups = p.holdDomainDeletionItem(ctx, r, holdingRecord{
				ID: holdingBackupsID(siteSubscriptionID, domainID), Kind: transport.HeldItemBackups,
				SubscriptionID: siteSubscriptionID, DomainID: domainID, Domain: domain.Name,
				Bytes: bytes, Files: backups.Files, Path: backups.Path,
			})
		}
		if !agentResp.Success && agentResp.Incomplete == transport.SiteDeleteIncompleteProcesses {
			// Review S6: sign-in is closed and the site no longer answers, but
			// a program of the account could not be ended; typed, so the
			// administrator reads the account and what to look at.
			pending(domainDeletionStageSite, p.recordSiteProcessesLeft(ctx, domainID, domain.Name, agentResp.Error))
			return
		}
		if !agentResp.Success && agentResp.NotDeleted == transport.SiteNotDeletedStepRunning {
			// Review SF6: a step of the site still ran, and the Agent did not
			// wait behind it; nothing of the website was removed. The marker
			// stays and the same deletion goes on once the step has ended.
			pending(domainDeletionStageSite,
				p.recordSiteStageReason(ctx, domainID, domain.Name, domainDeletionReasonSiteStepRunning, agentResp.Error))
			return
		}
		if !agentResp.Success {
			// The Agent answered which parts are still there: a verified
			// failure, kept with the marker (D-024).
			pending(domainDeletionStageSite,
				p.recordDomainDeletionStageFailure(ctx, domainID, domain.Name, domainDeletionStageSite,
					errors.New(agentResp.Error), true))
			return
		}
	}

	// alpha.134: the domain's databases, as the accepted plan says: unbound
	// and kept, or deleted by the one database deletion (database_delete.go).
	step(domainDeletionStageDatabases)
	if err := p.runDomainDeletionDatabaseStage(ctx, r, domainID, domain.Name, plan, &kept); err != nil {
		pending(domainDeletionStageDatabases, err)
		return
	}

	step("dns_cleanup")
	if domain.DNSManagement == setupDNSModeExisting || localSubdomainDeletion(domain.DNSManagement, parentDomainName) {
		// The site and mail are gone: from here the joined server carries the
		// removal on the main DNS server to its end by itself, even when this
		// request stops waiting (remote_dns_deletion_resume.go). A local
		// subdomain's deletion keeps the same record: it finishes by itself
		// once its parent zone's saved change is published
		// (domain_deletion_parent_zone.go).
		if err := p.recordRemoteDNSDeletionStage(ctx, domainID, domain.Name); err != nil {
			pending("dns_cleanup", err)
			return
		}
	}
	if err := p.removeDomainDNSForDeletion(ctx, domain.Name, parentDomainName); err != nil {
		pending("dns_cleanup", err)
		return
	}
	step("certificate_cleanup")
	if err := p.removeManagedDomainCertificates(
		ctx,
		domain.Name,
		deleteCanonicalLineage,
		stagedLineages,
	); err != nil {
		if domain.DNSManagement == setupDNSModeLocal {
			p.recordDomainDeletionFinishFailure(ctx, domainID, domain.Name,
				&domainDeletionFinishStageError{Stage: "certificate_cleanup", Err: err})
		}
		pending("certificate_cleanup", err)
		return
	}
	step("ledger_delete")
	if err := p.finalizeDomainDeletion(ctx, domainID); err != nil {
		if domain.DNSManagement == setupDNSModeLocal {
			p.recordDomainDeletionFinishFailure(ctx, domainID, domain.Name,
				&domainDeletionFinishStageError{Stage: "ledger_delete", Err: err})
		}
		pending("ledger_delete", err)
		return
	}
	p.clearDomainDeletionFinish(ctx, domainID)

	if err := p.clearDomainDeletionFailure(ctx, domainID); err != nil {
		log.Printf("domain deletion for %s completed; %v", domain.Name, err)
	}
	if domain.DNSManagement == setupDNSModeExisting || localSubdomainDeletion(domain.DNSManagement, parentDomainName) {
		p.clearRemoteDNSDeletionStage(ctx, domainID)
		p.remoteDNSDeletions().forget(domainID)
	}
	p.audit(r, "domain.delete:"+domain.Name, "domain", domainID)
	w.WriteHeader(http.StatusOK)
	answer := map[string]any{
		"status": "deleted",
		"domain": domain.Name,
	}
	if dkimCleanup.worthReporting() {
		answer["dkim"] = dkimCleanup
	}
	if !kept.empty() {
		answer["kept"] = kept
	}
	json.NewEncoder(w).Encode(answer)
}
