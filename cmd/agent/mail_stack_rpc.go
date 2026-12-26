package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/user"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/hostname"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Wiring Postfix and Dovecot to actually deliver to the virtual mailboxes the
// panel manages. Creating an account writes /etc/dovecot/users and
// /etc/postfix/vmailbox, but those files are inert until the MTA and the IMAP
// server are told to read them — otherwise mail bounces and IMAP falls back
// to system users. This RPC does that one-time wiring, the mail counterpart
// of ConfigurePowerDNSSQLite: run it when the mail stack is installed.
//
// Postfix ve Dovecot'u, panelin yönettiği sanal posta kutularına gerçekten
// teslim edecek şekilde bağlama. Hesap oluşturmak /etc/dovecot/users ve
// /etc/postfix/vmailbox yazar ama MTA ve IMAP sunucusuna bunları okumaları
// söylenmedikçe bu dosyalar ölüdür — yoksa posta geri döner ve IMAP sistem
// kullanıcılarına düşer. Bu RPC o tek-seferlik bağlamayı yapar;
// ConfigurePowerDNSSQLite'ın mail karşılığıdır: mail yığını kurulunca çalıştır.

const (
	vmailUser = "vmail"
	vmailUID  = "5000"
	vmailGID  = "5000"
)

type ConfigureMailStackResponse = transport.ConfigureMailStackResponse

type ConfigureMailStackRequest = transport.ConfigureMailStackRequest

func (a *Agent) ConfigureMailStack(req *ConfigureMailStackRequest, resp *ConfigureMailStackResponse) error {
	*resp = ConfigureMailStackResponse{}
	if req == nil {
		return fmt.Errorf("mail stack configuration request is required")
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepConfigureMailStack, "mail-stack", "", "configure"),
	)
	if err != nil {
		*resp = ConfigureMailStackResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	mailMutex.Lock()
	defer mailMutex.Unlock()
	// A dev agent runs against CELIKPANEL_MAIL_DIR and never touches the real
	// system config; refuse rather than half-configure.
	// Dev agent CELIKPANEL_MAIL_DIR üzerinde çalışır ve gerçek sistem
	// yapılandırmasına dokunmaz; yarım yapılandırmaktansa reddet.
	if os.Getenv("CELIKPANEL_MAIL_DIR") != "" {
		resp.Error = "mail stack configuration is a production action; not available with CELIKPANEL_MAIL_DIR set"
		return nil
	}
	// Dovecot alone is a legitimate state: an operator may install IMAP first
	// (or only IMAP, delivering mail from elsewhere). Configure whichever half
	// is present instead of refusing outright — refusing left a freshly
	// installed Dovecot completely unconfigured, i.e. "installed" but broken.
	// Yalnız Dovecot meşru bir durumdur: operatör önce IMAP kurabilir (ya da
	// yalnız IMAP; postayı başka yerden teslim edebilir). Toptan reddetmek
	// yerine hangi yarı varsa onu yapılandır — reddetmek, yeni kurulmuş bir
	// Dovecot'u tamamen yapılandırılmamış bırakıyordu: "kurulu" ama bozuk.
	hasPostfix := true
	if _, err := exec.LookPath("postconf"); err != nil {
		hasPostfix = false
	}
	// alpha.130 lab: Dovecot is there when its program is, not when a folder
	// a removal left behind is (a Postfix install after a Dovecot removal
	// failed with "Dovecot version could not be verified").
	hasDovecot := dovecotProgramPresent()
	if !hasPostfix && !hasDovecot {
		resp.Error = "no mail server is installed"
		return nil
	}

	if err := ensureVmailUser(ctx); err != nil {
		resp.Error = fmt.Sprintf("vmail user: %v", err)
		return nil
	}
	// The trusted mail host certificate setup may already have published for
	// this mail name; Postfix and Dovecot then start with it.
	managedCert, managedKey, certNote := mailStackHostCertificate(req.MailHostname)
	postfixManaged, dovecotManaged := false, false
	defer func() {
		if resp.Error != "" {
			return
		}
		resp.HostCertificate = mailStackHostCertificateState(req.MailHostname, managedCert, hasPostfix, postfixManaged, hasDovecot, dovecotManaged)
		if certNote != "" {
			resp.Detail += "; " + certNote
		}
	}()

	if hasPostfix {
		// Ensure the map files exist before postmap/postfix reference them.
		// postmap/postfix onlara başvurmadan önce map dosyalarının var olmasını sağla.
		for _, p := range []string{postfixVBoxPath, postfixVirtualPath, postfixDomainsPath} {
			exists, err := secureMailFileExists(p)
			if err != nil {
				resp.Error = fmt.Sprintf("inspect postfix map %s: %v", p, err)
				return nil
			}
			if !exists {
				// R4b: created root:postfix 0640 (mail_map_modes.go).
				if err := writeMailMutationFile(p, []byte(""), privateMailMapMode); err != nil {
					resp.Error = fmt.Sprintf("create postfix map %s: %v", p, err)
					return nil
				}
			}
			if err := postmapReadableContext(ctx, p); err != nil {
				resp.Error = err.Error()
				return nil
			}
		}
		if err := configurePostfixVirtual(ctx); err != nil {
			resp.Error = fmt.Sprintf("postfix: %v", err)
			return nil
		}
		if err := ensureAliasDatabase(ctx); err != nil {
			resp.Error = fmt.Sprintf("postfix aliases: %v", err)
			return nil
		}
		// The managed mail host pair, or the default when Postfix has none
		// (Arch's main.cf names none; postfix_default_cert.go).
		managed, err := ensurePostfixServerCertificate(ctx, func(name string, args ...string) ([]byte, error) {
			return serviceMutationCommand(ctx, name, args...).CombinedOutput()
		}, managedCert, managedKey)
		if err != nil {
			resp.Error = fmt.Sprintf("postfix tls: %v", err)
			return nil
		}
		postfixManaged = managed
	}

	if hasDovecot {
		if err := ensureDovecotSSLCert(ctx); err != nil {
			resp.Error = fmt.Sprintf("dovecot tls: %v", err)
			return nil
		}
		if err := configureDovecotVirtual(); err != nil {
			resp.Error = fmt.Sprintf("dovecot: %v", err)
			return nil
		}
		managed, err := ensureDovecotHostCertificate(req.MailHostname, managedCert, func(name string, args ...string) ([]byte, error) {
			return serviceMutationCommand(ctx, name, args...).CombinedOutput()
		})
		if err != nil {
			resp.Error = fmt.Sprintf("dovecot tls: %v", err)
			return nil
		}
		dovecotManaged = managed
	}

	if hasPostfix {
		// Wire whatever filters are installed INTO Postfix. Without this a
		// spam filter runs beside the mail server instead of inside it —
		// installed, "Running", filtering nothing (operator, 24 Jul).
		// Kurulu olan filtreleri Postfix'in İÇİNE bağla. Bu olmadan spam
		// filtresi posta sunucusunun yanında koşar, içinde değil — kurulu,
		// "Çalışıyor", hiçbir şey süzmüyor (operatör, 24 Tem).
		virusNote := prepareMailVirusScan(func(name string, args ...string) ([]byte, error) {
			return serviceMutationCommand(ctx, name, args...).CombinedOutput()
		})
		milterNote, chain, err := writeMilterChain(ctx)
		milterNote = joinNotes(virusNote, milterNote)
		// The signing state after the chain this step wrote (review finding
		// 5: every path that changes the milters records it).
		resp.Signing = observedMailSigning(func(name string, args ...string) ([]byte, error) {
			return serviceMutationCommand(ctx, name, args...).CombinedOutput()
		}, chain, err)
		if err != nil {
			resp.Error = fmt.Sprintf("milter wiring: %v", err)
			return nil
		}
		defer func() {
			if milterNote != "" && resp.Error == "" {
				resp.Detail += "; " + milterNote
			}
		}()
		// "Configured" is said only for a Postfix that verifiably runs with
		// what was written: systemctl's exit status alone is the wrapper
		// unit's on Ubuntu (mail_service_verify.go, 10 Oct 2026).
		// "Yapılandırıldı", yalnız yazılanla çalıştığı doğrulanan bir Postfix
		// için söylenir.
		// One whose installation was cut off is opened here, not restarted
		// against its own guard (mail_stack_held.go).
		if err := openHeldMailProgramOnHost(ctx, heldPostfix); err != nil {
			resp.Error = fmt.Sprintf("postfix start: %v", err)
			return nil
		}
		if _, err := applyPostfixVerified(mailServiceLeaseRunner(ctx), mailServiceReloadOrStart); err != nil {
			resp.Error = fmt.Sprintf("postfix reload: %v", err)
			return nil
		}
	}
	if hasDovecot {
		if err := openHeldMailProgramOnHost(ctx, heldDovecot); err != nil {
			resp.Error = fmt.Sprintf("dovecot start: %v", err)
			return nil
		}
		if _, err := applyDovecotVerified(mailServiceLeaseRunner(ctx), mailServiceRestart); err != nil {
			resp.Error = fmt.Sprintf("dovecot restart: %v", err)
			return nil
		}
	}

	resp.Configured = true
	switch {
	case hasPostfix && hasDovecot:
		resp.Detail = "postfix + dovecot configured for virtual mailboxes"
	case hasPostfix:
		resp.Detail = "postfix configured for virtual mailboxes"
	default:
		resp.Detail = "dovecot configured for virtual mailboxes"
	}
	return nil
}

// postfixDomainsPath lists the virtual mailbox domains (postfix needs this
// separately from the mailbox map).
var postfixDomainsPath = "/etc/postfix/vmailbox_domains"

// WireMailFilters re-composes Postfix's milter chain from whatever filters are
// installed right now. It is called after a spam filter is installed OR
// removed: installing one must start filtering, and removing one must stop
// Postfix pointing at a socket that no longer answers.
//
// WireMailFilters, Postfix'in milter zincirini şu an kurulu olan filtrelerden
// yeniden bestelemektedir. Bir spam filtresi kurulduktan VEYA kaldırıldıktan
// sonra çağrılır: kurmak süzmeyi başlatmalı, kaldırmak da Postfix'i artık
// cevap vermeyen bir sokete bakar hâlde bırakmamalıdır.
type WireMailFiltersResponse = transport.WireMailFiltersResponse

type MailFilterWiringStateResponse = transport.MailFilterWiringStateResponse

// mailFilterWiringAbsentDetail is what the host looks like when there is
// nothing to wire, said plainly enough that an operator reading it in the log
// of a brand new server knows their install is not broken.
// mailFilterWiringAbsentDetail, baglanacak bir sey olmadiginda makinenin
// nasil gorundugudur; yepyeni bir sunucunun gunlugunde bunu okuyan operator
// kurulumunun bozuk olmadigini anlar.
const mailFilterWiringAbsentDetail = "no mail server is installed on this " +
	"server, so there is no Postfix milter chain to compose"

const mailFilterWiringPresentDetail = "Postfix is installed on this server, " +
	"so its milter chain can be composed"

// mailServerBinaryLookup is the one host fact this probe rests on, behind a
// narrow seam so a test can state the fact instead of installing Postfix.
// mailServerBinaryLookup, bu yoklamanin dayandigi tek makine olgusudur.
var mailServerBinaryLookup = exec.LookPath

// MailFilterWiringState reports, read-only, whether this host has the mail
// server whose milter chain WireMailFilters composes. R-056: WireMailFilters
// answers the same question in its first line, but by then the caller has
// taken the whole-host mutation lease and created a durable job, so "there is
// no mail here" was recorded as a failed privileged host operation on every
// start of a machine nobody had configured. Nothing here changes the host.
//
// MailFilterWiringState, bu makinede WireMailFilters'in besteledigi milter
// zincirine sahip posta sunucusunun bulunup bulunmadigini salt-okunur
// bildirir. Burada makinede hicbir sey degismez.
func (a *Agent) MailFilterWiringState(
	_ *transport.Empty,
	resp *MailFilterWiringStateResponse,
) error {
	*resp = MailFilterWiringStateResponse{}
	if _, err := mailServerBinaryLookup("postconf"); err != nil {
		resp.Detail = mailFilterWiringAbsentDetail
		return nil
	}
	resp.MailServerInstalled = true
	resp.Detail = mailFilterWiringPresentDetail
	return nil
}

func (a *Agent) WireMailFilters(req *ServiceMutationRequest, resp *WireMailFiltersResponse) error {
	*resp = WireMailFiltersResponse{}
	if req == nil {
		return fmt.Errorf("mail filter wiring request is required")
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepWireMailFilters, "mail-filters", "", "wire"),
	)
	if err != nil {
		*resp = WireMailFiltersResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	mailMutex.Lock()
	defer mailMutex.Unlock()
	return wireMailFilters(ctx, resp)
}

func wireMailFilters(ctx context.Context, resp *WireMailFiltersResponse) error {
	if _, err := exec.LookPath("postconf"); err != nil {
		resp.Error = "Postfix is required before a mail filter can be wired"
		// No Postfix: nothing on this server signs mail (review finding 5:
		// every path records the state).
		resp.Signing = &transport.MailSigningState{State: mailSigningNoDKIM}
		return nil
	}
	// Repair the lookup tables while we are here. A server configured before
	// the table type was discovered still carries `hash:` in main.cf, and on a
	// postfix built without Berkeley DB that means every incoming message is
	// rejected with 451. Re-applying is idempotent, costs one postconf pass,
	// and turns the upgrade itself into the repair — no daemon is restarted.
	// Buradayken arama tablolarını da onar. Tablo tipi keşfedilmeden önce
	// yapılandırılmış bir sunucu main.cf'inde hâlâ `hash:` taşır ve Berkeley
	// DB'siz derlenmiş bir postfix'te bu, gelen her iletinin 451 ile
	// reddedilmesi demektir. Yeniden uygulamak değişmez etkilidir, bir postconf
	// turu tutar ve yükseltmenin kendisini onarıma çevirir — daemon yeniden
	// başlatılmaz.
	if _, err := exec.LookPath("postconf"); err == nil && fileExistsAgent(postfixVBoxPath) {
		if err := configurePostfixVirtual(ctx); err != nil {
			resp.Error = err.Error()
			resp.Signing = mailSigningNotRun(err)
			return nil
		}
		for _, p := range []string{postfixVBoxPath, postfixVirtualPath, postfixDomainsPath} {
			if err := postmapReadableContext(ctx, p); err != nil {
				resp.Error = err.Error()
				resp.Signing = mailSigningNotRun(err)
				return nil
			}
		}
		if err := ensureAliasDatabase(ctx); err != nil {
			resp.Error = fmt.Sprintf("postfix aliases: %v", err)
			resp.Signing = mailSigningNotRun(errors.New(resp.Error))
			return nil
		}
	}
	// The same "on upgrade" repair for Dovecot's virtual-mailbox drop-in: a
	// release that changes its text reaches servers already running mail,
	// and an administrator's file is kept (dovecot_virtual_dropin.go). Its
	// outcome is reported beside the milter wiring, never as its failure.
	// Dovecot'un sanal posta kutusu eki için aynı "yükseltmede" onarım.
	dovecotNote := reconcileDovecotVirtualDropIn(ctx)
	// Submission and smtps follow the chroot the distribution gives its own
	// smtp service (D3); applyMilterChain's verified reload below makes the
	// master daemon read the changed entries.
	// Submission ve smtps, dağıtımın kendi smtp hizmetine verdiği chroot'u
	// izler; aşağıdaki doğrulanmış yeniden yükleme değişikliği okutur.
	// Like the Dovecot repair, its outcome is a note, never the wiring's
	// failure. Dovecot onarımı gibi sonucu bir nottur, bağlamanın hatası değil.
	chrootNote := reconcileSubmissionChroot(func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	})
	// Passwordless mail is closed here (owner decision of 4 Nov 2026,
	// mail_passwordless_enforce.go): on the first Panel start after the update
	// that brings it, with its own verified reload and rollback. Its outcome
	// is a note, like the repairs above; the report on the Postfix page reads
	// the same state (Agent.PasswordlessMailReportV1).
	// Parolasız posta burada kapanır; sonucu bir nottur.
	passwordlessNote, passwordlessErr := reconcilePasswordlessMail(func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}, func() error {
		_, err := applyPostfixVerified(mailServiceLeaseRunner(ctx), mailServiceReload)
		return err
	}, time.Now())
	if passwordlessErr != nil {
		passwordlessNote = passwordlessErr.Error()
	}
	// 20 Nov 2026, order corrected 21 Nov 2026 (review finding 7): the milter
	// chain first, which keeps OpenDKIM off port 25 and, where the lists are
	// CelikPanel's, ensures milter_default_action = accept; then OpenDKIM's
	// configuration (checked before use, its restart recorded as owed before
	// the file is put in place, undone when OpenDKIM does not start with it),
	// so mail passing OpenDKIM while it restarts is passed on, not held
	// (mail_signing_bind.go). Its outcome is a note and the Signing state,
	// never the wiring's failure.
	// Önce 25. kapıyı imzasız bırakan zincir, sonra OpenDKIM yapılandırması.
	run := func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}
	virusNote := prepareMailVirusScan(run)
	milterNote, chain, err := applyMilterChainDetailed(ctx)
	milterNote = joinNotes(virusNote, milterNote)
	signing := mailSigningInputs{confState: mailSigningNoDKIM, port25: chain, milterErr: err}
	if layout, ok := opendkimLayoutFor(detectPkgFamily()); ok && unitExists("opendkim") {
		signing.confPath = layout.confPath
		signing.confState, signing.confNote = reconcileOpenDKIMConf(run, layout)
	}
	signing.submitOpen, signing.submitNote, signing.submitErr = localSubmitOpen(run)
	resp.Signing = decideMailSigning(signing)
	signingNote := joinNotes(signing.confNote, signing.submitNote)
	if err != nil {
		resp.Error = err.Error()
		resp.Detail = joinNotes(dovecotNote, chrootNote, passwordlessNote, signingNote, milterNote)
		return nil
	}
	resp.Wired = true
	resp.Detail = joinNotes(fmt.Sprintf("milters=%q maps=%s", postconfValue("smtpd_milters"), postfixMapTypeContext(ctx)),
		dovecotNote, chrootNote, passwordlessNote, signingNote, milterNote)
	return nil
}

// observedMailSigning is the Signing state after a step that wrote the milter
// chain (and possibly OpenDKIM's files) but did not reconcile opendkim.conf
// itself: ConfigureDKIMSigning and ConfigureMailStack (review finding 5).
func observedMailSigning(run postconfRunner, chain port25Plan, milterErr error) *transport.MailSigningState {
	in := mailSigningInputs{confState: mailSigningNoDKIM, port25: chain, milterErr: milterErr}
	if layout, ok := opendkimLayoutFor(detectPkgFamily()); ok && unitExists("opendkim") {
		in.confPath = layout.confPath
		in.confState, in.confNote = observeOpenDKIMConf(run, layout)
	}
	in.submitOpen, in.submitNote, in.submitErr = localSubmitOpen(run)
	return decideMailSigning(in)
}

// rspamdMilter is rspamd_proxy in milter mode — a TCP port, identical on every
// distro, so there is nothing to discover.
// rspamdMilter, milter kipindeki rspamd_proxy'dir — her dağıtımda aynı olan bir
// TCP portu; keşfedilecek bir şey yok.
//
// Every packaged rspamd (Debian, Ubuntu, Arch) binds the proxy worker to
// "localhost:11332", which rspamd itself expands to 127.0.0.1 and ::1, so
// the numeric IPv4 address is always served. It is named numerically for the
// same reason as opendkimMilter: a chrooted smtpd cannot resolve "localhost"
// on a release whose chroot has no hosts file (Arch, D3).
// Paketlenmiş her rspamd vekil işçiyi "localhost:11332"ye bağlar; rspamd
// bunu 127.0.0.1 ve ::1'e açar. Sayısal ad, opendkimMilter ile aynı nedenle.
const rspamdMilter = "inet:127.0.0.1:11332"

// legacyRspamdMilter is the name releases up to alpha.113 wrote.
// legacyRspamdMilter, alpha.113'e kadarki sürümlerin yazdığı addır.
const legacyRspamdMilter = "inet:localhost:11332"

// legacySpamassMilter is the entry CelikPanel documented for a spamass-milter
// socket in Postfix's queue directory before 23 Dec 2026. It starts at the
// file system's root wherever smtpd is not chrooted (Ubuntu 26.04), so it is
// only recognised, never written.
const legacySpamassMilter = "unix:/spamass/spamass.sock"

// packagedSpamassMilter is what the chain writes for the packages' own socket.
// It is named here so that it is still known as CelikPanel's entry once
// SpamAssassin was removed and its socket can no longer be read.
const packagedSpamassMilter = "unix:spamass/spamass.sock"

// spamassMilterEndpoint finds where spamass-milter actually listens. Its
// socket is a packaging choice the server's owner may change, so it is read,
// in the order in which one overrides the other:
//
//  1. `-p <socket>` on the unit's own command line (Arch);
//  2. SOCKET= in /etc/default/spamass-milter, where the owner sets it;
//  3. the package's launcher, which names the socket it uses when Postfix is
//     installed (Debian and Ubuntu).
//
// Corrected 23 Dec 2026: the third was missing. On Debian 13 and Ubuntu 26.04
// the defaults file carries SOCKET= only as a comment and the command line
// names a launcher, so nothing was found, the chain was written without the
// filter, and SpamAssassin ran without ever being handed a message.
//
// Postfix connects from its queue directory, chrooted or not, so a socket
// below that directory is named relative to it. When the path cannot be
// determined the answer is "" and the caller leaves the filter out: a missing
// line is honest, a wrong one is a mail server talking to nothing.
//
// spamassMilterEndpoint, spamass-milter'ın gerçekte nerede dinlediğini okur:
// birimin komut satırı, sahibin defaults dosyası, sonra paketin başlatıcısı.
// Debian 13 ve Ubuntu 26.04'te üçüncüsü eksik olduğu için SpamAssassin'e hiç
// posta verilmiyordu.
func spamassMilterEndpoint() string {
	command := ""
	if out, err := exec.Command("systemctl", "show", "spamass-milter.service", "-p", "ExecStart", "--value").Output(); err == nil {
		command = string(out)
	}
	return spamassMilterEndpointFrom(command, func(path string) string {
		content, _ := os.ReadFile(path)
		return string(content)
	}, postconfValue("queue_directory"))
}

// spamassLaunchers are the packages' own launch texts: Ubuntu 26.04 and
// Debian 13.
var spamassLaunchers = []string{"/usr/lib/spamass-milter/default_variables.sh", "/etc/init.d/spamass-milter"}

var (
	spamassCommandSocket  = regexp.MustCompile(`(?:^|\s)-p\s+(/\S+)`)
	spamassPostfixDefault = regexp.MustCompile(`(?s)if \[ -x /usr/sbin/postfix \]; then\s+SOCKET="?(/[^"\s]+)"?`)
)

func spamassMilterEndpointFrom(command string, read func(string) string, queue string) string {
	sock := ""
	if m := spamassCommandSocket.FindStringSubmatch(command); m != nil {
		sock = m[1]
	}
	if sock == "" {
		for _, line := range strings.Split(read("/etc/default/spamass-milter"), "\n") {
			if value, ok := strings.CutPrefix(strings.TrimSpace(line), "SOCKET="); ok {
				if value = strings.Trim(value, "\"' "); value != "" {
					sock = value
				}
			}
		}
	}
	for _, launcher := range spamassLaunchers {
		if sock != "" {
			break
		}
		if m := spamassPostfixDefault.FindStringSubmatch(read(launcher)); m != nil {
			sock = m[1]
		}
	}
	if !strings.HasPrefix(sock, "/") {
		return ""
	}
	if queue = strings.TrimSuffix(strings.TrimSpace(queue), "/"); queue != "" {
		if below, ok := strings.CutPrefix(sock, queue+"/"); ok {
			return "unix:" + below
		}
	}
	return "unix:" + sock
}

// postconfValue reads one Postfix setting; "" when postfix is absent.
// postconfValue tek bir Postfix ayarını okur; postfix yoksa "".
func postconfValue(key string) string {
	out, err := exec.Command("postconf", "-h", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// postconfExpanded reads a setting with $variable references resolved.
// postconfExpanded, bir ayarı $değişken başvuruları çözülmüş olarak okur.
func postconfExpanded(key string) string {
	out, err := exec.Command("postconf", "-x", "-h", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func postconfExpandedContext(ctx context.Context, key string) (string, error) {
	out, err := serviceMutationCommand(ctx, "postconf", "-x", "-h", key).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("postconf %s failed: %s", key, firstLine(string(out)))
	}
	// Both streams are in out. The value is the one line that is not
	// postconf's own message (postconf_value.go, 2026-10-09): with a warning
	// in the buffer the trimmed whole used to be taken as "type:path", and the
	// alias repair that reads it found no file under that name and did
	// nothing, without a word. A reading that is not one value is an error
	// the caller returns before it runs anything.
	// out iki akışı da tutar. Değer, postconf'un kendi iletisi olmayan tek
	// satırdır; tek bir değer olmayan okuma, çağıranın hiçbir şey
	// çalıştırmadan döndürdüğü bir hatadır.
	value, known := postconfOneValue(out)
	if !known {
		return "", &postconfUnreadError{setting: key, command: "postconf -x -h " + key}
	}
	return value, nil
}

// applyMilterChain is the SINGLE owner of Postfix's milter settings. Every
// filter the panel installs (DKIM signing, a spam filter) is a milter, and
// they must COMPOSE: before this existed the DKIM step wrote
// `smtpd_milters = <opendkim>` outright, so any second filter would have
// silently replaced DKIM signing or been replaced by it — last writer wins,
// no error, mail quietly unsigned or unfiltered.
//
// It also answers the operator's finding (24 Jul): Rspamd was installed and
// "Running" while `smtpd_milters` was EMPTY — the daemon was up and not one
// message passed through it. A filter the panel installed must actually
// filter, the same rule as every other component.
//
// applyMilterChain, Postfix'in milter ayarlarının TEK sahibidir. Panelin
// kurduğu her filtre (DKIM imzalama, spam filtresi) bir milter'dır ve
// BİRLEŞMELİdirler: bu var olmadan önce DKIM adımı doğrudan
// `smtpd_milters = <opendkim>` yazıyordu; ikinci bir filtre DKIM imzalamayı
// sessizce siler ya da onun tarafından silinirdi — son yazan kazanır, hata
// yok, posta sessizce imzasız ya da süzgeçsiz.
//
// Ayrıca operatörün bulgusunu (24 Tem) yanıtlar: Rspamd kurulu ve
// "Çalışıyor"ken `smtpd_milters` BOŞTU — daemon ayaktaydı ve içinden tek bir
// ileti geçmiyordu. Panelin kurduğu filtre gerçekten süzmelidir; her bileşen
// için geçerli olan aynı kural.
func applyMilterChain(ctx context.Context) (string, error) {
	note, _, err := applyMilterChainDetailed(ctx)
	return note, err
}

// applyMilterChainDetailed is applyMilterChain that also returns what the
// port-25 step found (20 Nov 2026, mail_signing_bind.go). When Postfix does
// not take the new settings, every setting written here is put back
// (settings that were at Postfix's default are removed again, not written
// out, review finding 8) and Postfix is reloaded with the earlier ones, so
// mail keeps flowing as before; the error says which.
func applyMilterChainDetailed(ctx context.Context) (string, port25Plan, error) {
	if _, err := exec.LookPath("postconf"); err != nil {
		return "", port25Plan{}, nil // no postfix here, nothing to wire
	}
	note, undo, plan, err := writeMilterChainUndoable(ctx)
	if err != nil {
		return "", plan, err
	}
	// A running Postfix must verifiably take the chain; a stopped one is left
	// stopped and reads main.cf when it starts. Until 10 Oct 2026 this was
	// `systemctl reload-or-restart postfix` with its result thrown away, so a
	// filter could be reported as wired into a Postfix that never reloaded.
	// Çalışan Postfix zinciri doğrulanmış biçimde almalıdır; durmuş olan
	// durmuş bırakılır ve main.cf'i başlarken okur.
	if _, err := applyPostfixVerified(mailServiceLeaseRunner(ctx), mailServiceReload); err != nil {
		if undo.empty() {
			return note, plan, fmt.Errorf("the milter chain is written to main.cf, but %w", err)
		}
		run := func(name string, args ...string) ([]byte, error) {
			return serviceMutationCommand(ctx, name, args...).CombinedOutput()
		}
		if undoErr := undo.undo(run); undoErr != nil {
			return note, plan, fmt.Errorf("Postfix did not take the new milter settings (%v), and putting the earlier ones back failed too (%v)", err, undoErr)
		}
		if _, reloadErr := applyPostfixVerified(mailServiceLeaseRunner(ctx), mailServiceReload); reloadErr != nil {
			return note, plan, fmt.Errorf("Postfix did not take the new milter settings (%v); the earlier ones were put back, but Postfix did not take them either (%v)", err, reloadErr)
		}
		return note, plan, fmt.Errorf("Postfix did not take the new milter settings (%v), so the earlier ones were put back and Postfix runs with them; mail is delivered as before", err)
	}
	return joinNotes(note, renewSpamAssassinRulesOnFirstWiring(ctx, undo, panelSpamMilterEndpoint())), plan, nil
}

// milterSettingBefore is one main.cf setting as it was: set=false when
// main.cf did not name it (Postfix's default applied).
type milterSettingBefore struct {
	name  string
	value string
	set   bool
}

// milterChainUndo is what writeMilterChainUndoable changed, with the values
// it found before, and the port-25 record as it was.
type milterChainUndo struct {
	mainBefore   []milterSettingBefore
	port25       []port25MilterChange
	recordBefore map[string]string
	recordSaved  bool
}

func (u milterChainUndo) empty() bool { return len(u.mainBefore) == 0 && len(u.port25) == 0 }

// undo puts the port-25 entries back first, then main.cf, the reverse of the
// order they were written in. A main.cf setting that was at its default is
// removed (postconf -X), so the owner's file is as it was (review finding 8).
func (u milterChainUndo) undo(run postconfRunner) error {
	var errs []error
	if err := undoPort25Milters(run, u.port25); err != nil {
		errs = append(errs, err)
	}
	for index := len(u.mainBefore) - 1; index >= 0; index-- {
		before := u.mainBefore[index]
		args := []string{"-X", before.name}
		if before.set {
			args = []string{"-e", before.name + "=" + before.value}
		}
		if out, err := run("postconf", args...); err != nil {
			errs = append(errs, fmt.Errorf("postconf %s: %s", strings.Join(args, " "), strings.TrimSpace(string(out))))
		}
	}
	if u.recordSaved {
		if err := writePort25Record(u.recordBefore); err != nil {
			errs = append(errs, fmt.Errorf("CelikPanel's port-25 record: %w", err))
		}
	}
	return errors.Join(errs...)
}

// writeMilterChain writes the composed chain to main.cf and reloads nothing.
// writeMilterChain, bestelenen zinciri main.cf'e yazar; hiçbir şeyi yeniden
// yüklemez.
//
// It returns a note, empty unless a list was left as the server owner wrote it.
// The milter lists are rewritten only while they hold nothing but entries a
// CelikPanel release composes (milterListPanelComposed): this is also how a
// server configured by alpha.113 or earlier moves from "inet:localhost:PORT"
// to the numeric address at the next Panel start (Agent.WireMailFilters), and
// why a list the owner extended is reported instead of overwritten.
// Bir not döndürür; bir liste sunucu sahibinin yazdığı gibi bırakılmadıkça
// boştur. Listeler yalnız bir CelikPanel sürümünün bestelediği girdileri
// taşıdıkça yeniden yazılır; sahibin genişlettiği liste üzerine yazılmaz,
// bildirilir.
func writeMilterChain(ctx context.Context) (string, port25Plan, error) {
	note, undo, plan, err := writeMilterChainUndoable(ctx)
	if err != nil {
		return note, plan, err
	}
	return joinNotes(note, renewSpamAssassinRulesOnFirstWiring(ctx, undo, panelSpamMilterEndpoint())), plan, nil
}

// writeMilterChainUndoable is writeMilterChain that returns what it changed.
// Since 20 Nov 2026 the smtpd that receives mail on port 25 also gets its own
// milter list without OpenDKIM (mail_signing_bind.go), written after main.cf.
// Since 21 Nov 2026 (review finding 3) that list is main.cf's list as it is,
// the owner's own included, with only OpenDKIM left out, and it is removed
// when it is no longer needed.
func writeMilterChainUndoable(ctx context.Context) (string, milterChainUndo, port25Plan, error) {
	var undo milterChainUndo
	if _, err := exec.LookPath("postconf"); err != nil {
		return "", undo, port25Plan{}, nil // no postfix here, nothing to wire
	}
	run := func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}

	spam := panelSpamMilterEndpoint()
	virusSMTP, virusLocal := panelVirusMilters()
	return composeAndWriteMilterChainWith(run, panelHasDKIM(), spam, virusSMTP, virusLocal)
}

// panelHasDKIM: OpenDKIM is installed and configured on this host.
func panelHasDKIM() bool {
	return unitExists("opendkim") && fileExistsAgent(opendkimConfPath())
}

// panelSpamMilterEndpoint is the spam filter's milter endpoint the chain
// composes on this host ("" when there is none). A variable so that the
// OpenDKIM decision that reads the same lists (16 Dec 2026, bag 1,
// mail_signing_bind.go) can be tested without the host's units.
var panelSpamMilterEndpoint = func() string {
	switch {
	case unitExists("rspamd"):
		return rspamdMilter
	case unitExists("spamass-milter"):
		return spamassMilterEndpoint()
	}
	return ""
}

// composeAndWriteMilterChain is the system-call part of
// writeMilterChainUndoable behind a runner, so the order of the writes and
// the owner's settings can be tested without a mail server.
func composeAndWriteMilterChain(run postconfRunner, hasDKIM bool, spam string) (string, milterChainUndo, port25Plan, error) {
	return composeAndWriteMilterChainWith(run, hasDKIM, spam, "", "")
}

// composeAndWriteMilterChainWith is composeAndWriteMilterChain with the
// antivirus's two entries (mail_virus_scan.go), empty when there is none.
func composeAndWriteMilterChainWith(run postconfRunner, hasDKIM bool, spam, virusSMTP, virusLocal string) (string, milterChainUndo, port25Plan, error) {
	var undo milterChainUndo
	incoming, outgoing := composeMilterChainWith(hasDKIM, spam, virusSMTP, virusLocal)
	var settings [][2]string
	var kept []string
	read := func(name string) (string, error) {
		out, err := run("postconf", "-h", name)
		current, known := postconfOneValue(out)
		if err != nil || !known {
			return "", &postconfUnreadError{setting: name, command: "postconf -h " + name}
		}
		return current, nil
	}
	// mainList is main.cf's smtpd_milters as it is after this step: the
	// composed list, or the owner's kept as he wrote it.
	mainList := ""
	for _, kv := range [][2]string{{"smtpd_milters", incoming}, {"non_smtpd_milters", outgoing}} {
		current, err := read(kv[0])
		if err != nil {
			return "", undo, port25Plan{}, err
		}
		if !milterListPanelComposed(current, spam) {
			kept = append(kept, fmt.Sprintf("%s = %s", kv[0], current))
			if kv[0] == "smtpd_milters" {
				mainList = current
			}
			continue
		}
		if kv[0] == "smtpd_milters" {
			mainList = kv[1]
		}
		settings = append(settings, kv)
	}
	if len(kept) == 0 {
		settings = append(settings,
			// A dead filter must never eat mail — accept beats bounce.
			// Ölü filtre asla posta yutmamalı — kabul, reddi yener.
			[2]string{"milter_default_action", "accept"},
			[2]string{"milter_protocol", "6"},
		)
	}
	fail := func(err error) (string, milterChainUndo, port25Plan, error) {
		_ = undo.undo(run)
		return "", milterChainUndo{}, port25Plan{}, err
	}
	for _, kv := range settings {
		// Whether main.cf names the setting decides how it is put back
		// (review finding 8): `postconf -n` names only what main.cf sets.
		before, err := readPasswordlessSetting(run, kv[0])
		if err != nil {
			return fail(err)
		}
		if before.Set && before.Value == kv[1] {
			continue
		}
		if out, err := run("postconf", "-e", kv[0]+"="+kv[1]); err != nil {
			return fail(fmt.Errorf("postconf %s: %s", kv[0], strings.TrimSpace(string(out))))
		}
		undo.mainBefore = append(undo.mainBefore, milterSettingBefore{name: kv[0], value: before.Value, set: before.Set})
	}
	note := ownerMilterListNote(kept)
	// Port 25 (20 Nov 2026, corrected 21 Nov 2026): written after main.cf, so
	// OpenDKIM never leaves submission while it is still being written; it
	// follows main.cf's list, the owner's included, and is removed when no
	// OpenDKIM needs leaving out.
	record, err := readPort25Record()
	if err != nil {
		return fail(err)
	}
	plan, err := planPort25Milters(run, mainList, hasDKIM, spam, record)
	if err != nil {
		return fail(err)
	}
	if err := applyPort25Milters(run, plan.changes); err != nil {
		undo.port25 = plan.changes
		return fail(err)
	}
	undo.port25 = plan.changes
	if !sameStringMap(record, plan.record) {
		if err := writePort25Record(plan.record); err != nil {
			return fail(fmt.Errorf("CelikPanel's port-25 record could not be written: %w", err))
		}
		undo.recordBefore, undo.recordSaved = record, true
	}
	return joinNotes(note, port25KeptNote(plan)), undo, plan, nil
}

// sameStringMap reports whether two records hold the same entries.
func sameStringMap(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for key, value := range a {
		if other, ok := b[key]; !ok || other != value {
			return false
		}
	}
	return true
}

// milterListPanelComposed reports whether a Postfix milter list holds only
// entries a CelikPanel release writes: the OpenDKIM and Rspamd milters under
// their current numeric and their earlier "localhost" names, and the
// spamass-milter endpoint found on this host, and since 23 Dec 2026 the two
// antivirus entries (mail_virus_scan.go), whether or not one is installed now,
// so that a chain written with them can be written without them. Anything else — another
// filter, a different port, a $variable — is the server owner's (D-022).
// milterListPanelComposed, bir Postfix milter listesinin yalnız bir CelikPanel
// sürümünün yazdığı girdileri taşıyıp taşımadığını söyler; başka her şey
// sunucu sahibinindir.
func milterListPanelComposed(value, spamEndpoint string) bool {
	known := map[string]bool{}
	for _, entry := range []string{opendkimMilter, legacyOpenDKIMMilter, rspamdMilter, legacyRspamdMilter, spamEndpoint,
		legacySpamassMilter, packagedSpamassMilter, mailVirusSMTPMilter, mailVirusLocalMilter} {
		if entry != "" {
			known[entry] = true
		}
	}
	for _, entry := range strings.FieldsFunc(value, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	}) {
		if !known[entry] {
			return false
		}
	}
	return true
}

// ownerMilterListNote is the D-024 note for lists left as the owner wrote
// them: what was kept, what that means, and how the owner hands it back.
// ownerMilterListNote, sahibin yazdığı gibi bırakılan listeler için D-024
// notudur: neyin korunduğu, anlamı ve sahibin yönetimi nasıl geri vereceği.
func ownerMilterListNote(kept []string) string {
	if len(kept) == 0 {
		return ""
	}
	return "Postfix milter settings changed by the server owner were kept as they are (" +
		strings.Join(kept, "; ") + "): CelikPanel did not add or rewrite its DKIM signing and spam filter entries there, " +
		"so the owner's list decides which filters mail passes. To let CelikPanel compose the list again, the server " +
		"owner removes the setting (postconf -X smtpd_milters non_smtpd_milters) and restarts the panel or runs the " +
		"mail filter step again; nothing is retried by itself"
}

// composeMilterChain decides the two Postfix milter lists from what is present.
// It is separated from the system calls so the ORDER and the two-list split —
// the parts that decide whether mail is signed and filtered — can be tested
// without a mail server.
//
// Rules:
//   - DKIM last: it signs what leaves, so it must see the final content. A
//     spam filter can change a message (SpamAssassin puts its report around
//     one that scores high, also a signed-in sender's), and until 23 Dec 2026
//     it did so after the signature, which then no longer matched. Mail from
//     outside keeps being checked untouched: port 25 leaves OpenDKIM out, and
//     Rspamd and SpamAssassin check a signature themselves, after nothing but
//     the antivirus, which changes no message.
//   - smtpd_milters covers every SMTP arrival: mail from outside and mail the
//     owner's users send through 587/465, so both pass DKIM and the spam
//     filter.
//   - non_smtpd_milters covers mail made on this server without SMTP: the
//     sites' PHP mail(), cron and anything else that runs sendmail. Since
//     31 Oct 2026 (final alpha.113 acceptance run 3) Rspamd scans it too:
//     before, a site's PHP mail() left signed but never scanned while the
//     same message sent through 587 was scanned, so a compromised site
//     script could send spam the filter never saw. Rspamd treats this mail
//     as local (its local_addrs), so the checks meant for strangers
//     (greylisting, RBL, SPF of the client) do not apply; a dead or slow
//     Rspamd is passed by milter_default_action=accept, so mail is never
//     lost to it. Postfix's own bounces and notices do not pass
//     non_smtpd_milters at all (internal_mail_filter_classes is empty by
//     default and CelikPanel never sets it), so a bounce is never rejected.
//   - spamass-milter stays on arriving mail only: it has no notion of local
//     mail and was never part of this decision.
//   - An unknown spam endpoint contributes nothing rather than a broken line.
//   - An antivirus comes before everything (23 Dec 2026): a virus is refused,
//     or dropped, before anyone signs or scores the message.
//
// composeMilterChain, iki Postfix milter listesini mevcut olandan karar verir.
// Sistem çağrılarından ayrıdır; böylece SIRA ve iki-liste ayrımı — postanın
// imzalanıp süzülüp süzülmeyeceğine karar veren parçalar — posta sunucusu
// olmadan test edilebilir.
//
// Kurallar:
//   - En son DKIM: çıkanı imzalar, bu yüzden spam filtresinin
//     değiştirebildiği iletinin son hâlini görmelidir.
//   - smtpd_milters her SMTP girişini kapsar: dışarıdan gelen ve 587/465
//     üzerinden gönderilen posta.
//   - non_smtpd_milters SMTP'siz üretilen postayı kapsar (sitelerin PHP
//     mail()'i, cron, sendmail). 31 Eki 2026'dan beri Rspamd bunu da tarar;
//     yerel posta sayıldığından yabancılar için olan denetimler uygulanmaz,
//     ölü Rspamd postayı yutmaz (accept), Postfix'in kendi geri dönüşleri bu
//     listeden hiç geçmez.
//   - spamass-milter yalnız gelen postada kalır.
//   - Bilinmeyen bir spam ucu, bozuk bir satır yerine hiçbir şey katmaz.
func composeMilterChain(hasDKIM bool, spamEndpoint string) (incoming, outgoing string) {
	return composeMilterChainWith(hasDKIM, spamEndpoint, "", "")
}

func composeMilterChainWith(hasDKIM bool, spamEndpoint, virusSMTP, virusLocal string) (incoming, outgoing string) {
	in := []string{}
	out := []string{}
	if virusSMTP != "" {
		in = append(in, virusSMTP)
	}
	if virusLocal != "" {
		out = append(out, virusLocal)
	}
	if spamEndpoint != "" {
		in = append(in, spamEndpoint)
	}
	if spamEndpoint == rspamdMilter {
		// Locally made mail (PHP mail()) is scanned like 587/465 mail.
		// Yerel üretilen posta (PHP mail()) 587/465 postası gibi taranır.
		out = append(out, spamEndpoint)
	}
	if hasDKIM {
		in = append(in, opendkimMilter)
		// Locally submitted mail must be signed too.
		// Yerel gönderilen posta da imzalanmalı.
		out = append(out, opendkimMilter)
	}
	return strings.Join(in, ", "), strings.Join(out, ", ")
}

// ensureDovecotSSLCert creates the TLS keypair Dovecot's shipped config points
// at, when the distro did not. Debian's dovecot-core generates one on install;
// Arch does not, so its stock dovecot.conf references
// /etc/dovecot/ssl-{cert,key}.pem and the daemon REFUSES TO START without them
// — caught live on Frankfurt (24 Jul): Dovecot installed, enabled, and dead
// with "cert_file: open(...) failed". A component the panel installed must
// actually run, so the panel provides what the distro left out.
//
// Self-signed is the honest default: it makes IMAPS work today, and a real
// certificate arrives with the domain's own (the panel already issues those).
// Existing files are never touched — a real cert installed later must survive
// any reconfigure.
//
// ensureDovecotSSLCert, Dovecot'un getirdiği yapılandırmanın işaret ettiği TLS
// anahtar çiftini, dağıtım üretmediyse üretir. Debian'ın dovecot-core'u
// kurulumda üretir; Arch üretmez, bu yüzden hazır dovecot.conf'u
// /etc/dovecot/ssl-{cert,key}.pem'e başvurur ve daemon onlarsız BAŞLAMAYI
// REDDEDER — Frankfurt'ta canlı yakalandı (24 Tem): Dovecot kurulu, etkin ve
// ölü, "cert_file: open(...) failed". Panelin kurduğu bir bileşen gerçekten
// çalışmalıdır; bu yüzden dağıtımın eksik bıraktığını panel tamamlar.
//
// Kendi-imzalı dürüst varsayılandır: IMAPS'i bugün çalışır kılar, gerçek
// sertifika domain'in kendisiyle gelir (panel onları zaten veriyor). Var olan
// dosyalara asla dokunulmaz — sonradan kurulan gerçek bir sertifika her
// yeniden yapılandırmadan sağ çıkmalıdır.
func ensureDovecotSSLCert(ctx context.Context) error {
	const (
		certPath = "/etc/dovecot/ssl-cert.pem"
		keyPath  = "/etc/dovecot/ssl-key.pem"
	)
	// Only act when the shipped config actually asks for these files; on a
	// distro that points elsewhere (or has its own pair) this is a no-op.
	// Yalnız getirilen yapılandırma bu dosyaları gerçekten istediğinde davran;
	// başka yeri işaret eden (ya da kendi çiftini taşıyan) dağıtımda işlem yok.
	conf, err := os.ReadFile("/etc/dovecot/dovecot.conf")
	if err != nil || !strings.Contains(string(conf), certPath) {
		return nil
	}
	if fileExistsAgent(certPath) && fileExistsAgent(keyPath) {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("service mutation lease ended before the Dovecot default certificate was created: %w", err)
	}
	host, _ := hostname.LocalFQDN()
	if host == "" {
		host = "localhost"
	}
	// Made in Go like Postfix's default pair (postfix_default_cert.go): no
	// openssl command is needed on the server. The private key is root-only
	// (0600); the certificate is public.
	// Go ile üretilir; sunucuda openssl komutu gerekmez.
	if err := postfixDefaultPairCreate(certPath, keyPath, host); err != nil {
		return fmt.Errorf("create the Dovecot default certificate: %w", err)
	}
	return nil
}

// ensureVmailUser creates the dedicated mailbox owner (uid/gid 5000) that
// owns every maildir; a single non-login system user, the standard virtual-
// mailbox pattern.
// ensureVmailUser, her maildir'in sahibi olan ayrılmış posta kutusu sahibini
// (uid/gid 5000) oluşturur; tek, girişsiz bir sistem kullanıcısı.
func ensureVmailUser(ctx context.Context) error {
	// The vmail home, Postfix base and Dovecot paths all record the resolved
	// root, so a host whose /var/mail is the distribution's link records the
	// real directory (for example /var/spool/mail/vhosts) rather than a path
	// the symlink-free open refuses.
	root, err := managedMailRootPath()
	if err != nil {
		return err
	}
	if _, err := user.Lookup(vmailUser); err == nil {
		return secureEnsureMailRoot(root)
	}
	if _, err := user.LookupGroup(vmailUser); err != nil {
		if out, err := serviceMutationCommand(ctx, "groupadd", "-g", vmailGID, vmailUser).CombinedOutput(); err != nil {
			return fmt.Errorf("groupadd: %s", strings.TrimSpace(string(out)))
		}
	}
	if out, err := serviceMutationCommand(ctx, "useradd", "-r", "-g", vmailGID, "-u", vmailUID,
		"-d", root, "-s", "/usr/sbin/nologin", vmailUser).CombinedOutput(); err != nil {
		return fmt.Errorf("useradd: %s", strings.TrimSpace(string(out)))
	}
	return secureEnsureMailRoot(root)
}

// configurePostfixVirtual points Postfix at our maps and delivers unmatched-
// but-hosted mail into the maildirs as the vmail user.
// configurePostfixVirtual, Postfix'i map'lerimize yönlendirir ve barındırılan
// postayı vmail kullanıcısı olarak maildir'lere teslim eder.
func configurePostfixVirtual(ctx context.Context) error {
	// The table type is DISCOVERED, never assumed — see postfixMapType.
	// Tablo tipi VARSAYILMAZ, keşfedilir — bkz. postfixMapType.
	mt := postfixMapTypeContext(ctx) + ":"
	root, err := managedMailRootPath()
	if err != nil {
		return err
	}
	settings := [][2]string{
		{"virtual_mailbox_base", root},
		{"virtual_mailbox_domains", mt + postfixDomainsPath},
		{"virtual_mailbox_maps", mt + postfixVBoxPath},
		{"virtual_alias_maps", mt + postfixVirtualPath},
		{"virtual_transport", "virtual"},
		{"virtual_uid_maps", "static:" + vmailUID},
		{"virtual_gid_maps", "static:" + vmailGID},
		{"virtual_minimum_uid", "100"},
	}
	for _, s := range settings {
		if out, err := serviceMutationCommand(ctx, "postconf", "-e", s[0]+"="+s[1]).CombinedOutput(); err != nil {
			return fmt.Errorf("postconf %s: %s", s[0], strings.TrimSpace(string(out)))
		}
	}
	return nil
}

// dovecotConfDirMissingReason is the operator line for a Dovecot whose native
// configuration has no conf.d directory. dovecot.conf itself is left untouched.
const dovecotConfDirMissingReason = "Dovecot has no /etc/dovecot/conf.d directory (a single-file configuration, as the Arch Linux package ships); CelikPanel configures Dovecot only through conf.d files and left dovecot.conf unchanged"

// configureDovecotVirtual drops a single override file that makes Dovecot
// authenticate against /etc/dovecot/users and read the maildirs — loaded last
// (99-) so it wins over the distro's default mail_location and system auth.
// configureDovecotVirtual, Dovecot'un /etc/dovecot/users'a karşı doğrulama
// yapıp maildir'leri okumasını sağlayan tek bir override dosyası koyar — en
// son (99-) yüklenir; böylece dağıtımın varsayılan mail_location ve sistem
// auth'una üstün gelir.
func configureDovecotVirtual() error {
	// The dialect follows the installed Dovecot: 2.3 (mail_location) vs 2.4
	// (mail_driver/mail_path) — see dovecot_dialect.go for the why.
	// Lehçe kurulu Dovecot'u izler: 2.3 (mail_location) vs 2.4
	// (mail_driver/mail_path) — nedeni için dovecot_dialect.go.
	modern, err := dovecotIs24()
	if err != nil {
		return err
	}
	root, err := managedMailRootPath()
	if err != nil {
		return err
	}
	conf := buildDovecotVirtualConfAt(modern, root)

	// The administrator's drop-in is kept, never overwritten: classify it
	// before anything (the Arch main file included) is written
	// (dovecot_virtual_dropin.go).
	// Yöneticinin eki korunur: hiçbir şey yazılmadan önce sınıflanır.
	existing, err := snapshotMailFile(dovecotVirtualDropInPath)
	if err != nil {
		return fmt.Errorf("snapshot dovecot state: %w", err)
	}
	if classifyDovecotVirtualDropIn(existing.content, existing.exists, dovecotVirtualEarlierRoots(root)) == dovecotVirtualDropInOwnerEdited {
		return errors.New(dovecotVirtualOwnerEditedReason)
	}

	confDir := dovecotConfDirPath
	snapshots := make([]mailFileSnapshot, 0, 4)
	if dovecotNeedsArchLayout() {
		// Arch's single-file layout: make the conf.d drop-ins effective
		// first, keeping an owner-edited main file (dovecot_arch_layout.go).
		// Arch'ın tek dosyalı yerleşimi: önce conf.d eklerini etkin kıl.
		// On error it has already left the main file as it found it.
		mainSnapshot, err := ensureArchDovecotLayout()
		if err != nil {
			return err
		}
		snapshots = append(snapshots, mainSnapshot)
	}
	if !fileExistsAgent(confDir) {
		// Dovecot is installed; its layout is the problem. Say so instead of
		// the former, false "dovecot is not installed".
		// Dovecot kurulu; sorun yerleşimidir. Eski, yanlış "kurulu değil"
		// yerine bunu söyle.
		return errors.New(dovecotConfDirMissingReason)
	}
	managedConf := dovecotVirtualDropInPath
	authConf := confDir + "/10-auth.conf"
	paths := []string{dovecotUsersPath, managedConf, authConf}
	usersIndex := len(snapshots)
	for _, path := range paths {
		snapshot, err := snapshotMailFile(path)
		if err != nil {
			return fmt.Errorf("snapshot dovecot state: %w", err)
		}
		snapshots = append(snapshots, snapshot)
	}
	rollback := func(cause error) error {
		var rollbackErrs []error
		for index := len(snapshots) - 1; index >= 0; index-- {
			if err := restoreMailFile(snapshots[index]); err != nil {
				rollbackErrs = append(rollbackErrs, err)
			}
		}
		if len(rollbackErrs) != 0 {
			return fmt.Errorf("%w; dovecot state rollback failed: %v", cause, errors.Join(rollbackErrs...))
		}
		return cause
	}
	// /etc/dovecot/users holds password hashes (a secret), so it must NOT be
	// world-readable — but dovecot's auth process runs as the dovecot user,
	// not in the celikpanel group, so root:celikpanel 0640 locks it out
	// ("Permission denied", temporary auth failure). Give it to the dovecot
	// group at 0640: dovecot reads, nobody else does.
	// /etc/dovecot/users parola hash'leri (sır) tutar, dünya-okunur OLMAMALI —
	// ama dovecot'un auth süreci dovecot kullanıcısı olarak çalışır, celikpanel
	// grubunda değildir; root:celikpanel 0640 onu dışarıda bırakır (izin yok,
	// geçici auth hatası). dovecot grubuna 0640 ver: dovecot okur, başkası okumaz.
	if !snapshots[usersIndex].exists {
		if err := secureWriteConfig(dovecotUsersPath, []byte(""), 0o640); err != nil {
			return rollback(fmt.Errorf("create dovecot users file: %w", err))
		}
	}
	group, err := user.LookupGroup("dovecot")
	if err != nil {
		return rollback(fmt.Errorf("lookup dovecot group: %w", err))
	}
	dovecotGID, err := strconv.Atoi(group.Gid)
	if err != nil {
		return rollback(fmt.Errorf("parse dovecot group id: %w", err))
	}
	if err := secureSetMailFileMetadata(dovecotUsersPath, 0o640, 0, dovecotGID); err != nil {
		return rollback(err)
	}
	// Validate with dovecot's own parser before the service is restarted; a
	// dialect mistake must surface here as an error, not as a dead service.
	// Servis yeniden başlatılmadan önce dovecot'un kendi ayrıştırıcısıyla
	// doğrula; bir lehçe hatası ölü servis olarak değil burada hata olarak
	// yüzeye çıkmalı.
	if err := applyDovecotConf(managedConf, conf); err != nil {
		return rollback(err)
	}

	// Disable system-user auth. This is a virtual-mailbox server: mail users
	// are user@domain rows in our passwd-file, never Linux accounts. With
	// auth-system still enabled its userdb runs first and, finding no such
	// system user, breaks the lookup chain before our passwd-file userdb is
	// tried ("User doesn't exist" despite a valid password). Commenting the
	// include out is idempotent — re-running leaves an already-disabled line
	// untouched.
	// Sistem-kullanıcı auth'unu kapat. Bu sanal-posta-kutusu sunucusu: mail
	// kullanıcıları passwd-file'daki user@domain satırlarıdır, asla Linux
	// hesabı değil. auth-system açıkken userdb'si önce çalışır ve böyle bir
	// sistem kullanıcısı bulamayınca, bizim passwd-file userdb'miz denenmeden
	// lookup zincirini kırar (parola geçerliyken "User doesn't exist").
	// include'u yorumlamak idempotenttir.
	if err := disableDovecotSystemAuth(authConf); err != nil {
		return rollback(err)
	}
	if out, err := runMailTLSCommand("doveconf", "-n"); err != nil {
		detail := dovecotFirstError(string(out))
		if strings.TrimSpace(string(out)) == "" {
			detail = err.Error()
		}
		return rollback(fmt.Errorf("dovecot rejected the complete virtual-mail configuration: %s", detail))
	}
	return nil
}

// disableDovecotSystemAuth comments out the auth-system include so only our
// virtual passwd-file provides users. No-op if already commented or absent.
// disableDovecotSystemAuth, auth-system include'unu yorumlar; böylece
// kullanıcıları yalnız bizim sanal passwd-file'ımız sağlar.
func disableDovecotSystemAuth(authConf string) error {
	exists, err := secureMailFileExists(authConf)
	if err != nil {
		return fmt.Errorf("inspect dovecot system authentication configuration: %w", err)
	}
	if !exists {
		return nil
	}
	data, err := secureReadConfig(authConf)
	if err != nil {
		return fmt.Errorf("read dovecot system authentication configuration: %w", err)
	}
	lines := strings.Split(string(data), "\n")
	changed := false
	for i, line := range lines {
		if strings.TrimSpace(line) == "!include auth-system.conf.ext" {
			lines[i] = "#!include auth-system.conf.ext  # disabled by CelikPanel (virtual mailboxes)"
			changed = true
		}
	}
	if changed {
		if err := secureWriteConfig(authConf, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
			return fmt.Errorf("disable dovecot system authentication: %w", err)
		}
	}
	return nil
}

// mustExistBytes returns a file's contents, or empty when absent — used to
// create /etc/dovecot/users with the right mode without clobbering it.
// mustExistBytes, bir dosyanın içeriğini döndürür, yoksa boş — /etc/dovecot/
// users'ı üzerine yazmadan doğru kiple oluşturmak için.
func mustExistBytes(p string) []byte {
	b, err := os.ReadFile(p)
	if err != nil {
		return []byte("")
	}
	return b
}

func fileExistsAgent(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// ensurePostfixDomain adds a domain to the virtual-mailbox-domains map if it
// is not already there, then rebuilds the map. Idempotent — adding the same
// domain twice is a no-op. Skipped for a dev agent (no real postfix).
// ensurePostfixDomain, bir domain'i sanal-posta-kutusu-domain'leri haritasına
// zaten yoksa ekler, sonra haritayı yeniden kurar. Idempotenttir.
func ensurePostfixDomain(ctx context.Context, domain string) error {
	canonical, err := canonicalAgentDomain(domain)
	if err != nil {
		return fmt.Errorf("invalid postfix domain: %w", err)
	}
	existing, err := readMailFile(postfixDomainsPath)
	if err != nil {
		return fmt.Errorf("read postfix domains: %w", err)
	}
	for _, line := range splitMailFile(existing) {
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == canonical {
			return nil
		}
	}
	// The value column is a dummy ("OK"); postfix only checks the key exists.
	// Değer sütunu yer tutucudur ("OK"); postfix yalnız anahtarın varlığına bakar.
	return applyMailFileMutation(ctx, []mailFileWrite{{
		path:    postfixDomainsPath,
		content: upsertMailLine(existing, canonical, canonical+" OK"),
		mode:    0o644,
	}}, []string{postfixDomainsPath}, nil)
}

// postmapReadable rebuilds a postfix map and makes both the source and the
// generated .db world-readable. The root agent runs under UMask=0027, so
// without this the .db lands 0640 root:celikpanel and the postfix delivery
// process (not in the celikpanel group) gets "Permission denied" — mail
// defers as a "mail system configuration error". These maps hold
// address→path aliases, not secrets, so 0644 is correct. Since R4b
// (16 December 2026) the three maps that list every customer's addresses are
// root:postfix 0640 instead (Postfix's group reads them; no site's account
// does), every other map 0644 (mail_map_modes.go).
// postmapReadable, bir postfix haritasını yeniden kurar ve hem kaynağı hem
// üretilen .db'yi dünya-okunur yapar. Root agent UMask=0027 ile çalışır;
// bu olmadan .db 0640 root:celikpanel olur ve postfix teslim süreci
// (celikpanel grubunda değil) "Permission denied" alır — posta "mail system
// configuration error" ile ertelenir. Bu haritalar sır değil adres→yol
// takma adı taşır; 0644 doğrudur.
func postmapReadable(path string) error {
	return postmapReadableContext(context.Background(), path)
}

func postmapReadableContext(ctx context.Context, path string) error {
	if _, err := secureReadConfig(path); err != nil {
		return fmt.Errorf("read postfix map source %s: %w", path, err)
	}
	// R4b: the three maps that list every customer's addresses (vmailbox,
	// virtual, vmailbox_domains) are left root:postfix 0640, source and index;
	// any other map 0644 as before (readableMailMapMetadata, mail_map_modes.go).
	t := postfixMapTypeContext(ctx)
	if t == "texthash" {
		// texthash needs no index at all — postfix reads the plain file.
		// texthash hiç dizin istemez — postfix düz dosyayı okur.
		return readableMailMapMetadata(path, path)
	}
	// An index already built from this source (postfix's own rule: the
	// index is not older than its source) is kept, so a reconcile or an
	// update does not re-hash unchanged maps (alpha.128 lab: every .db of
	// the server changed its digest at an update while no source changed).
	if postfixIndexCurrent(path, t) {
		if err := readableMailMapMetadata(path, path); err != nil {
			return err
		}
		return readableMailMapMetadata(path, path+postfixIndexExt(t))
	}
	out, err := serviceMutationCommand(ctx, "postmap", t+":"+path).CombinedOutput()
	if err != nil {
		return fmt.Errorf("postmap %s failed: %s", path, firstLine(string(out)))
	}
	if err := readableMailMapMetadata(path, path); err != nil {
		return err
	}
	indexed := false
	for _, ext := range []string{".db", ".lmdb"} {
		exists, err := secureMailFileExists(path + ext)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		indexed = true
		if err := readableMailMapMetadata(path, path+ext); err != nil {
			return err
		}
	}
	if !indexed {
		return errors.New("postmap completed without creating a readable index")
	}
	return nil
}

// postfixIndexExt is the index file suffix postmap writes for a map type.
func postfixIndexExt(mapType string) string {
	switch mapType {
	case "hash", "btree":
		return ".db"
	case "lmdb":
		return ".lmdb"
	case "cdb":
		return ".cdb"
	}
	return ""
}

// postfixIndexCurrent: the map type's index exists as a regular file and is
// not older than its source.
var postfixIndexCurrent = func(path, mapType string) bool {
	ext := postfixIndexExt(mapType)
	if ext == "" {
		return false
	}
	source, err := os.Lstat(path)
	if err != nil || !source.Mode().IsRegular() {
		return false
	}
	index, err := os.Lstat(path + ext)
	if err != nil || !index.Mode().IsRegular() || index.Size() == 0 {
		return false
	}
	return !index.ModTime().Before(source.ModTime())
}

// ensureAliasDatabase builds the local alias index when the distro shipped only
// the text file. Debian runs newaliases in its postinst; Arch does not, so
// postfix starts with `alias_maps = lmdb:/etc/postfix/aliases` and no
// aliases.lmdb — and every LOCAL recipient (root, cron reports, bounce
// notifications) is refused with `451 Temporary lookup failure`. Found live on
// Frankfurt (25 Jul) right after the virtual maps were fixed: the rejection
// simply moved from one missing index to the next.
//
// ensureAliasDatabase, dağıtım yalnız metin dosyasını getirdiyse yerel takma ad
// dizinini kurar. Debian postinst'inde newaliases koşturur, Arch koşturmaz;
// böylece postfix `alias_maps = lmdb:/etc/postfix/aliases` ile açılır ve
// aliases.lmdb yoktur — YEREL alıcıların hepsi (root, cron raporları, geri
// dönüş bildirimleri) `451 Temporary lookup failure` ile reddedilir. 25 Tem'de
// Frankfurt'ta, sanal haritalar düzeltilir düzeltilmez canlı bulundu: ret,
// eksik bir dizinden diğerine taşınmıştı.
func ensureAliasDatabase(ctx context.Context) error {
	// -x expands $variables. Arch ships `alias_database = $alias_maps`
	// literally, and without expansion the value has no "type:path" to parse —
	// the repair silently did nothing on exactly the distro that needed it.
	// -x, $değişkenleri açar. Arch, `alias_database = $alias_maps`ı olduğu gibi
	// getirir; açılmadan değerde ayrıştırılacak "tip:yol" yoktur — onarım, tam
	// da ona ihtiyaç duyan dağıtımda sessizce hiçbir şey yapmıyordu.
	db, err := postconfExpandedContext(ctx, "alias_database")
	if err != nil {
		return err
	}
	if db == "" {
		db, err = postconfExpandedContext(ctx, "alias_maps")
		if err != nil {
			return err
		}
	}
	// alias_database is "type:path" and may list several, comma separated.
	// alias_database "tip:yol"dur ve virgülle birkaç tane sayabilir.
	for _, entry := range strings.Split(db, ",") {
		entry = strings.TrimSpace(entry)
		i := strings.Index(entry, ":")
		if i < 0 {
			continue
		}
		typ, path := entry[:i], entry[i+1:]
		if !fileExistsAgent(path) {
			continue // no source file: nothing this panel should invent
		}
		indexed := false
		for _, ext := range []string{".db", ".lmdb"} {
			if fileExistsAgent(path + ext) {
				indexed = true
			}
		}
		if indexed || typ == "texthash" {
			continue
		}
		out, err := serviceMutationCommand(ctx, "newaliases").CombinedOutput()
		if err != nil {
			return fmt.Errorf("newaliases failed: %s", firstLine(string(out)))
		}
		return nil
	}
	return nil
}

// postfixMapType finds an indexed table type this postfix can ACTUALLY use.
//
// `hash:` was hardcoded, and it is not portable: Arch builds postfix without
// Berkeley DB, so every lookup failed at runtime with "Berkeley DB support for
// 'hash:...' is not available for this OS distribution" and postfix answered
// every incoming message with `451 Temporary lookup failure`. Installed,
// "Running", and rejecting all mail — found live on Frankfurt (25 Jul) by
// sending one test message through the freshly wired milter chain.
//
// `postconf -m` cannot be trusted alone: it lists `hash` on Arch too, because
// the type is COMPILED IN but its backend library is missing. The only honest
// test is to run postmap on a probe file and see whether it works, so that is
// what we do. Preference order puts lmdb first (Arch's real backend, and
// faster), then hash (Debian/Ubuntu), then btree. If none index, texthash is
// the universal floor: no index file, postfix reads the plain text.
//
// postfixMapType, bu postfix'in GERÇEKTEN kullanabildiği bir dizinli tablo
// tipini bulur.
//
// `hash:` koda gömülüydü ve taşınabilir değil: Arch, postfix'i Berkeley DB'siz
// derler; bu yüzden her arama çalışma anında "Berkeley DB support for
// 'hash:...' is not available for this OS distribution" ile düşüyor ve postfix
// gelen her iletiye `451 Temporary lookup failure` diyordu. Kurulu,
// "Çalışıyor" ve tüm postayı reddediyor — 25 Tem'de Frankfurt'ta, yeni
// bağlanan milter zincirinden tek bir test iletisi geçirilerek canlı bulundu.
//
// `postconf -m`'e tek başına güvenilemez: Arch'ta da `hash` listeler, çünkü tip
// DERLENMİŞTİR ama arka uç kütüphanesi yoktur. Tek dürüst sınav, bir deneme
// dosyasında postmap koşturup işe yarayıp yaramadığına bakmaktır; yaptığımız
// da budur. Tercih sırası lmdb'yi öne alır (Arch'ın gerçek arka ucu ve daha
// hızlı), sonra hash (Debian/Ubuntu), sonra btree. Hiçbiri dizinlemezse
// texthash evrensel tabandır: dizin dosyası yok, postfix düz metni okur.
// The probe result is cached: it cannot change while postfix stays installed,
// and re-probing on every map write filled the agent's journal with postmap's
// own "fatal: unsupported map type: lmdb" line — five times per mail
// configuration on Debian, where lmdb is genuinely absent and falling through
// to hash is the CORRECT outcome. An operator reading the journal saw the word
// "fatal" repeatedly and had every reason to think something was broken.
// Yoklama sonucu önbelleklenir: postfix kurulu kaldığı sürece değişemez ve her
// harita yazımında yeniden yoklamak, agent günlüğünü postmap'in kendi
// "fatal: unsupported map type: lmdb" satırıyla dolduruyordu — Debian'da posta
// yapılandırması başına beş kez; oysa orada lmdb gerçekten yoktur ve hash'e
// düşmek DOĞRU sonuçtur. Günlüğü okuyan operatör tekrar tekrar "fatal"
// kelimesini görüyor ve bir şeyin bozuk olduğunu düşünmekte haklıydı.
var (
	mapTypeOnce   sync.Once
	mapTypeCached string
)

func postfixMapType() string {
	return postfixMapTypeContext(context.Background())
}

func postfixMapTypeContext(ctx context.Context) string {
	mapTypeOnce.Do(func() {
		out, err := postfixMapTypeList(ctx)
		for _, t := range postfixMapTypeCandidates(out, err) {
			if postfixMapTypeUsable(ctx, t) {
				mapTypeCached = t
				return
			}
		}
		mapTypeCached = "texthash"
	})
	return mapTypeCached
}

// Seams for component tests: the type list Postfix reports and the postmap
// trial of one type.
var (
	postfixMapTypeList = func(ctx context.Context) ([]byte, error) {
		return serviceMutationCommand(ctx, "postconf", "-m").Output()
	}
	postfixMapTypeUsable = postmapTypeWorksContext
)

// postfixIndexedMapTypes is the preference order of indexed table types.
var postfixIndexedMapTypes = []string{"lmdb", "hash", "btree"}

// postfixMapTypeCandidates narrows the postmap trial to the types Postfix
// itself lists (`postconf -m`). Even with its output captured, postmap writes
// its refusal of an absent type to the system log: Debian 13 journaled
// "postfix/postmap: fatal: unsupported map type: lmdb" at error level on
// every Agent start (final alpha.113 acceptance, 30 Oct 2026), although
// falling through to hash is the correct outcome there. Asking for the list
// first logs nothing. The list alone is still not trusted (Arch lists hash
// without a usable Berkeley DB), so a listed type is tried with postmap as
// before. When the list cannot be read, every type is tried, as before.
// postfixMapTypeCandidates, postmap denemesini Postfix'in kendi listelediği
// tiplerle (`postconf -m`) sınırlar. postmap, olmayan bir tipi reddini çıktısı
// yakalansa da sistem günlüğüne "fatal" düzeyinde yazar; listeyi önce sormak
// hiçbir şey yazmaz. Liste tek başına güvenilmez; listelenen tip yine postmap
// ile denenir. Liste okunamazsa her tip eskisi gibi denenir.
func postfixMapTypeCandidates(listed []byte, err error) []string {
	if err != nil {
		return append([]string(nil), postfixIndexedMapTypes...)
	}
	known := make(map[string]bool)
	for _, field := range strings.Fields(string(listed)) {
		known[field] = true
	}
	if len(known) == 0 {
		return append([]string(nil), postfixIndexedMapTypes...)
	}
	candidates := make([]string, 0, len(postfixIndexedMapTypes))
	for _, t := range postfixIndexedMapTypes {
		if known[t] {
			candidates = append(candidates, t)
		}
	}
	return candidates
}

func postmapTypeWorks(t string) bool {
	return postmapTypeWorksContext(context.Background(), t)
}

func postmapTypeWorksContext(ctx context.Context, t string) bool {
	dir, err := os.MkdirTemp("", "cpmap")
	if err != nil {
		return false
	}
	defer os.RemoveAll(dir)
	probe := dir + "/probe"
	if err := os.WriteFile(probe, []byte("probe@example.invalid OK\n"), 0o600); err != nil {
		return false
	}
	// A type that is compiled in but unusable fails HERE, which is the whole
	// point: we ask postmap, not the feature list.
	// Derlenmiş ama kullanılamaz bir tip BURADA düşer; bütün mesele bu:
	// özellik listesine değil, postmap'e soruyoruz.
	// CombinedOutput (not Run) so postmap's refusal is captured instead of
	// inherited onto the agent's stderr and printed into the journal.
	// Run yerine CombinedOutput: postmap'in reddi agent'ın stderr'ine miras
	// kalıp günlüğe basılmak yerine yakalanır.
	if _, err := serviceMutationCommand(ctx, "postmap", t+":"+probe).CombinedOutput(); err != nil {
		return false
	}
	// postmap can exit 0 and still write nothing usable; require the index.
	// postmap 0 ile çıkıp kullanılır bir şey yazmamış olabilir; dizini şart koş.
	for _, ext := range []string{".db", ".lmdb"} {
		if fileExistsAgent(probe + ext) {
			return true
		}
	}
	return false
}
