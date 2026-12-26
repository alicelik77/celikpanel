package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/transport"
)

func setupCheck(id string, ready bool, err error) serverSetupCheck {
	check := serverSetupCheck{ID: id, State: "action_required", Code: id + "_required"}
	if err != nil {
		check.State = "unknown"
		check.Code = id + "_unavailable"
	} else if ready {
		check.State = "ready"
		check.Code = "ready"
	}
	return check
}

const (
	setupDNSReasonEngineNotReady = "dns_engine_not_ready"
	// The active DNS software is installed and the panel's, but a verified
	// reading says it is not running: the owner starts it (alpha.129 lab).
	setupDNSReasonEngineStopped        = "dns_engine_stopped"
	setupDNSReasonPairNotReady         = "dns_pair_not_ready"
	setupDNSReasonNameserversNotPublic = "dns_nameservers_not_public"
)

// setupDNSPublisherReason is what an unready DNS publisher waits for. One
// server keeping its own DNS has no pair, so it waits for its own DNS
// software, never for a backup DNS server (Bag 1).
// Tek sunucunun cifti yoktur: kendi DNS yazilimini bekler.
func setupDNSPublisherReason(draft serverSetupDraft) string {
	if serverSetupStandaloneDNS(draft) {
		return setupDNSReasonEngineNotReady
	}
	return setupDNSReasonPairNotReady
}

// setupDNSCheck is the final DNS check with its typed reason and the names
// the sentence needs (no secret, only reviewed names and addresses). A
// publishing connection that could not be proven now is "unknown", not an
// action: nobody may need to act (D-024).
func setupDNSCheck(draft serverSetupDraft, ready bool, reason string, err error) serverSetupCheck {
	check := setupCheck("dns", ready, err)
	if ready || reason == "" || err != nil {
		return check
	}
	if reason == setupDNSReasonPublisherUnconfirmed {
		check.State, check.Code = "unknown", "dns_unavailable"
	}
	check.Reason = reason
	vars := map[string]string{}
	for key, value := range map[string]string{"ns1": draft.NS1, "ns2": draft.NS2, "local_ip": draft.LocalIP, "peer_ip": draft.PeerIP} {
		if value != "" {
			vars[key] = value
		}
	}
	if draft.DNSPublisherEndpoint != "" {
		vars["primary"] = serverSetupPublisherHost(draft.DNSPublisherEndpoint)
	}
	if len(vars) > 0 {
		check.Vars = vars
	}
	return check
}

// setupTLSReady asks the panel's own listener for its certificate. An answer
// that did not come in time is an error, not "not ready": nobody has to act
// on a certificate because the server was busy.
func setupTLSReady(ctx context.Context, domain string) (bool, error) {
	if domain == "" {
		return false, nil
	}
	host, port, err := net.SplitHostPort(listenAddr())
	if err != nil {
		return false, nil
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	}
	if host == "::" {
		host = "::1"
	}
	// Dial only the configured listener; the name is used for certificate
	// verification, never as an arbitrary network target.
	// Yalniz panel dinleyicisine baglan; alan adi sertifika dogrulamasi icindir.
	dialer := tls.Dialer{Config: &tls.Config{ServerName: domain, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		if ctx.Err() != nil {
			return false, fmt.Errorf("the panel's own HTTPS address did not answer in time: %w", ctx.Err())
		}
		return false, nil
	}
	conn.Close()
	return true, nil
}

// The final check asks its questions one after another, each with its own
// time: a busy server answers each of them slowly, and asked side by side
// they would only slow each other down until all of them ran out together. A
// program that hangs costs its own question's time and leaves the other
// answers as they are. Until 26 December 2026 all questions shared 18 s, so a
// slow server on which everything worked never finished its setup.
// Son kontrol sorularini sirayla sorar ve her sorunun kendi suresi vardir.
const (
	// The panel's own HTTPS address, and one local mail listener.
	serverSetupListenerCheckLimit = 15 * time.Second
	// One question to the Agent; longer than the Agent's own time for it.
	serverSetupAgentCheckLimit = 45 * time.Second
	// The DNS check asks the DNS program up to three times (40 s in the
	// Agent each) and public DNS once.
	serverSetupDNSCheckLimit = 2*time.Minute + 30*time.Second
	// The mail host's identity: public DNS and port 25 in the Agent.
	serverSetupMailHealthLimit = time.Minute
	// serverSetupCheckPassLimit is the time of a whole pass asked for by the
	// page. It exceeds the sum of the limits above and in
	// setupMailIPv6Check, so a pass always ends with its answers and never by
	// being cut. The page waits a little longer still (web:
	// setupChecksRequestLimit).
	serverSetupCheckPassLimit = 10 * time.Minute
)

// serverSetupCheckTime gives one question of the final check its own time.
// Tests replace it to stand in for a slow or a hanging answer.
var serverSetupCheckTime = func(ctx context.Context, _ string, limit time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, limit)
}

// askServerSetupCheck runs one question of the final check in its own time.
func askServerSetupCheck(ctx context.Context, id string, limit time.Duration, ask func(context.Context) error) error {
	own, cancel := serverSetupCheckTime(ctx, id, limit)
	defer cancel()
	return ask(withAgentRPCReadTime(own, limit))
}

func (p *Panel) serverSetupCompletionChecks(ctx context.Context, draft serverSetupDraft) ([]serverSetupCheck, error) {
	if p.serverSetupProbe != nil {
		return p.serverSetupProbe(ctx, draft)
	}
	askAgent := func(id, method string, args, reply any) error {
		return askServerSetupCheck(ctx, id, serverSetupAgentCheckLimit, func(ctx context.Context) error {
			return p.callAgentContext(ctx, method, args, reply)
		})
	}
	checks := []serverSetupCheck{}
	cert := currentPanelCert()
	tlsReady := cert.HTTPSEnabled && !cert.SelfSigned && cert.ExpiresAt.After(time.Now())
	var panelTLSErr error
	if tlsReady {
		panelTLSErr = askServerSetupCheck(ctx, "panel_https", serverSetupListenerCheckLimit, func(ctx context.Context) (err error) {
			tlsReady, err = setupTLSReady(ctx, draft.PanelDomain)
			return err
		})
	}
	checks = append(checks, setupCheck("panel_https", tlsReady, panelTLSErr))
	var renewal transport.PanelRenewalReadinessResponse
	var renewalErr error
	if draft.PanelDomain != "" {
		renewalErr = askAgent("panel_renewal", "Agent.PanelRenewalReadiness", &transport.PanelRenewalReadinessRequest{Domain: draft.PanelDomain}, &renewal)
	}
	checks = append(checks, setupCheck("panel_renewal", renewal.Ready, renewalErr))
	var firewall transport.FirewallStatusResponse
	firewallErr := askAgent("firewall", "Agent.FirewallStatus", &transport.Empty{}, &firewall)
	// Required ports are checked after the fresh installed-service inventory
	// below; a saved enabled flag cannot prove that current workloads are reachable.
	var dnsCheck serverSetupCheck
	_ = askServerSetupCheck(ctx, "dns", serverSetupDNSCheckLimit, func(ctx context.Context) error {
		dnsCheck = p.serverSetupDNSCompletionCheck(ctx, draft)
		return nil
	})
	checks = append(checks, dnsCheck)
	var installed []string
	installedErr := askAgent("installed", "Agent.InstalledServiceIDsStrict", &transport.Empty{}, &installed)
	firewallReady := installedErr == nil && setupFirewallReady(firewall, installed, panelPort())
	if firewallErr == nil {
		firewallErr = installedErr
	}
	checks = append(checks, setupCheck("firewall", firewallReady, firewallErr))
	var units []core.Service
	unitsErr := askAgent("services", "Agent.GetServices", &transport.Empty{}, &units)
	required := []string{}
	switch draft.Purpose {
	case "web", "web_mail":
		required = []string{"nginx", "php-fpm", "mariadb"}
	case "application":
		required = []string{"nginx"}
		if draft.Database != "" && draft.Database != "none" {
			required = append(required, draft.Database)
		}
	case "dns":
		required = []string{draft.DNSEngine}
	}
	if draft.Purpose == "web_mail" {
		required = append(required, core.SMTPServerForSeat(nil), "dovecot", "rspamd", "roundcube")
	}
	if draft.Customization != nil {
		var selectionErr error
		required, selectionErr = serverSetupResolvedComponents(draft)
		if selectionErr != nil {
			return nil, selectionErr
		}
		// A selected Node runtime is proven by its exact version, independently
		// of the distro package inventory.
		withoutNode := []string{}
		for _, id := range required {
			if id != "node" {
				withoutNode = append(withoutNode, id)
			}
		}
		required = withoutNode
		if draft.DNSMode == "local" {
			required = append(required, draft.DNSEngine)
		}
		required = append(required, serverSetupRequiredComponents...)
	}
	servicesReady := installedErr == nil && unitsErr == nil && len(required) > 0
	if draft.Customization != nil && len(draft.Customization.Components) == 0 && !(draft.DNSMode == "local" && stringIn(draft.Purpose, "dns", "custom")) {
		servicesReady = false
	}
	pkgFamily := ""
	var serviceHost core.ManagedServiceHostProfile
	if servicesReady {
		serviceHost = p.managedServiceHostProfile()
		pkgFamily = serviceHost.PackageFamily
		if pkgFamily == "" {
			unitsErr = errors.New("the server's system could not be read")
		}
	}
	installedSet := map[string]bool{}
	for _, id := range installed {
		installedSet[id] = true
	}
	for _, id := range required {
		if serverSetupAntivirusStep(draft, "service", id) {
			// It starts by itself when its first signatures are there; mail
			// works without it (server_setup_antivirus.go).
			continue
		}
		if serverSetupReplacedComponent(id) {
			// S4: setup never waits for a PHP database tool a saved draft
			// still names; whether it is installed is the owner's matter.
			continue
		}
		present := false
		for _, installedID := range installed {
			if id == installedID {
				present = true
			}
		}
		managed := core.GetManagedServiceByID(id)
		running := false
		if managed != nil {
			if managed.Kind != core.KindService {
				running = present
			}
			for _, unit := range units {
				if core.UnitBelongsTo(unit.Name, managed) && managedServiceUnitReady(id, pkgFamily, unit.Name, unit.Status) {
					running = true
				}
			}
		}
		// PHP needs an actual running pool service despite its runtime kind.
		// PHP calisan havuz servisi gerektirir.
		if id == "php-fpm" {
			running = false
			if managed != nil {
				for _, unit := range units {
					if core.UnitBelongsTo(unit.Name, managed) && managedServiceUnitReady(id, pkgFamily, unit.Name, unit.Status) {
						running = true
					}
				}
			}
		}
		if draft.Customization != nil && managed != nil {
			_, unsupported := core.ManagedServiceInstallBlockForHost(managed, serviceHost)
			if unsupported != "" || len(core.RequirementsMissing(managed, installedSet)) > 0 || core.SeatTakenBy(managed, installedSet) != "" {
				running = false
			}
			for _, helper := range managed.HelperUnits {
				helperRunning := false
				for _, unit := range units {
					if strings.TrimSuffix(unit.Name, ".service") == strings.TrimSuffix(helper, ".service") && managedServiceUnitReady(id, pkgFamily, unit.Name, unit.Status) {
						helperRunning = true
					}
				}
				running = running && helperRunning
			}
		}
		servicesReady = servicesReady && present && running
	}
	var nodeErr error
	if (draft.Customization == nil && draft.Purpose == "application") || (draft.Customization != nil && serverSetupHasComponent(draft, "node")) {
		var versions transport.NodeVersionsResponse
		nodeErr = askAgent("node", "Agent.ListNodeVersions", &transport.Empty{}, &versions)
		found := false
		for _, version := range versions.Installed {
			if strings.TrimPrefix(version, "v") == strings.TrimPrefix(draft.NodeVersion, "v") {
				found = true
			}
		}
		servicesReady = servicesReady && nodeErr == nil && found
		if draft.Customization != nil {
			_, unsupported := core.ManagedServiceInstallBlockForHost(core.GetManagedServiceByID("node"), serviceHost)
			servicesReady = servicesReady && unsupported == "" && nodeSemverRe.MatchString(draft.NodeVersion)
		}
	}
	serviceErr := installedErr
	if serviceErr == nil {
		serviceErr = unitsErr
	}
	if serviceErr == nil {
		serviceErr = nodeErr
	}
	checks = append(checks, setupCheck("services", servicesReady, serviceErr))
	if mailProfiles := serverSetupMailProfileIDs(draft); len(mailProfiles) > 0 {
		proofs, proofErr := p.latestMailProfileAttemptProofs(ctx)
		profilesReady := proofErr == nil
		for _, profileID := range mailProfiles {
			profilesReady = profilesReady && proofs[profileID].Verified
		}
		// Installation receipts may truthfully report a self-signed fallback.
		// Read the protected host certificate proof and verify the actual listeners rather
		// than treating that historical installation result as trusted mail TLS.
		mailTLSSyncMu.Lock()
		mailHost, _, snapshotErr := p.loadMailTLSSnapshotLocked(ctx, 0)
		mailTLSSyncMu.Unlock()
		var hostCertificate transport.MailHostCertificateStatusResponse
		hostErr := askAgent("mail_certificate", "Agent.MailHostCertificateStatus", &transport.MailHostCertificateStatusRequest{Domain: draft.MailHostname}, &hostCertificate)
		if hostErr == nil && hostCertificate.Error != "" {
			hostErr = errors.New("host mail certificate proof unavailable")
		}
		mailTLSReady := profilesReady && snapshotErr == nil && mailHost == draft.MailHostname && hostErr == nil && setupMailHostCertificateReady(hostCertificate, draft.MailHostname)
		var tlsErr error
		if mailTLSReady {
			tlsErr = askServerSetupCheck(ctx, "mail_submission", serverSetupListenerCheckLimit, func(ctx context.Context) error {
				return probeSetupMailTLS(ctx, "127.0.0.1:587", draft.MailHostname, true, nil)
			})
			if tlsErr == nil {
				tlsErr = askServerSetupCheck(ctx, "mail_imap", serverSetupListenerCheckLimit, func(ctx context.Context) error {
					return probeSetupMailTLS(ctx, "127.0.0.1:993", draft.MailHostname, false, nil)
				})
			}
			mailTLSReady = tlsErr == nil
		}
		mailErr := proofErr
		if mailErr == nil {
			mailErr = hostErr
		}
		if mailErr == nil {
			mailErr = snapshotErr
		}
		if mailErr == nil {
			mailErr = tlsErr
		}
		checks = append(checks, setupCheck("mail_tls", mailTLSReady, mailErr))
		var health transport.MailHealthResponse
		healthErr := askServerSetupCheck(ctx, "mail_identity", serverSetupMailHealthLimit, func(ctx context.Context) error {
			return p.callAgentContext(ctx, "Agent.MailHealth", &transport.Empty{}, &health)
		})
		if healthErr == nil && health.Error != "" {
			healthErr = errors.New("mail host health could not be read")
		}
		checks = append(checks, setupMailIdentityCheck(health, healthErr, draft.MailHostname))
		if check, applies := setupMailIPv6Check(ctx, draft.MailHostname); applies {
			checks = append(checks, check)
		}
		checks = append(checks, setupCheck("mail_delivery", health.Error == "" && health.OutboundPort25 == "open", healthErr))
	}

	// The other server's DKIM record when it receives the main domain's mail
	// (alpha.114): written here over the link; completion waits for it.
	// It applies whether or not this server runs mail for its own customers'
	// domains (alpha.114).
	if draft.PeerMail != nil && draft.DNSMode == setupDNSModeLocal && draft.DNSRole == transport.DNSPairRolePrimary && draft.InfrastructureDNS != nil {
		present, err := p.serverSetupPeerDKIMPresent(ctx, draft)
		checks = append(checks, setupCheck("peer_mail_dkim", present, err))
	}
	return checks, nil
}

// serverSetupDNSCompletionCheck is the DNS part of the final check.
func (p *Panel) serverSetupDNSCompletionCheck(ctx context.Context, draft serverSetupDraft) serverSetupCheck {
	mode, modeErr := p.setupDNSManagementMode(ctx)
	dnsReady := false
	// dnsReason: what the DNS check still waits for, typed, so the screen
	// says who acts and the next action instead of a general sentence
	// (alpha.114 lab E8, D-024).
	dnsReason := ""
	if serverSetupManualSecondaryHosting(draft) {
		dnsReady, modeErr = p.serverSetupManualSecondaryHostingReadiness(ctx, draft)
		dnsReason = setupDNSReasonBackupNotServing
	} else if serverSetupSecondaryHosting(draft) {
		dnsReady, dnsReason, modeErr = p.serverSetupSecondaryHostingReadinessReason(ctx, draft)
	} else if modeErr == nil && mode == draft.DNSMode && !(draft.Purpose == "dns" && mode != "local") {
		dnsReady, modeErr = p.setupDNSModeReadiness(ctx, mode)
		dnsReason = setupDNSReasonEngineNotReady
		if mode == setupDNSModeExisting {
			dnsReason = setupDNSReasonPublisherUnconfirmed
		} else if !dnsReady && modeErr == nil && p.activeDNSEngineStopped(ctx) != "" {
			dnsReason = setupDNSReasonEngineStopped
		}
	} else if modeErr == nil {
		dnsReason = setupDNSReasonSetupChanged
	}
	if dnsReady && mode == setupDNSModeExisting && !serverSetupSecondaryHosting(draft) {
		var connectionID string
		connectionID, modeErr = p.defaultRemoteDNSConnectionID(ctx)
		dnsReady = modeErr == nil && connectionID == draft.RemoteDNSConnectionID
		dnsReason = setupDNSReasonPublisherMissing
	}
	if dnsReady && mode == setupDNSModeLocal && serverSetupNeedsDNSPublisher(draft) && !serverSetupSecondaryHosting(draft) {
		_, dnsReady, modeErr = p.activeDNSPublisher(ctx)
		dnsReason = setupDNSPublisherReason(draft)
	}
	if dnsReady && mode == setupDNSModeLocal && !serverSetupSecondaryHosting(draft) {
		dnsReady, modeErr = p.setupDNSNameserverReadiness(ctx)
		dnsReason = setupDNSReasonNameserversNotPublic
	}
	dnsCheck := setupDNSCheck(draft, dnsReady, dnsReason, modeErr)
	if dnsCheck.Reason == setupDNSReasonEngineStopped {
		if engine := p.activeDNSEngineStopped(ctx); engine != "" {
			if dnsCheck.Vars == nil {
				dnsCheck.Vars = map[string]string{}
			}
			dnsCheck.Vars["engine"], dnsCheck.Vars["unit"] = dnsEngineDisplayName(engine), dnsEngineStartUnit(engine)
		}
	}
	if errors.Is(modeErr, errSetupDNSPeerIPv6Unverified) {
		dnsCheck.State, dnsCheck.Code, dnsCheck.Reason, dnsCheck.Vars = "action_required", "dns_peer_ipv6_unverified", "", nil
	}
	return dnsCheck
}

func setupPanelURL(domain string) string {
	return "https://" + net.JoinHostPort(domain, strconv.Itoa(panelPort()))
}

func setupFirewallReady(status transport.FirewallStatusResponse, installed []string, panelTCPPort int) bool {
	if status.Error != "" || !status.EngineAvailable || !status.Enabled || status.PersistenceState != "ready" || status.PersistenceError != "" || status.SSHDiscoveryReason != "" || len(status.SSHPorts) == 0 {
		return false
	}
	tcp, udp := map[int]bool{}, map[int]bool{}
	for _, port := range status.TCPPorts {
		tcp[port] = true
	}
	for _, port := range status.UDPPorts {
		udp[port] = true
	}
	if !tcp[panelTCPPort] || !tcp[80] {
		return false
	}
	for _, port := range status.SSHPorts {
		if !tcp[port] {
			return false
		}
	}
	for _, id := range installed {
		managed := core.GetManagedServiceByID(id)
		if managed == nil || id == core.DBManagerServiceID {
			// Slice S4: the database tool's port 1925 follows its door
			// (dbmDoorCannotUsePort), so a door that cannot listen yet
			// never holds the setup's check.
			continue
		}
		for _, port := range managed.FirewallPorts {
			if port.Proto == "udp" {
				if !udp[port.Port] {
					return false
				}
			} else if !tcp[port.Port] {
				return false
			}
		}
	}
	return true
}

func setupMailHostCertificateReady(proof transport.MailHostCertificateStatusResponse, domain string) bool {
	return proof.Error == "" && proof.Domain == domain && domain != "" && proof.Ready && proof.RenewalReady && proof.ExpiresAt.After(time.Now())
}

func setupMailHostIdentityReady(health transport.MailHealthResponse, mailHostname string) bool {
	canonical, err := hostname.CanonicalFQDN(mailHostname)
	if err != nil || canonical != mailHostname || health.Error != "" {
		return false
	}
	ip := net.ParseIP(health.ServerIP)
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() {
		return false
	}
	return health.HostnameFQDN && strings.EqualFold(strings.TrimSuffix(health.Myhostname, "."), mailHostname) && health.PTRAligned && health.FCrDNS && strings.EqualFold(strings.TrimSuffix(health.PTR, "."), mailHostname)
}

// setupMailIdentityCheck is the mail_identity check with the typed reason of a
// check that needs an action: the first unmet condition, in the order the
// readiness test reads them, and the observed values the owner acts on. The
// state and code are those of setupCheck, except that a reverse DNS lookup that
// got no answer makes the check unknown with reason reverse_dns_unknown; any
// other unknown or ready check carries no reason. Reverse DNS is set at the
// server provider, never by CelikPanel.
// Eylem isteyen mail_identity kontrolu, karsilanmayan ilk kosulu tipli neden
// olarak ve sahibin uzerinde islem yapacagi gozlenen degerlerle tasir.
func setupMailIdentityCheck(health transport.MailHealthResponse, healthErr error, mailHostname string) serverSetupCheck {
	check := setupCheck("mail_identity", setupMailHostIdentityReady(health, mailHostname), healthErr)
	if check.State == "action_required" {
		check.Reason, check.Vars = setupMailIdentityReason(health, mailHostname)
		// The Agent's public DNS lookup got no answer: the reverse DNS is not
		// known, so the check is unknown, not an action for the owner (D-025
		// invariant 2, 2026-10-10).
		// Ters DNS sorgusu yanit almadi: kontrol bilinmiyor, sahipten eylem istemez.
		if check.Reason == "reverse_dns_unknown" {
			check.State, check.Code = "unknown", "mail_identity_unavailable"
		}
		// Only the reverse DNS part is the provider's (owner decision
		// 2026-10-28): an open task, not a wait. A mail name or address
		// that is wrong still blocks.
		// forward_dns_mismatch stays blocking: the mail host's own address
		// does not reach this server, which is a wrong mail name or record.
		check.Advisory = stringIn(check.Reason, "reverse_dns_mismatch", "reverse_dns_unknown")
	}
	return check
}

// setupMailDNSLookupErrors are the error classes an Agent may report; any
// other value is said as "other".
var setupMailDNSLookupErrors = map[string]bool{
	transport.MailDNSLookupErrorTimeout: true, transport.MailDNSLookupErrorNoResolver: true,
	transport.MailDNSLookupErrorRefused: true, transport.MailDNSLookupErrorOther: true,
}

func setupMailIdentityReason(health transport.MailHealthResponse, mailHostname string) (string, map[string]string) {
	canonical, err := hostname.CanonicalFQDN(mailHostname)
	if err != nil || canonical != mailHostname {
		// The plan's mail host name is not a full host name: the owner corrects
		// the plan. The name is shown only when it is a plain DNS name.
		if setupShownDNSName(mailHostname) {
			return "mail_name_not_canonical", map[string]string{"name": mailHostname}
		}
		return "mail_name_not_canonical", nil
	}
	ip := net.ParseIP(health.ServerIP)
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() {
		if ip != nil {
			return "server_address_not_public", map[string]string{"ip": ip.String()}
		}
		return "server_address_not_public", nil
	}
	vars := map[string]string{"hostname": mailHostname, "ip": ip.String()}
	myhostname := strings.TrimSuffix(health.Myhostname, ".")
	if !health.HostnameFQDN || !strings.EqualFold(myhostname, mailHostname) {
		if setupShownDNSName(myhostname) {
			vars["current"] = strings.ToLower(myhostname)
		}
		return "mail_name_differs", vars
	}
	if health.ReverseDNSLookup == transport.MailDNSLookupFailed {
		class := health.ReverseDNSLookupError
		if !setupMailDNSLookupErrors[class] {
			class = transport.MailDNSLookupErrorOther
		}
		return "reverse_dns_unknown", map[string]string{"ip": ip.String(), "error": class}
	}
	ptr := strings.TrimSuffix(health.PTR, ".")
	if !health.PTRAligned || !strings.EqualFold(ptr, mailHostname) {
		if setupShownDNSName(ptr) {
			vars["ptr"] = strings.ToLower(ptr)
		}
		// The resolver that gave this answer, and whether the resolvers
		// disagree (additive Agent fields, 2026-10-15): while a change made at
		// the provider spreads, the page can say which resolver still has the
		// old answer. An older Agent sends neither, and the sentence stays.
		// Bu yaniti veren cozumleyici ve cozumleyicilerin uyusmadigi; eski
		// Agent ikisini de gondermez ve cumle degismez.
		if resolver := net.ParseIP(health.ReverseDNSResolver); resolver != nil && health.ReverseDNSLookup == transport.MailDNSLookupDone {
			vars["resolver"] = resolver.String()
			if health.ReverseDNSResolversDisagree {
				vars["resolvers"] = "disagree"
			}
		}
		return "reverse_dns_mismatch", vars
	}
	if !health.FCrDNS {
		return "forward_dns_mismatch", vars
	}
	return "", nil
}

// A name read from DNS or from the host is shown only when it is a plain DNS
// name; anything else is left out rather than echoed to the page.
// DNS'ten ya da makineden okunan ad yalniz duz bir DNS adiysa gosterilir.
func setupShownDNSName(name string) bool {
	if name == "" || len(name) > 253 {
		return false
	}
	for index, r := range name {
		alnum := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !alnum && !(index > 0 && index < len(name)-1 && (r == '.' || r == '-')) {
			return false
		}
	}
	return true
}

// Probes only authenticate the already-running local listener. They never log
// in, submit mail, change certificates or select an arbitrary remote target.
func probeSetupMailTLS(ctx context.Context, address, mailHostname string, submission bool, trust *tls.Config) error {
	canonical, err := hostname.CanonicalFQDN(mailHostname)
	if err != nil || canonical != mailHostname {
		return errors.New("invalid mail TLS hostname")
	}
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return errors.New("mail readiness may only probe a loopback listener")
	}
	config := &tls.Config{ServerName: mailHostname, MinVersion: tls.VersionTLS12}
	if trust != nil {
		config = trust.Clone()
		config.ServerName = mailHostname
		if config.MinVersion < tls.VersionTLS12 {
			config.MinVersion = tls.VersionTLS12
		}
	}
	if config.InsecureSkipVerify {
		return errors.New("mail readiness requires certificate verification")
	}
	probeCtx, cancel := context.WithTimeout(ctx, serverSetupListenerCheckLimit)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(probeCtx, "tcp", address)
	if err != nil {
		return err
	}
	defer conn.Close()
	deadline, _ := probeCtx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	if !submission {
		secured := tls.Client(conn, config)
		defer secured.Close()
		return secured.HandshakeContext(probeCtx)
	}
	client, err := smtp.NewClient(conn, mailHostname)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Hello("localhost"); err != nil {
		return err
	}
	if available, _ := client.Extension("STARTTLS"); !available {
		return errors.New("SMTP submission does not advertise STARTTLS")
	}
	if err := client.StartTLS(config); err != nil {
		return err
	}
	if available, _ := client.Extension("AUTH"); !available {
		return fmt.Errorf("SMTP submission does not advertise authenticated delivery after TLS")
	}
	return nil
}

// activeDNSEngineStopped returns the active DNS engine when the engine card's
// verified reading says it is installed and managed but not running; "" when
// it runs, when nothing is active, or when the reading could not be made
// (an unread state is not "stopped", D-024).
func (p *Panel) activeDNSEngineStopped(ctx context.Context) transport.DNSEngine {
	engine, _, err := p.readDNSEngineStateAndOperation(ctx)
	if err != nil || engine.ActiveEngine == "" {
		return ""
	}
	runtimes, _, hold, err := p.readDNSBackendRuntime(ctx)
	if err != nil {
		return ""
	}
	_, entries := deriveDNSEnginePresentation(engine, runtimes, nil, hold)
	for _, entry := range entries {
		if dnsEngineEntryStopped(engine.ActiveEngine, entry) {
			return entry.ID
		}
	}
	return ""
}
