package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/alicelik/celikpanel/internal/core"
	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/transport"
)

const (
	roundcubeUninstallMutationTimeout = 15 * time.Minute
	roundcubeUninstallScanTimeout     = 2 * time.Minute
	roundcubeUninstallAuditTimeout    = 5 * time.Second
	// maxConfirmedRemovals bounds the packages a removal's confirmation may
	// name; the Agent checks each against its own list for the removal.
	maxConfirmedRemovals = 8
)

// handleServiceInstall installs a managed service on demand (admin-only via
// isAdminOnlyPath). The panel installs nothing at setup; the admin adds the
// services they actually want, and the agent installs exactly the whitelisted
// packages for this host's distro.
//
// handleServiceInstall, yönetilen bir servisi talep üzerine kurar
// (isAdminOnlyPath ile yalnız admin). Panel kurulumda hiçbir şey kurmaz;
// yönetici gerçekten istediği servisleri ekler ve agent bu makinenin
// dağıtımı için whitelist'teki paketleri kurar.
func (p *Panel) runServiceInstall(
	ctx context.Context,
	req serviceInstallRequest,
	advance func(string) error,
) (serviceOperationResult, *serviceOperationFailure) {
	result := serviceOperationResult{"success": false, "installed": false}
	// alpha.140: an install (Python's venv module among them) may change
	// which AI apps can run here; their next read asks the Agent again.
	defer resetServiceAppProbeCache()
	binding, err := panelMutationBinding(ctx)
	if err != nil {
		return result, serviceInstallFailure(err)
	}
	if err := preflightWhilePanelBusy(ctx, func() error {
		return p.preflightManagedServiceInstall(ctx, req.ServiceID, req.Package)
	}); err != nil {
		return result, serviceInstallFailure(err)
	}
	// D-043: a withdrawn version or engine is not installed.
	if failure := p.withdrawnInstallFailure(ctx, req.ServiceID, req.Package, req.PHPVersion); failure != nil {
		return result, failure
	}
	mutationRequest := transport.ServiceMutationRequest{ServiceMutationBinding: binding}

	// Roundcube is not a distro package (D-004: one path on every Linux) — it
	// installs from its own verified tarball via a dedicated RPC, then the
	// loopback webmail server is (re)generated. Handled here and returned so
	// the package path below never sees it.
	// Roundcube dağıtım paketi değildir (D-004: her Linux'ta tek yol) — kendi
	// doğrulanmış tarball'ından adanmış bir RPC ile kurulur, sonra loopback
	// webmail sunucusu yeniden üretilir. Burada ele alınıp döndürülür; aşağıdaki
	// paket yolu onu hiç görmez.
	if req.ServiceID == "roundcube" {
		var rcResp transport.InstallRoundcubeResponse
		webmailRequest := transport.WebmailMutationRequest{ServiceMutationBinding: binding}
		if err := p.callAgentContext(ctx, "Agent.InstallRoundcube", &webmailRequest, &rcResp); err != nil {
			return result, serviceInstallFailure(err)
		}
		if rcResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("roundcube install: %s", rcResp.Error))
		}
		result["installed"] = rcResp.Installed
		if err := advance("configuring"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		var wmResp transport.ConfigureWebmailResponse
		if err := p.callAgentContext(ctx, "Agent.ConfigureWebmail", &webmailRequest, &wmResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("roundcube webmail configuration: %w", err))
		}
		if wmResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("roundcube webmail configuration: %s", wmResp.Error))
		}
		if !wmResp.Configured {
			return result, serviceInstallFailure(errors.New("agent did not confirm Roundcube webmail configuration"))
		}
		if !wmResp.Present {
			return result, serviceInstallFailure(errors.New("agent did not confirm that Roundcube is present in the webmail configuration"))
		}
		// S4 R1 fix round: webmail that could not get its own account is a
		// warning the result carries (the screen says who acts).
		if len(wmResp.ToolProblems) > 0 {
			result["php_tool_problems"] = wmResp.ToolProblems
		}
		// alpha.124: the PHP version the owner chose in the install window.
		// Webmail is moved to it and proved there; a move that does not
		// prove leaves it on the version it had and says so (the install
		// itself stands).
		chosen := p.bindChosenWebmailPHP(ctx, binding, req.PHPVersion, result)
		// alpha.105: webmail is proved on its PHP version right after its
		// install; a first install may try another installed version, but
		// never away from a version the owner chose.
		if !chosen {
			p.provePHPToolAfterInstall(ctx, binding, "webmail", rcResp.FirstInstall && req.PHPVersion == "", result)
		}
		if err := advance("scanning"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		services, err := p.scanManagedServices(ctx)
		if err != nil {
			return result, serviceInstallFailure(fmt.Errorf("roundcube post-install scan: %w", err))
		}
		if !verifyManagedServiceInstalled(services, req.ServiceID) {
			return result, serviceInstallFailure(errors.New("post-install scan did not find Roundcube"))
		}
		result["installed"] = true
		result["success"] = true
		// 20 Dec 2026: webmail without an address gets one by itself once
		// this operation has released the server (webmail_address_auto.go).
		p.pokeWebmailAddressAutoAfterInstall()
		return result, nil
	}

	// Package installs can take a while (apt fetches + configures); the
	// agent runs it synchronously and reports the real outcome.
	// Paket kurulumları sürebilir (apt indirir + yapılandırır); agent bunu
	// senkron çalıştırır ve gerçek sonucu bildirir.
	var resp transport.InstallServiceResponse
	if err := p.callAgentContext(ctx, "Agent.InstallService", &transport.InstallServiceRequest{
		ServiceMutationBinding: binding,
		ID:                     req.ServiceID,
		Package:                req.Package,
		PHPVersion:             req.PHPVersion,
		// Every install is checked (alpha.105 review): Components, a
		// component's own page, Server setup, mail profiles, a version added,
		// Repair and an older tab alike. The browser only says what the owner
		// confirmed; with nothing confirmed, a notable install is refused.
		CheckInstalls:        true,
		ConfirmedInstalls:    req.ConfirmedInstalls,
		AcceptedPointUpdates: req.AcceptedPointUpdates,
		LeaveHelpersOff:      req.LeaveHelpersOff,
	}, &resp); err != nil {
		// A failed attempt must leave a trace. Netdata could not be installed
		// on Debian (apt has no such package) and the audit log stayed SILENT —
		// so from the log it looked as if the operator never tried. "log yok"
		// (operator, 25 Jul) was really "failures are not logged": every entry
		// in the ledger was a success, which makes the ledger a highlight reel
		// instead of a record.
		// Başarısız deneme de iz bırakmalı. Netdata Debian'da kurulamadı
		// (apt'ta böyle paket yok) ve denetim kaydı SESSİZ kaldı — kayda
		// bakınca operatör hiç denememiş gibi görünüyordu. "log yok"
		// (operatör, 25 Tem) aslında "başarısızlıklar kaydedilmiyor" demekti:
		// defterdeki her satır bir başarıydı, bu da defteri kayıt değil
		// vitrin yapar.
		return result, serviceInstallFailure(err)
	}
	if resp.Error != "" {
		// alpha.105: a refused notable install or PHP version is said with
		// what it names; nothing was installed.
		if len(resp.Notable) > 0 {
			result["notable_installs"] = resp.Notable
		}
		if resp.ErrorCode != "" {
			result["install_refusal"] = resp.ErrorCode
		}
		failure := serviceInstallFailure(fmt.Errorf("service install: %s", resp.Error))
		if resp.ErrorCode == "INSTALL_NEEDS_CONFIRMATION" && len(resp.Notable) > 0 && failure.Detail == "" {
			failure.Detail = notableRefusalDetail(resp.Notable)
		}
		if resp.ErrorCode == "INSTALL_VENDOR_REPLACEMENT_REFUSED" && failure.Detail == "" {
			failure.Detail = vendorRefusalDetail(resp.Notable)
		}
		return result, failure
	}
	if req.ServiceID == "postgresql" && req.Package != "" {
		// A selected major is complete only when the agent confirms the exact
		// per-cluster unit it started and verified. The later catalogue scan is
		// intentionally aggregate and may also see an older running major, so it
		// cannot replace this exact-target proof.
		// Seçilen major yalnızca agent başlattığı ve doğruladığı tam cluster
		// unit'ini onayladığında tamamlanır. Sonraki katalog taraması topludur ve
		// çalışan eski bir major'ı da görebilir; bu yüzden tam hedef kanıtının
		// yerini alamaz.
		expectedUnit, ok := core.PostgreSQLClusterUnitForPackage(req.Package)
		if !ok || resp.Unit != expectedUnit {
			return result, serviceInstallFailure(fmt.Errorf(
				"agent did not confirm the selected PostgreSQL cluster unit %s", expectedUnit))
		}
	}
	result["installed"] = resp.Installed
	// An existing native cron is the owner's and was left exactly as found:
	// no package or unit changed, so there is nothing to configure, and its
	// running state is the owner's choice rather than this operation's proof.
	// Refresh the cached scan and finish (D-022).
	// Var olan yerel cron sahibinindir ve bulunduğu gibi bırakıldı: paket ya da
	// unit değişmedi; çalışma durumu bu işlemin kanıtı değil sahibin seçimidir.
	if req.ServiceID == core.NativeCronServiceID && resp.PreservedExisting {
		if err := advance("scanning"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		if _, err := p.scanManagedServices(ctx); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("post-install scan: %w", err))
		}
		result["preserved_existing"] = true
		result["success"] = true
		return result, nil
	}
	if err := advance("configuring"); err != nil {
		return result, operationAdvanceFailure(err)
	}

	// Installing the DNS server is only half the job: point it at our
	// dedicated database and push the existing zones so it answers
	// immediately.
	// DNS sunucusunu kurmak işin yarısıdır: onu bize ayrılmış veritabanına
	// yönlendir ve hemen cevap versin diye mevcut zone'ları it.
	if req.ServiceID == "pdns" {
		var dnsResp transport.SyncDNSZoneResponse
		if err := p.callAgentContext(ctx, "Agent.ConfigurePowerDNSSQLite", &mutationRequest, &dnsResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("PowerDNS configuration: %w", err))
		}
		if dnsResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("PowerDNS configuration: %s", dnsResp.Error))
		}
		if !dnsResp.Synced {
			return result, serviceInstallFailure(errors.New("agent did not confirm PowerDNS configuration"))
		}
		if err := advance("starting"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		var lifecycle transport.ServiceActionResult
		if err := p.callAgentContext(ctx, "Agent.ServiceMutationAction", &transport.ServiceMutationActionRequest{
			ServiceMutationBinding: binding,
			ServiceName:            "pdns",
			Action:                 "restart",
		}, &lifecycle); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("PowerDNS restart: %w", err))
		}
		if lifecycle.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("PowerDNS restart: %s", lifecycle.Error))
		}
		if !lifecycle.Success {
			return result, serviceInstallFailure(errors.New("agent did not confirm PowerDNS restart"))
		}
		// Zone publication is a fresh direct V2 child after this outer install
		// reaches an exact terminal success. It must not reuse the install
		// binding or run while the outer agent lease is active.
	}

	// Installing a web server is only half done until it can actually serve
	// the panel's vhosts, db-tools and webmail. Debian's nginx already
	// includes the drop-in dirs; Arch's does not (its minimal nginx.conf) —
	// so "installed" would be a lie there until the includes are wired. A web
	// server that cannot serve is not installed (operator, 24 Jul).
	// Bir web sunucusu kurmak da, panelin vhost'larını, db-araçlarını ve
	// webmail'ini fiilen sunana dek yarım kalır. Debian'ın nginx'i drop-in
	// dizinlerini zaten dahil eder; Arch'ınki (minimal nginx.conf) etmez —
	// yani include'lar bağlanana dek "kurulu" orada yalan olurdu. Sunamayan
	// bir web sunucusu kurulu değildir (operatör, 24 Tem).
	if req.ServiceID == "nginx" {
		var nrResp transport.EnsureNginxReadyResponse
		if err := p.callAgentContext(ctx, "Agent.EnsureNginxReady", &mutationRequest, &nrResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("nginx readiness configuration: %w", err))
		}
		if nrResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("nginx readiness configuration: %s", nrResp.Error))
		}
		if !nrResp.Ready {
			return result, serviceInstallFailure(errors.New("agent did not confirm nginx readiness"))
		}
	}
	// D-055 (A1a): Apache is made ready for sites in the same job (the
	// Agent's EnsureApacheReady). The D-022 boundary is the Agent's, not this
	// call's (review 1, M1): the Agent changes Apache only when this job
	// installed the package and it is in the package's own state, or when
	// CelikPanel's own earlier readiness is there (a repair); an Apache that
	// was there before is a coded refusal before any change. Every change
	// the Agent made is kept in the job's result and its audit row
	// (apache_readiness_changes). Unreachable while Apache's catalogue row is
	// closed (InstallDisabledReason).
	if req.ServiceID == "apache" {
		var arResp transport.EnsureApacheReadyResponse
		if err := p.callAgentContext(ctx, "Agent.EnsureApacheReady", &mutationRequest, &arResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("apache readiness configuration: %w", err))
		}
		// Fix round 5 (review 3A round 4, SF2): the changes are kept in the
		// job's result and audit row also when a later step failed.
		if len(arResp.Changes) > 0 {
			result["apache_readiness_changes"] = append([]string(nil), arResp.Changes...)
		}
		if arResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("apache readiness configuration: %s", arResp.Error))
		}
		if !arResp.Ready {
			return result, serviceInstallFailure(errors.New("agent did not confirm apache readiness"))
		}
	}

	// Installing the mail stack is likewise only half done until postfix and
	// dovecot are wired to the panel's virtual mailboxes.
	// Mail yığınını kurmak da, postfix ve dovecot panelin sanal posta
	// kutularına bağlanana dek yarım kalır.
	// The SMTP server is one CelikPanel manages mail for (smtp_server_seat.go).
	if core.ManagesMailFor(req.ServiceID) || req.ServiceID == "dovecot" {
		var mailResp transport.ConfigureMailStackResponse
		mailRequest := p.configureMailStackRequest(ctx, binding)
		mailErr := p.callAgentContext(ctx, "Agent.ConfigureMailStack", &mailRequest, &mailResp)
		// The mail signing state after this step (mail_signing_problem.go).
		p.recordMailSigningCall(ctx, mailResp.Signing, mailErr)
		if err := mailErr; err != nil {
			return result, serviceInstallFailure(fmt.Errorf("mail stack configuration: %w", err))
		}
		if mailResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("mail stack configuration: %s", mailResp.Error))
		}
		if !mailResp.Configured {
			return result, serviceInstallFailure(errors.New("agent did not confirm mail stack configuration"))
		}
		// Evidence: the certificate the mail service starts with below.
		if mailResp.HostCertificate != "" {
			result["host_certificate"] = mailResp.HostCertificate
		}
		// Mailbox limits are enforced as soon as mail is configured.
		p.requestMailQuotaReconcile()
		// The agent starts a unit the moment its package lands, which is BEFORE
		// this configuration ran — on Arch that first start failed (no TLS cert
		// yet) and systemd left the service in "failed", so a correct install
		// still looked broken. Configuration is done now, so start it again;
		// systemd needs the failed state cleared first.
		// Agent, paketi düşer düşmez unit'i başlatır; bu, bu yapılandırmadan
		// ÖNCEdir — Arch'ta o ilk başlatma başarısız oluyordu (henüz TLS
		// sertifikası yok) ve systemd servisi "failed"de bırakıyordu; doğru bir
		// kurulum yine de bozuk görünüyordu. Yapılandırma bitti, tekrar başlat;
		// systemd önce failed durumunun temizlenmesini ister.
		unit := req.ServiceID
		if err := advance("starting"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		var ok bool
		serviceRequest := transport.ServiceMutationServiceRequest{
			ServiceMutationBinding: binding,
			ServiceName:            unit,
		}
		if err := p.callAgentContext(ctx, "Agent.ResetFailedUnitMutation", &serviceRequest, &ok); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("reset failed mail service: %w", err))
		}
		if !ok {
			return result, serviceInstallFailure(errors.New("agent did not confirm resetting the mail service"))
		}
		ok = false
		if err := p.callAgentContext(ctx, "Agent.StartServiceMutation", &serviceRequest, &ok); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("start configured mail service: %w", err))
		}
		if !ok {
			return result, serviceInstallFailure(errors.New("agent did not confirm starting the configured mail service"))
		}
	}

	// A spam filter that is installed but not wired into Postfix is theatre:
	// the daemon runs, the row says "Running", and not one message passes
	// through it — exactly what a live check found on 24 Jul (smtpd_milters was
	// EMPTY next to a running Rspamd). Removing one is just as dangerous the
	// other way: Postfix would keep pointing at a socket that no longer
	// answers. Both directions therefore re-compose the chain. The trigger is
	// the SEAT, not a product list, so a spam filter added to the catalogue
	// tomorrow is wired without touching this file.
	// Kurulu ama Postfix'e bağlanmamış bir spam filtresi tiyatrodur: daemon
	// koşar, satır "Çalışıyor" der ve içinden tek bir ileti geçmez — 24 Tem'de
	// canlı denetimin bulduğu tam olarak budur (çalışan bir Rspamd'nin yanında
	// smtpd_milters BOŞtu). Kaldırmak da öbür yönden aynı ölçüde tehlikelidir:
	// Postfix artık cevap vermeyen bir sokete bakmayı sürdürürdü. Bu yüzden iki
	// yön de zinciri yeniden besteler. Tetikleyici ürün listesi değil KOLTUK'tur;
	// böylece yarın kataloğa eklenen bir spam filtresi bu dosyaya dokunmadan
	// bağlanır.
	// 23 Dec 2026: the antivirus's seat too (mail_virus_scan.go).
	if err := p.wireInstalledMailFilter(ctx, req.ServiceID, &mutationRequest); err != nil {
		return result, serviceInstallFailure(fmt.Errorf("mail filter wiring: %w", err))
	}

	// Installing WireGuard used to stop at the package: no server key, no
	// wg0.conf, so the unit was guaranteed to FAIL on start — the operator
	// pressed play on a fresh install and got a dead "Stopped" row (25 Jul:
	// "WireGuard VPN server çalışmıyor"). The same lesson as nginx includes
	// and Dovecot's TLS cert: install must leave the component WORKING. Setup
	// is idempotent. Peer publication deliberately runs only after this outer
	// service_install lease is durably succeeded, under its own payload-bound
	// vpn_peer_sync lease.
	// WireGuard kurulumu pakette kalıyordu: sunucu anahtarı yok, wg0.conf yok;
	// unit başlatılınca DÜŞMEYE mahkûmdu — operatör taze kurulumda oynat'a
	// bastı ve ölü bir "Durdu" satırı gördü (25 Tem: "WireGuard VPN server
	// çalışmıyor"). Ders, nginx include'ları ve Dovecot TLS sertifikasıyla
	// aynı: kurulum bileşeni ÇALIŞIR bırakmalı. Kurulum adımı değişmez etkili
	// ve defterdeki peer'ları da senkronlar; yeniden kurulum istemcileriyle
	// birlikte döner.
	if req.ServiceID == "wireguard" {
		var vpnResp transport.SetupVPNResponse
		if err := advance("starting"); err != nil {
			return result, operationAdvanceFailure(err)
		}
		if err := p.callAgentContext(ctx, "Agent.SetupVPN", &transport.SetupVPNRequest{
			ServiceMutationBinding: transport.ServiceMutationBinding{
				MutationRequestID: binding.MutationRequestID,
				MutationOwnerID:   binding.MutationOwnerID,
			},
		}, &vpnResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("WireGuard setup: %w", err))
		}
		if vpnResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("WireGuard setup: %s", vpnResp.Error))
		}
	}

	// Database web tools are files, not daemons: after (un)install the agent
	// must (re)generate the loopback nginx server that actually serves them.
	// Veritabanı web araçları daemon değil dosyadır: kur/kaldır sonrası agent,
	// onları fiilen sunan yalnız-loopback nginx sunucusunu yeniden üretmeli.
	if req.ServiceID == "phpmyadmin" || req.ServiceID == "phppgadmin" {
		var dbtResp transport.ConfigureDBToolsResponse
		if err := p.callAgentContext(ctx, "Agent.ConfigureDBTools", &mutationRequest, &dbtResp); err != nil {
			return result, serviceInstallFailure(fmt.Errorf("database tools configuration: %w", err))
		}
		if dbtResp.Error != "" {
			return result, serviceInstallFailure(fmt.Errorf("database tools configuration: %s", dbtResp.Error))
		}
		if !dbtResp.Configured {
			return result, serviceInstallFailure(errors.New("agent did not confirm database tools configuration"))
		}
		if !contains(dbtResp.Tools, req.ServiceID) {
			return result, serviceInstallFailure(fmt.Errorf("agent did not confirm %s in the database tools configuration", req.ServiceID))
		}
		// Another tool's PHP needing attention does not fail this install
		// (alpha.104): it is carried as a warning the screen names.
		// Başka bir aracın PHP sorunu bu kurulumu düşürmez; uyarı olarak taşınır.
		if len(dbtResp.ToolProblems) > 0 {
			result["php_tool_problems"] = dbtResp.ToolProblems
		}
		if dbtResp.Warning != "" {
			log.Printf("database tools configuration after installing %s: %s", req.ServiceID, dbtResp.Warning)
		}
		// A version the owner chose is kept: the proof may try others only
		// when none was chosen (alpha.124).
		p.provePHPToolAfterInstall(ctx, binding, req.ServiceID, resp.FirstInstall && req.PHPVersion == "", result)
	}

	// (Roundcube's install is handled earlier and returns before this point.)
	// (Roundcube kurulumu yukarıda ele alınır ve buraya gelmeden döner.)

	// A new service exists now; refresh the cached scan so every page keeps
	// reading from cache instead of probing.
	// Artık yeni bir servis var; önbellekteki taramayı tazele ki sayfalar
	// yoklama yapmak yerine önbellekten okumaya devam etsin.
	if err := advance("scanning"); err != nil {
		return result, operationAdvanceFailure(err)
	}
	services, err := p.scanManagedServices(ctx)
	if err != nil {
		return result, serviceInstallFailure(fmt.Errorf("post-install scan: %w", err))
	}
	// ClamAV installed before freshclam's first download (alpha.118 lab, D6):
	// installed and enabled, its daemon starts by itself when the signatures
	// are in. Not a failure; the scan shows the row as waiting until then.
	waitingFirstSignatures := req.ServiceID == "clamav" && resp.Waiting == transport.InstallWaitingFirstSignatures
	if waitingFirstSignatures && !verifyManagedServiceReady(services, req.ServiceID) {
		if !verifyManagedServiceInstalled(services, req.ServiceID) {
			return result, serviceInstallFailure(errors.New("post-install scan did not find ClamAV installed"))
		}
		result["waiting"] = transport.InstallWaitingFirstSignatures
	} else if !verifyManagedServiceReady(services, req.ServiceID) {
		return result, serviceInstallFailure(errors.New("post-install scan did not find the requested service in its required state"))
	}
	if req.ServiceID == "postgresql" && req.Package != "" {
		expectedUnit, ok := core.PostgreSQLClusterUnitForPackage(req.Package)
		if !ok {
			return result, serviceInstallFailure(fmt.Errorf("invalid PostgreSQL package %q", req.Package))
		}
		// The aggregate catalogue scan can be green because an older major is
		// still active. Re-read the agent's final unit state and require the
		// selected cluster itself; the InstallService response is not a durable
		// proof if that unit stops before the operation completes.
		//
		// Toplu katalog taraması eski bir major hâlâ çalıştığı için yeşil olabilir.
		// Agent'ın son unit durumunu yeniden oku ve seçilen cluster'ın kendisini
		// zorunlu tut; işlem bitmeden unit durursa InstallService yanıtı kalıcı
		// kanıt değildir.
		exactReady, err := p.exactServiceUnitActive(ctx, expectedUnit)
		if err != nil {
			return result, serviceInstallFailure(fmt.Errorf("verify selected PostgreSQL cluster unit %s: %w", expectedUnit, err))
		}
		if !exactReady {
			return result, serviceInstallFailure(fmt.Errorf(
				"post-install scan did not find selected PostgreSQL cluster unit %s active", expectedUnit))
		}
	}
	result["installed"] = true
	// Slice S3: the database tool's door binds now instead of at its timer's
	// next beat; the operation waits, bounded, until the door has settled so
	// that its own firewall sync reads a known door (dbmanager_turning.go).
	if req.ServiceID == core.DBManagerServiceID {
		p.dbmAfterTurnOn(ctx)
	}

	result["success"] = true
	return result, nil
}

func (p *Panel) exactServiceUnitActive(ctx context.Context, expectedUnit string) (bool, error) {
	var services []core.Service
	if err := p.callAgentContext(ctx, "Agent.GetServices", &transport.Empty{}, &services); err != nil {
		return false, err
	}
	expectedUnit = strings.TrimSuffix(strings.TrimSpace(expectedUnit), ".service")
	for _, service := range services {
		unit := strings.TrimSuffix(strings.TrimSpace(service.Name), ".service")
		if unit == expectedUnit && strings.HasPrefix(strings.ToLower(strings.TrimSpace(service.Status)), "active") {
			return true, nil
		}
	}
	return false, nil
}

// handleServiceCandidate returns the version apt would install for a service
// (admin-only), so the install modal can show "what will land" honestly.
// handleServiceCandidate, apt'ın bir servis için kuracağı sürümü döndürür
// (yalnız admin); kurulum modalı "ne inecek"i dürüstçe gösterebilsin diye.
func (p *Panel) handleServiceCandidate(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	id := r.URL.Query().Get("id")
	if id == "" {
		writeClientError(w, http.StatusBadRequest, "id is required")
		return
	}
	var version string
	if err := p.callAgentContext(
		r.Context(),
		"Agent.ServiceCandidateVersion",
		&transport.InstallServiceRequest{ID: id},
		&version,
	); err != nil {
		writeServerError(w, err)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"version": version})
}

// handleServiceUninstall removes a managed service on demand (admin-only via
// isAdminOnlyPath) — the mirror of install, for shrinking the attack surface.
// Every installed service is exploitable code; taking one back off is a
// first-class action, not a manual SSH chore.
// handleServiceUninstall, yönetilen bir servisi talep üzerine kaldırır
// (isAdminOnlyPath ile yalnız admin) — kurulumun aynası, saldırı yüzeyini
// küçültmek için.
func (p *Panel) handleServiceUninstall(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ServiceID string `json:"service_id"`
		// Package: remove ONE version of a runtime (php8.3-fpm) instead of
		// the whole component — the drawer's per-version Kaldır (B3d).
		// Package: bileşenin bütünü yerine bir runtime'ın TEK sürümünü
		// kaldır (php8.3-fpm) — çekmecenin sürüm başına Kaldır'ı (B3d).
		Package string `json:"package,omitempty"`
		// MoveToolsTo (alpha.104): before one PHP-FPM version is removed,
		// move the PHP tools running on it (webmail, phpMyAdmin,
		// phpPgAdmin) to this installed version, each move verified; the
		// version is removed only when every move succeeded.
		// MoveToolsTo: sürüm kaldırılmadan önce araçlar bu sürüme taşınır.
		MoveToolsTo string `json:"move_tools_to,omitempty"`
		// RemoveTogether (alpha.123, D-045): the leaf components (and
		// settings) the plan removes together, as the owner confirmed them.
		// It must equal the plan's list; the removal then runs on the server
		// as one durable operation (RequestID names it).
		RemoveTogether []string `json:"remove_together,omitempty"`
		RequestID      string   `json:"request_id,omitempty"`
		// ConfirmedRemovals (the ruling on the first setup's removal of
		// Exim, 19 December 2026): the packages the owner confirmed to go
		// with the removal, as the removal preview named them. Passed to
		// the Agent unchanged; the Agent alone decides what it may take.
		// ConfirmedRemovals: Agent'a olduğu gibi geçer; kararı Agent verir.
		ConfirmedRemovals []string `json:"confirmed_removals,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.ServiceID == "" {
		writeClientError(w, http.StatusBadRequest, "service_id is required")
		return
	}
	if len(req.ConfirmedRemovals) > maxConfirmedRemovals {
		writeClientError(w, http.StatusBadRequest, "confirmed_removals names too many packages")
		return
	}
	req.MoveToolsTo = strings.TrimSpace(req.MoveToolsTo)
	if req.MoveToolsTo != "" && (req.ServiceID != "php-fpm" || req.Package == "" || !phpToolVersionPattern.MatchString(req.MoveToolsTo)) {
		writeClientError(w, http.StatusBadRequest, "move_tools_to applies to removing one PHP-FPM version and names an installed version")
		return
	}
	if !requireAdministratorForComponent(w, r, req.ServiceID) {
		return
	}
	if managedDNSEngineServiceID(req.ServiceID) {
		writeDNSEngineWorkflowRequired(w)
		return
	}
	if req.ServiceID == core.NativeCronServiceID {
		writeNativeCronRemovalRefused(w)
		return
	}
	// The steps a progress window follows (operation_steps.go; the first
	// setup's removal of Exim reads them, D-055's amendment of 19 December
	// 2026): the checks before anything changes, the removal itself, then
	// what follows it. Reported only under a request identity.
	// İlerleme penceresinin izlediği adımlar.
	reportOperationStep(r.Context(), "check")
	release, busy := p.beginServiceMutation(w, r)
	if busy {
		return
	}
	releaseInHandler := true
	defer func() {
		if releaseInHandler {
			release()
		}
	}()

	// Deletion protection (B3d): nothing is removed while something the
	// panel knows about depends on it. The refusal names WHO blocks (D-014)
	// — an admin must see what a click would break before deciding.
	// Silme koruması (B3d): panelin bildiği bir şey ona muhtaçken hiçbir şey
	// kaldırılmaz. Ret, KİMİN engellediğini adlandırır (D-014) — admin,
	// tıklamanın neyi kıracağını görmeden karar vermemeli.
	removedVersion := ""
	if req.Package != "" {
		version := versionFromPackage(core.GetManagedServiceByID(req.ServiceID), req.Package)
		if version == "" {
			writeClientError(w, http.StatusBadRequest, "package does not name a removable version of this service")
			return
		}
		removedVersion = version
	}
	// alpha.123 (D-045): one question, "what requires the thing being
	// removed?", answered by the dependency map and the Panel's records from
	// the stored component record (the one the removal window read; a fresh
	// scan only when there is none). Blockers refuse with every name; leaf
	// components nobody else uses go together, on the server.
	// Tek soru: kaldırılanı ne gerektiriyor? Engeller reddeder; yapraklar
	// sunucuda birlikte gider.
	installedNow := map[string]bool{}
	if removedVersion == "" && core.MayBeRequired(req.ServiceID) {
		installedNow = p.cachedInstalledSet(r.Context())
	}
	if installedNow == nil {
		services, err := p.scanManagedServices(r.Context())
		if err != nil {
			writeServerError(w, fmt.Errorf("read components before removal: %w", err))
			return
		}
		installedNow = map[string]bool{}
		for _, service := range services {
			if service.Installed() {
				installedNow[service.ID] = true
			}
		}
	}
	plan, err := computeRemovalPlan(r.Context(), p.db.GetDB(), core.GetManagedServiceByID(req.ServiceID), removedVersion, installedNow, p.removalHostFacts(r.Context(), req.ServiceID))
	if err != nil {
		writeServerError(w, err)
		return
	}
	if len(plan.Blockers) > 0 {
		lines := plan.BlockerLines()
		if removedVersion != "" {
			writeRemovalPlanRefusal(w, errCodeRuntimeInUse,
				fmt.Sprintf("%d thing(s) use version %s — move or remove them first.", len(lines), removedVersion), plan)
			return
		}
		writeRemovalPlanRefusal(w, errCodeServiceHasDependents,
			fmt.Sprintf("%d thing(s) on this server require %s — move or remove them first.", len(lines), req.ServiceID), plan)
		return
	}
	if len(plan.Together) > 0 || len(req.RemoveTogether) > 0 {
		if removedVersion != "" || !sameTogether(plan, req.RemoveTogether) {
			together := []string{}
			for _, item := range plan.Together {
				if strings.HasPrefix(item, "setting:") {
					together = append(together, item)
				} else {
					together = append(together, componentDisplayName(item))
				}
			}
			writeCodedErrorDetails(w, http.StatusConflict, errCodeRemovalNeedsTogether,
				"These are removed together with it, because nothing else uses them and they cannot work without it; confirm them to remove.", "", together)
			return
		}
		if p.startRemoveTogether(w, r, req.ServiceID, strings.TrimSpace(req.RequestID), plan, release) {
			releaseInHandler = false
		}
		return
	}

	if req.ServiceID != "roundcube" {
		stepPlan := []string{"check"}
		if req.MoveToolsTo != "" {
			stepPlan = append(stepPlan, "move_tools")
		}
		stepPlan = append(stepPlan, "remove")
		if uninstallRewiresMailFilters(core.GetManagedServiceByID(req.ServiceID)) {
			stepPlan = append(stepPlan, "mail_filter")
		}
		if uninstallReconfiguresDatabaseTools(req.ServiceID) {
			stepPlan = append(stepPlan, "database_tools")
		}
		reportOperationPlan(r.Context(), append(stepPlan, "firewall", "refresh")...)
	}
	// Move the PHP tools off the version first, each move verified; nothing
	// is removed unless every move succeeded (alpha.104, C).
	// Önce PHP araçlarını sürümden taşı; her taşıma doğrulanır.
	var movedTools []string
	if req.MoveToolsTo != "" {
		if req.MoveToolsTo == removedVersion {
			writeClientError(w, http.StatusBadRequest, "move_tools_to must name another PHP version")
			return
		}
		// Before any tool moves, the package manager must already accept the
		// removal with nothing else to take (alpha.104 review): otherwise the
		// tools would move and the version would then not be removed.
		// Hiçbir araç taşınmadan önce paket yöneticisi kaldırmayı kabul etmeli.
		preview, previewErr := removalPackagePreview(p, r.Context(), transport.ServiceRemovalPreviewRequest{ID: req.ServiceID, Package: req.Package})
		if previewErr != nil || preview.State != "checked" {
			reason := preview.State
			if previewErr != nil {
				reason = previewErr.Error()
			}
			p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason("removal check before moving PHP tools: "+reason), "service", 0)
			if repair := hostcmd.ReadPackageRepair(preview.Error); previewErr == nil && repair.Needed() {
				writeServiceUninstallRefused(w, repair)
				return
			}
			code, message := removalCheckRefusal(preview.State, removedVersion)
			if previewErr != nil {
				code, message = removalCheckRefusal("", removedVersion)
			}
			writeCodedError(w, http.StatusConflict, code, message, "")
			return
		}
		if len(preview.Collateral) > 0 {
			// What it would install is said as an install (the fix of 19
			// December 2026), never as a package it would remove.
			details, installs := make([]string, 0, len(preview.Collateral)), []string{}
			for _, item := range preview.Collateral {
				details = append(details, item.Package)
				if item.Reason == "would_install" {
					installs = append(installs, item.Package)
				}
			}
			if len(installs) > 0 {
				p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason("would install packages; no tool moved"), "service", 0)
				writeCodedErrorDetails(w, http.StatusConflict, errCodeRemovalWouldInstall,
					"Removing this version would make the package manager install packages, and a removal never installs anything, so no tool was moved and nothing was removed.", "", installs)
				return
			}
			p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason("would also remove packages; no tool moved"), "service", 0)
			writeCodedErrorDetails(w, http.StatusConflict, errCodeRemovalWouldRemoveOthers,
				"Removing this version would also remove packages it does not name, so no tool was moved and nothing was removed.", "", details)
			return
		}
		reportOperationStep(r.Context(), "move_tools")
		moved, failure, err := p.movePHPToolsBeforeVersionRemoval(r.Context(), removedVersion, req.MoveToolsTo)
		if err != nil {
			writeAgentError(w, err, "move PHP tools")
			return
		}
		if failure != nil {
			if len(moved) > 0 || failure.MutationApplied {
				if _, scanErr := p.scanManagedServices(r.Context()); scanErr != nil {
					log.Printf("rescan after PHP tool moves: %v", scanErr)
				}
			}
			p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason("moving PHP tools: "+failure.Error), "service", 0)
			w.WriteHeader(http.StatusConflict)
			json.NewEncoder(w).Encode(failure)
			return
		}
		movedTools = moved
		if len(moved) > 0 {
			p.auditDetailed(r, "service.php_tool_bind:"+strings.Join(moved, ",")+":"+removedVersion+"->"+req.MoveToolsTo, "service", 0, map[string]any{
				"tools": moved, "from": removedVersion, "to": req.MoveToolsTo, "reason": "move before removal",
			})
		}
	}

	// Roundcube removal is its own RPC (it was never a distro package): delete
	// the tarball tree, then regenerate the loopback webmail server (which,
	// finding nothing, removes its config). Handled and returned here.
	// Roundcube kaldırma kendi RPC'sidir (hiç dağıtım paketi olmadı): tarball
	// ağacını sil, sonra loopback webmail sunucusunu yeniden üret (hiçbir şey
	// bulamayınca config'ini kaldırır). Burada ele alınıp döndürülür.
	if req.ServiceID == "roundcube" {
		var rmResp transport.RemoveRoundcubeResponse
		var wmResp transport.ConfigureWebmailResponse
		var mutationWorkErr error
		mutationApplied := false
		configureAttempted := false

		// A browser going away must not strand the host half-mutated. The durable
		// lease, both idempotent host steps and lease finalization therefore run
		// under their own hard deadline while retaining caller values for
		// attribution.
		mutationCtx, cancelMutation := context.WithTimeout(
			context.WithoutCancel(r.Context()),
			roundcubeUninstallMutationTimeout,
		)
		mutationErr := p.withStandaloneAgentMutation(mutationCtx, "service_uninstall", "roundcube", "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.WebmailMutationRequest{ServiceMutationBinding: binding}
			var removeCallErr error
			for attempt := 0; attempt < 2; attempt++ {
				rmResp = transport.RemoveRoundcubeResponse{}
				removeCallErr = p.callAgentContext(callCtx, "Agent.RemoveRoundcube", &request, &rmResp)
				if removeCallErr == nil {
					break
				}
			}

			var workErrors []error
			if removeCallErr != nil {
				workErrors = append(workErrors, fmt.Errorf("remove Roundcube after retry: %w", removeCallErr))
			} else {
				mutationApplied = rmResp.MutationApplied
				if rmResp.Error != "" {
					workErrors = append(workErrors, fmt.Errorf("remove Roundcube: %s", rmResp.Error))
				}
				if !rmResp.Removed {
					workErrors = append(workErrors, errors.New("agent did not confirm Roundcube removal"))
				}
			}

			// A lost Remove response is ambiguous, and an applied Remove may carry a
			// post-mutation error. Configure is idempotent and serialized by the
			// same agent step lock, so it is the safe reconciliation in both cases.
			if removeCallErr != nil || rmResp.Removed || rmResp.MutationApplied {
				configureAttempted = true
				var configureCallErr error
				for attempt := 0; attempt < 2; attempt++ {
					wmResp = transport.ConfigureWebmailResponse{}
					configureCallErr = p.callAgentContext(callCtx, "Agent.ConfigureWebmail", &request, &wmResp)
					if configureCallErr == nil {
						break
					}
				}
				if configureCallErr != nil {
					workErrors = append(workErrors, fmt.Errorf("clean up Roundcube webmail configuration after retry: %w", configureCallErr))
				} else {
					if wmResp.Error != "" {
						workErrors = append(workErrors, fmt.Errorf("clean up Roundcube webmail configuration: %s", wmResp.Error))
					}
					if !wmResp.Configured {
						workErrors = append(workErrors, errors.New("agent did not confirm Roundcube webmail cleanup"))
					}
					if wmResp.Present {
						workErrors = append(workErrors, errors.New("agent still reports Roundcube present after webmail cleanup"))
					}
				}
			}

			mutationWorkErr = errors.Join(workErrors...)
			return mutationWorkErr
		})
		cancelMutation()

		// The final host observation and every audit write get new detached,
		// bounded contexts. Clone retains the authenticated caller and request
		// metadata even when the original HTTP context has been canceled.
		auditDetached := func(action string) {
			auditCtx, cancelAudit := context.WithTimeout(
				context.WithoutCancel(r.Context()),
				roundcubeUninstallAuditTimeout,
			)
			defer cancelAudit()
			p.audit(r.Clone(auditCtx), action, "service", 0)
		}
		scanCtx, cancelScan := context.WithTimeout(
			context.WithoutCancel(r.Context()),
			roundcubeUninstallScanTimeout,
		)
		services, scanErr := p.scanManagedServices(scanCtx)
		cancelScan()

		cleanMutation := mutationErr == nil && mutationWorkErr == nil &&
			rmResp.Removed && rmResp.Error == "" &&
			configureAttempted && wmResp.Configured && !wmResp.Present && wmResp.Error == ""
		failureErr := mutationErr
		if failureErr == nil {
			failureErr = mutationWorkErr
		} else if mutationWorkErr != nil && !errors.Is(failureErr, mutationWorkErr) {
			failureErr = errors.Join(mutationWorkErr, failureErr)
		}

		if scanErr != nil {
			log.Printf("rescan after roundcube uninstall: %v", scanErr)
			if cleanMutation {
				auditDetached("service.uninstall:roundcube")
			} else {
				reason := failureErr
				if reason == nil {
					reason = errors.New("Roundcube removal outcome is uncertain")
				}
				auditDetached("service.uninstall.partial:roundcube — " + auditReason(reason.Error()))
			}
			auditDetached("service.uninstall.refresh.failed:roundcube — " + auditReason(scanErr.Error()))
			writeRoundcubeStateRefreshFailed(w, mutationApplied)
			return
		}

		// The fresh scan is authoritative. Even a positive RPC acknowledgement
		// cannot be reported as applied when the host still exposes Roundcube.
		if verifyManagedServiceInstalled(services, "roundcube") {
			installedErr := errors.New("fresh service scan still reports Roundcube installed")
			if failureErr != nil {
				installedErr = errors.Join(failureErr, installedErr)
			}
			auditDetached("service.uninstall.failed:roundcube — " + auditReason(installedErr.Error()))
			writeAgentError(w, installedErr, "roundcube remains installed after removal attempt")
			return
		}
		// alpha.110: Roundcube is gone, and its own addresses went with it
		// (ConfigureWebmail); the panel forgets the address.
		if err := p.clearWebmailAddress(context.WithoutCancel(r.Context())); err != nil {
			log.Printf("forget webmail address after roundcube uninstall: %v", err)
		}

		if !cleanMutation {
			if failureErr == nil {
				failureErr = errors.New("Roundcube removal could not be fully confirmed")
			}
			log.Printf("roundcube uninstall partial: %v", failureErr)
			auditDetached("service.uninstall.partial:roundcube — " + auditReason(failureErr.Error()))
			writeWebmailUninstallPartial(w, mutationApplied)
			return
		}

		p.withdrawAfterRemoval(context.WithoutCancel(r.Context()), "roundcube", "")
		auditDetached("service.uninstall:roundcube")
		json.NewEncoder(w).Encode(map[string]any{"removed": rmResp.Removed, "success": true})
		return
	}

	// However it ends, the outgoing mail limits are read again when their
	// program was the one to go.
	defer p.outgoingLimiterChanged(req.ServiceID)
	reportOperationStep(r.Context(), "remove")
	var resp transport.UninstallServiceResponse
	err = p.withStandaloneAgentMutation(r.Context(), "service_uninstall", req.ServiceID, req.Package, func(callCtx context.Context, binding agentMutationBinding) error {
		request := transport.InstallServiceRequest{
			ServiceMutationBinding: binding,
			ID:                     req.ServiceID,
			Package:                req.Package,
			ConfirmedRemovals:      append([]string(nil), req.ConfirmedRemovals...),
		}
		// A database tool's windows close with the door's own page from here,
		// inside the admitted mutation, while the Agent removes it (slice C1,
		// dbtool_removal.go).
		if err := p.dbToolRemovalCall(callCtx, req.ServiceID, req.Package, &resp, func(ctx context.Context, answer *transport.UninstallServiceResponse) error {
			return p.callAgentContext(ctx, "Agent.UninstallService", &request, answer)
		}); err != nil {
			return err
		}
		if resp.Error != "" && !resp.MutationApplied {
			return errors.New(resp.Error)
		}
		return nil
	})
	if err != nil && resp.Error == "" {
		p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(err.Error()), "service", 0)
		if len(movedTools) > 0 {
			p.rescanAfterMoves(r.Context())
			writeRefusalAfterMoves(w, http.StatusBadGateway, errCodeRemovalUnknownAfterMoves,
				"The tools were moved, but the removal's answer did not arrive, so whether the version was removed is not known. Read the PHP-FPM versions again.", nil, movedTools, req.MoveToolsTo, hostcmd.PackageRepair{})
			return
		}
		writeAgentError(w, err, "service uninstall")
		return
	}
	if resp.Error != "" && !resp.MutationApplied {
		p.audit(r, "service.uninstall.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(resp.Error), "service", 0)
		// Slice S3 fix round 1 (decision 9): the tool's refusal carries its state.
		if dbmWriteRemovalRefusal(w, req.ServiceID, req.Package, resp.ErrorCode, resp.Error) {
			return
		}
		code, details, ok := uninstallRefusalCode(resp)
		var repair hostcmd.PackageRepair
		if !ok || code == errCodeRemovalSimulationFailed {
			repair = hostcmd.ReadPackageRepair(resp.Error)
		}
		if repair.Needed() && len(movedTools) == 0 {
			writeServiceUninstallRefused(w, repair)
			return
		}
		if len(movedTools) > 0 {
			if !ok {
				code = "REMOVAL_REFUSED"
			}
			p.rescanAfterMoves(r.Context())
			writeRefusalAfterMoves(w, http.StatusConflict, code, resp.Error, details, movedTools, req.MoveToolsTo, repair)
			return
		}
		if ok {
			writeCodedErrorDetails(w, http.StatusConflict, code, resp.Error, "", details)
			return
		}
		writeClientError(w, http.StatusConflict, resp.Error)
		return
	}
	packageRemovalPartial := resp.Error != "" && resp.MutationApplied
	// The package mutation itself succeeded. Follow-up wiring, firewall and
	// scan failures are separate outcomes and must not hide this audit entry.
	// Paket değişikliğinin kendisi başarılı oldu. Sonraki bağlantı, güvenlik
	// duvarı ve tarama hataları bu denetim kaydını gizlememelidir.
	// alpha.107 (D-038 §16): what was removed, and the tools moved first.
	removalDetails := map[string]any{"component": req.ServiceID}
	if req.Package != "" {
		removalDetails["package"] = req.Package
	}
	if len(movedTools) > 0 {
		removalDetails["moved_tools"] = movedTools
		removalDetails["moved_to"] = req.MoveToolsTo
	}
	// The packages that went with it on the owner's confirmation, as the
	// Agent answered (bsd-mailx with Exim).
	if len(resp.RemovedWithConfirmation) > 0 {
		removalDetails["removed_with_confirmation"] = resp.RemovedWithConfirmation
	}
	// Every package the removal took, as the Agent answered (E1 fix round 2).
	if len(resp.RemovedPackages) > 0 {
		removalDetails["removed_packages"] = resp.RemovedPackages
	}
	for key, value := range versionSupportDetails(req.ServiceID, req.Package) {
		if key == "version" || key == "support" {
			removalDetails[key] = value
		}
	}
	// alpha.123 (D-045): the removed component's or version's offerings are
	// withdrawn from plans, reseller narrowings and custom sets.
	if withdrawn := p.withdrawAfterRemoval(r.Context(), req.ServiceID, removedVersion); withdrawn > 0 {
		removalDetails["offerings_withdrawn"] = withdrawn
	}
	if packageRemovalPartial {
		p.auditDetailed(r, "service.uninstall.partial:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(resp.Error), "service", 0, removalDetails)
	} else {
		p.auditDetailed(r, "service.uninstall:"+req.ServiceID+pkgSuffix(req.Package), "service", 0, removalDetails)
	}
	// A spam filter that is installed but not wired into Postfix is theatre:
	// the daemon runs, the row says "Running", and not one message passes
	// through it — exactly what a live check found on 24 Jul (smtpd_milters was
	// EMPTY next to a running Rspamd). Removing one is just as dangerous the
	// other way: Postfix would keep pointing at a socket that no longer
	// answers. Both directions therefore re-compose the chain. The trigger is
	// the SEAT, not a product list, so a spam filter added to the catalogue
	// tomorrow is wired without touching this file.
	// Kurulu ama Postfix'e bağlanmamış bir spam filtresi tiyatrodur: daemon
	// koşar, satır "Çalışıyor" der ve içinden tek bir ileti geçmez — 24 Tem'de
	// canlı denetimin bulduğu tam olarak budur (çalışan bir Rspamd'nin yanında
	// smtpd_milters BOŞtu). Kaldırmak da öbür yönden aynı ölçüde tehlikelidir:
	// Postfix artık cevap vermeyen bir sokete bakmayı sürdürürdü. Bu yüzden iki
	// yön de zinciri yeniden besteler. Tetikleyici ürün listesi değil KOLTUK'tur;
	// böylece yarın kataloğa eklenen bir spam filtresi bu dosyaya dokunmadan
	// bağlanır.
	var mailFilterSyncErr error
	if svc := core.GetManagedServiceByID(req.ServiceID); uninstallRewiresMailFilters(svc) {
		reportOperationStep(r.Context(), "mail_filter")
		var wireResp transport.WireMailFiltersResponse
		err := p.withStandaloneAgentMutation(r.Context(), "mail_filter_wire", req.ServiceID, "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.ServiceMutationRequest{ServiceMutationBinding: binding}
			wireErr := p.callAgentContext(callCtx, "Agent.WireMailFilters", &request, &wireResp)
			p.recordMailSigningCall(callCtx, wireResp.Signing, wireErr)
			if err := wireErr; err != nil {
				return err
			}
			if wireResp.Error != "" {
				return errors.New(wireResp.Error)
			}
			return nil
		})
		if err != nil {
			mailFilterSyncErr = err
			log.Printf("milter wiring after %s %s: %v", "uninstall", req.ServiceID, err)
		} else if wireResp.Error != "" {
			mailFilterSyncErr = errors.New(wireResp.Error)
			log.Printf("milter wiring after %s %s: %s", "uninstall", req.ServiceID, wireResp.Error)
		} else {
			log.Printf("milter chain now: %q", wireResp.Detail)
		}
	}

	if uninstallReconfiguresDatabaseTools(req.ServiceID) {
		reportOperationStep(r.Context(), "database_tools")
		var dbtResp transport.ConfigureDBToolsResponse
		err := p.withStandaloneAgentMutation(r.Context(), "dbtools_configure", req.ServiceID, "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.ServiceMutationRequest{ServiceMutationBinding: binding}
			if err := p.callAgentContext(callCtx, "Agent.ConfigureDBTools", &request, &dbtResp); err != nil {
				return err
			}
			if dbtResp.Error != "" {
				return errors.New(dbtResp.Error)
			}
			return nil
		})
		if err != nil || dbtResp.Error != "" {
			log.Printf("db tools configure after uninstall: %v %s", err, dbtResp.Error)
		}
	}
	// Slice S3: the door reads the tool's state at once after its removal.
	if req.ServiceID == core.DBManagerServiceID && req.Package == "" {
		p.dbmAfterTurnOff()
	}
	// Removed service's ports should close; re-sync the firewall.
	// Kaldırılan servisin portları kapanmalı; güvenlik duvarını yeniden senkronla.
	reportOperationStep(r.Context(), "firewall")
	firewallErr := p.syncFirewallLocked(r.Context())
	reportOperationStep(r.Context(), "refresh")
	// Refresh the scan cache so the page tells the truth immediately — the
	// install path always did this; uninstall silently skipped it and the
	// removed service kept its old row until someone pressed Scan.
	// Tarama önbelleğini tazele ki sayfa hemen doğruyu söylesin — kurulum
	// yolu bunu hep yapıyordu; kaldırma sessizce atlıyordu ve kaldırılan
	// servis biri Tara'ya basana dek eski satırıyla kalıyordu.
	if _, err := p.scanManagedServices(r.Context()); err != nil {
		log.Printf("rescan after uninstall: %v", err)
		if firewallErr != nil {
			p.audit(r, "service.uninstall.partial:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(firewallErr.Error()), "service", 0)
		}
		p.audit(r, "service.uninstall.refresh.failed:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(err.Error()), "service", 0)
		writeServiceStateRefreshFailed(w)
		return
	}
	if packageRemovalPartial {
		if mailFilterSyncErr != nil {
			p.audit(r, "service.uninstall.mail-filter.failed:"+req.ServiceID+" — "+auditReason(mailFilterSyncErr.Error()), "service", 0)
		}
		if firewallErr != nil {
			p.audit(r, "service.uninstall.firewall.failed:"+req.ServiceID+" — "+auditReason(firewallErr.Error()), "service", 0)
		}
		writeServiceUninstallPartial(w, hostcmd.ReadPackageRepair(resp.Error))
		return
	}
	if mailFilterSyncErr != nil {
		p.audit(r, "service.uninstall.mail-filter.failed:"+req.ServiceID+" — "+auditReason(mailFilterSyncErr.Error()), "service", 0)
		if firewallErr != nil {
			p.audit(r, "service.uninstall.firewall.failed:"+req.ServiceID+" — "+auditReason(firewallErr.Error()), "service", 0)
		}
		writeServiceMailFilterSyncFailed(w)
		return
	}
	if firewallErr != nil {
		log.Printf("service removed but firewall synchronization failed: %v", firewallErr)
		p.audit(r, "service.uninstall.partial:"+req.ServiceID+pkgSuffix(req.Package)+" — "+auditReason(firewallErr.Error()), "service", 0)
		writeServiceFirewallSyncFailed(w)
		return
	}
	answer := map[string]any{"removed": resp.Removed, "detail": resp.Detail, "success": true}
	// alpha.130 lab: the owner's own files next to a purged package that
	// were kept (left in place, or put back after the purge deleted them).
	if len(resp.OwnerFilesKept) > 0 {
		answer["owner_files_kept"] = resp.OwnerFilesKept
	}
	if len(resp.OwnerFilesCopied) > 0 {
		answer["owner_files_copied"] = resp.OwnerFilesCopied
		answer["owner_files_copy_dir"] = resp.OwnerFilesCopyDir
	}
	if len(resp.RemovedWithConfirmation) > 0 {
		answer["removed_with_confirmation"] = resp.RemovedWithConfirmation
	}
	if len(resp.RemovedPackages) > 0 {
		answer["removed_packages"] = resp.RemovedPackages
	}
	if len(movedTools) > 0 {
		answer["moved"] = movedTools
		answer["moved_to"] = req.MoveToolsTo
	}
	json.NewEncoder(w).Encode(answer)
}

// removalCheckRefusal says truthfully why no tool was moved when the
// package manager's check did not accept the removal (alpha.104 review):
// busy (try again shortly), the version not installed (nothing to remove),
// a removal it cannot check here (move the tools yourself first), or no
// answer (try again; the server administrator checks the package manager).
func removalCheckRefusal(state, version string) (string, string) {
	switch state {
	case "busy":
		return errCodeRemovalCheckUnavailable, "Another package operation is running, so the package manager could not be asked now what removing this version takes; no tool was moved and nothing was removed. Try again in a moment."
	case "not_installed":
		return errCodeRemovalVersionNotInstalled, fmt.Sprintf("PHP %s is not installed any more, so there is nothing to remove and no tool was moved. Read the versions again.", version)
	case "unsupported":
		return errCodeRemovalCheckUnsupported, "This removal cannot be checked by the package manager on this server, so no tool was moved and nothing was removed. Move the tools in each tool's Manage window first, then remove the version."
	}
	return errCodeRemovalCheckFailed, "The package manager's answer about this removal could not be read, so no tool was moved and nothing was removed. Try again; if it keeps failing, the server administrator runs the package manager's own consistency check on the server."
}

// writeRefusalAfterMoves answers a version removal that did not happen after
// the PHP tools were moved: the moved tools (verified on their new version)
// travel with the refusal, so the screen says both (alpha.104 review).
// Araçlar taşındıktan sonra gerçekleşmeyen kaldırma: taşınanlar retle gelir.
func writeRefusalAfterMoves(w http.ResponseWriter, status int, code, message string, details, moved []string, movedTo string, repair hostcmd.PackageRepair) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := map[string]any{"error": message, "code": code, "moved": moved, "moved_to": movedTo}
	if len(details) > 0 {
		body["details"] = details
	}
	if repair.Needed() {
		body["reason"], body["vars"] = repair.Reason(), packageRepairVars(repair)
	}
	json.NewEncoder(w).Encode(body)
}

func (p *Panel) rescanAfterMoves(ctx context.Context) {
	if _, err := p.scanManagedServices(ctx); err != nil {
		log.Printf("rescan after PHP tool moves: %v", err)
	}
}

// uninstallRefusalCode carries the Agent's typed removal refusal (alpha.104)
// to the browser with its evidence: the packages the removal would also take,
// or the tools running on the PHP being removed.
// uninstallRefusalCode, Agent'ın türlü kaldırma reddini kanıtıyla taşır.
func uninstallRefusalCode(resp transport.UninstallServiceResponse) (string, []string, bool) {
	switch resp.ErrorCode {
	case errCodeRemovalWouldRemoveOthers:
		details := make([]string, 0, len(resp.Collateral))
		for _, item := range resp.Collateral {
			details = append(details, item.Package)
		}
		return resp.ErrorCode, details, true
	case errCodeRemovalWouldInstall:
		// What it would install (the fix of 19 December 2026); the dialog,
		// read again, says for which installed packages.
		details := make([]string, 0, len(resp.Collateral))
		for _, item := range resp.Collateral {
			if item.Reason == "would_install" {
				details = append(details, item.Package)
			}
		}
		return resp.ErrorCode, details, true
	case errCodeRemovalToolsBound:
		details := make([]string, 0, len(resp.BoundTools))
		for _, tool := range resp.BoundTools {
			details = append(details, phpToolLabel(tool))
		}
		return resp.ErrorCode, details, true
	case errCodeRemovalSimulationFailed, errCodeRemovalPlanChanged, errCodeRemovalNotConfirmable:
		return resp.ErrorCode, nil, true
	case errCodeRemovalMailStillConnected, errCodeRemovalOwnerMailFilter:
		return resp.ErrorCode, resp.RefusalDetails, true
	}
	return "", nil, false
}

// phpToolLabel names a PHP tool as the product does.
func phpToolLabel(tool string) string {
	switch tool {
	case "webmail":
		return "Roundcube"
	case "phpmyadmin":
		return "phpMyAdmin"
	case "phppgadmin":
		return "phpPgAdmin"
	}
	return tool
}

// versionFromPackage maps a version-pick package back to the version sites
// record: "php8.3-fpm" → "8.3". The service's own PackagePattern is the
// gatekeeper — an arbitrary package name never reaches the agent.
// versionFromPackage, sürüm-seçimli paketi sitelerin kaydettiği sürüme geri
// eşler: "php8.3-fpm" → "8.3". Kapı bekçisi servisin kendi PackagePattern'i —
// keyfi paket adı agent'a hiç ulaşmaz.
func versionFromPackage(svc *core.ManagedService, pkg string) string {
	if svc == nil || svc.Repo == nil || svc.Repo.PackagePattern == "" {
		return ""
	}
	re, err := regexp.Compile(svc.Repo.PackagePattern)
	if err != nil {
		return ""
	}
	m := re.FindStringSubmatch(pkg)
	if len(m) == 0 {
		return ""
	}
	// Capture 1 is the version-bearing prefix ("php8.3"); the version is its
	// digit tail. A pattern without a capture group (PostgreSQL's
	// ^postgresql-[0-9]+$, alpha.130 lab) bears the version in the whole
	// match ("postgresql-16" -> "16").
	// 1. yakalama sürüm taşıyan önektir; yakalamasız desende tüm eşleşme.
	prefix := m[0]
	if len(m) > 1 {
		prefix = m[1]
	}
	for i, r := range prefix {
		if r >= '0' && r <= '9' {
			return prefix[i:]
		}
	}
	return ""
}

func pkgSuffix(pkg string) string {
	if pkg == "" {
		return ""
	}
	return ":" + pkg
}

// wireMailFiltersAtStartup repairs servers whose mail filters were installed
// before the panel knew how to wire them. It runs once, in the background, so a
// slow or absent agent never delays the listener.
// wireMailFiltersAtStartup, posta filtreleri panel onları bağlamayı bilmeden
// önce kurulmuş sunucuları onarır. Bir kez, arka planda koşar; böylece yavaş ya
// da yok olan bir agent dinleyiciyi hiç geciktirmez.
func (p *Panel) wireMailFiltersAtStartup() {
	go func() {
		var resp transport.WireMailFiltersResponse
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		err := p.withStandaloneAgentMutation(ctx, "mail_filter_wire", "startup", "", func(callCtx context.Context, binding agentMutationBinding) error {
			request := transport.ServiceMutationRequest{ServiceMutationBinding: binding}
			wireErr := p.callAgentContext(callCtx, "Agent.WireMailFilters", &request, &resp)
			p.recordMailSigningCall(callCtx, resp.Signing, wireErr)
			if err := wireErr; err != nil {
				return err
			}
			if resp.Error != "" {
				return errors.New(resp.Error)
			}
			return nil
		})
		if err != nil {
			return // no agent yet, or no postfix — nothing to repair
		}
		if resp.Error != "" {
			log.Printf("milter wiring at startup: %s", resp.Error)
			return
		}
		if resp.Detail != "" {
			log.Printf("milter chain: %s", resp.Detail)
		}
	}()
}

// auditReason trims a failure message to something an audit row can carry
// without becoming a wall of text. The reason is the whole point of logging a
// failure — "install failed" alone tells the operator nothing they did not
// already see on screen.
// auditReason, bir başarısızlık mesajını denetim satırının duvara dönüşmeden
// taşıyabileceği boya kırpar. Sebep, başarısızlığı kaydetmenin bütün
// anlamıdır — yalnız "kurulum başarısız", operatöre ekranda zaten gördüğünden
// fazlasını söylemez.
func auditReason(msg string) string {
	msg = strings.TrimSpace(strings.ReplaceAll(msg, "\n", " "))
	const max = 180
	if len(msg) > max {
		msg = msg[:max] + "…"
	}
	return msg
}

// handleServiceLogs serves a unit's recent journal so the generic component
// page can show what a daemon is actually saying. Admin-only via the
// /api/v1/service/ prefix. Read-only: nothing here can change the server.
// handleServiceLogs, bir unit'in son günlüğünü sunar ki genel bileşen sayfası
// bir daemon'ın gerçekte ne dediğini gösterebilsin. /api/v1/service/ öneki
// sayesinde yalnız admin. Salt-okunur: burada sunucuyu değiştirebilecek hiçbir
// şey yok.
func (p *Panel) handleServiceLogs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodGet {
		writeClientError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	unit := strings.TrimSpace(r.URL.Query().Get("unit"))
	if unit == "" {
		writeClientError(w, http.StatusBadRequest, "unit is required")
		return
	}
	lines := 200
	if v := r.URL.Query().Get("lines"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			lines = n
		}
	}
	var resp transport.ServiceJournalResponse
	callCtx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	request := transport.ServiceJournalRequest{Unit: unit, Lines: lines}
	if err := p.callAgentContext(callCtx, "Agent.ServiceJournal", &request, &resp); err != nil {
		writeAgentError(w, err, "service logs")
		return
	}
	if resp.Error != "" {
		writeClientError(w, http.StatusBadRequest, resp.Error)
		return
	}
	if resp.Lines == nil {
		resp.Lines = []string{}
	}
	json.NewEncoder(w).Encode(resp)
}
