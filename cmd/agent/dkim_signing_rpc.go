package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/alicelik/celikpanel/internal/transport"
)

// DKIM signing — the missing half of DKIM. The panel has long generated keys
// and published the DNS records, but nothing ever SIGNED outgoing mail, so
// receivers saw a key in DNS and no signature on the message: a fail, not a
// pass. OpenDKIM runs as a milter on localhost; its key and signing tables
// are generated from the panel's key directory, so every domain that has a
// key signs automatically. milter_default_action=accept means a dead filter
// degrades to unsigned mail, never to lost mail.
//
// DKIM imzalama — DKIM'in eksik yarısı. Panel uzun süredir anahtar üretiyor
// ve DNS kayıtlarını yayımlıyordu ama giden postayı hiçbir şey İMZALAMIYORDU;
// alıcılar DNS'te anahtar görüp iletide imza bulamıyordu: geçer değil, kalır.
// OpenDKIM, localhost'ta milter olarak koşar; anahtar ve imzalama tabloları
// panelin anahtar dizininden üretilir; anahtarı olan her domain otomatik
// imzalar. milter_default_action=accept: ölü filtre imzasız postaya düşer,
// asla kayıp postaya değil.

const signingSelector = "celik"

const (
	opendkimAPTConfPath    = "/etc/opendkim.conf"
	opendkimPacmanConfPath = "/etc/opendkim/opendkim.conf"
	opendkimTablesDir      = dkimStoreRoot + "/tables"
	// Numeric loopback on both sides (D3, final alpha.113 acceptance run 2,
	// 30 Oct 2026): a chrooted Postfix service resolves "localhost" through
	// the files inside its chroot and Arch ships none, so submission (587)
	// and smtps (465) logged "host or service localhost:8891 not found" and
	// sent every message unsigned under milter_default_action=accept. A
	// literal address needs no resolver, hosts file or nsswitch anywhere,
	// and never depends on whether "localhost" means 127.0.0.1 or ::1.
	// İki tarafta da sayısal geri döngü adresi: chroot'lu bir Postfix
	// hizmeti "localhost"u chroot içindeki dosyalarla çözer ve Arch hiçbirini
	// getirmez. Sayısal adres hiçbir çözücüye ihtiyaç duymaz.
	opendkimSocket = "inet:8891@127.0.0.1"
	opendkimMilter = "inet:127.0.0.1:8891"
	// What releases up to alpha.113 wrote; the startup repair recognises
	// them as the panel's own (mail_milter_repair.go).
	// alpha.113'e kadarki sürümlerin yazdığı; başlangıç onarımı bunları
	// panelin kendi yazdığı sayar.
	legacyOpenDKIMSocket = "inet:8891@localhost"
	legacyOpenDKIMMilter = "inet:localhost:8891"
)

// opendkimLayout is where the distribution's own opendkim unit reads its
// configuration, and which packages bring the daemon. Debian/Ubuntu: the
// unit reads /etc/opendkim.conf (opendkim + opendkim-tools, root anchor from
// dns-root-data). Arch: the official extra/opendkim unit runs
// `opendkim -x /etc/opendkim/opendkim.conf`, its sysusers file creates the
// opendkim user and group, and no DNSSEC root anchor file is installed.
// opendkimLayout, dağıtımın kendi opendkim unit'inin yapılandırmayı nereden
// okuduğunu ve hangi paketlerin daemon'u getirdiğini söyler.
type opendkimLayout struct {
	confPath    string
	packages    []string
	trustAnchor string
	// family is the package manager whose record proves a file is the
	// package's own original (16 Dec 2026, opendkim_package_original.go).
	family string
}

func opendkimLayoutFor(family string) (opendkimLayout, bool) {
	switch family {
	case "apt":
		return opendkimLayout{
			confPath:    opendkimAPTConfPath,
			packages:    []string{"opendkim", "opendkim-tools"},
			trustAnchor: "/usr/share/dns/root.key",
			family:      "apt",
		}, true
	case "pacman":
		return opendkimLayout{
			confPath: opendkimPacmanConfPath,
			packages: []string{"opendkim"},
			family:   "pacman",
		}, true
	default:
		return opendkimLayout{}, false
	}
}

// opendkimConfPath is the configuration path on this host, apt's when the
// host family cannot be verified (the historical behaviour).
func opendkimConfPath() string {
	if layout, ok := opendkimLayoutFor(detectPkgFamily()); ok {
		return layout.confPath
	}
	return opendkimAPTConfPath
}

// openDKIMSenderMacro binds the signing domain to the sender's login (20 Nov
// 2026, tenant isolation). OpenDKIM chooses the signing table entry, and so
// the d= domain, from the From: header unless SenderMacro names an MTA macro
// whose value is used instead (opendkim.conf(5) "SenderMacro"; opendkim.c
// mlfi_eoh: a non-empty macro value replaces the From: header as the address
// looked up in the signing table, an empty or missing one falls back to it).
// Postfix sends {auth_authen}, the SASL login name, at the MAIL stage
// (milter_mail_macros); on this server a login is the mailbox's full address.
// So mail sent over submission (587/465, where a login is required) is signed
// only for the login's own domain, whatever its From: says, and mail made on
// the server without SMTP (sendmail of root and vmail: the panel's notices,
// out-of-office replies) has no login and keeps being signed by its From:.
// {mail_addr} (the envelope sender) was not taken: Postfix does not run
// reject_sender_login_mismatch for the null sender, and an empty macro falls
// back to the From: header.
// İmza alanı göndericinin girişine bağlanır: submission'da imza, From: ne
// derse desin, girişin kendi alan adıyla atılır.
const openDKIMSenderMacro = "{auth_authen}"

// renderOpenDKIMConf renders CelikPanel's OpenDKIM configuration.
func renderOpenDKIMConf(layout opendkimLayout) string {
	return renderOpenDKIMConfText(layout, opendkimSocket, true)
}

// renderOpenDKIMConfWithSocket renders the text releases before 20 Nov 2026
// wrote around one listening socket (no SenderMacro), so the startup
// reconciliation can recognise the exact text an earlier release wrote.
// renderOpenDKIMConfWithSocket önceki sürümlerin yazdığı metni üretir;
// başlangıçta bu metin birebir tanınır.
func renderOpenDKIMConfWithSocket(layout opendkimLayout, socket string) string {
	return renderOpenDKIMConfText(layout, socket, false)
}

func renderOpenDKIMConfText(layout opendkimLayout, socket string, senderMacro bool) string {
	conf := fmt.Sprintf(`# Managed by CelikPanel — DKIM signing for hosted domains. Do not edit by hand.
Syslog			yes
UMask			007
Mode			sv
Canonicalization	relaxed/simple
OversignHeaders		From
Socket			%s
PidFile			/run/opendkim/opendkim.pid
UserID			opendkim
KeyTable		%s/keytable
SigningTable		refile:%s/signingtable
InternalHosts		%s/trustedhosts
`, socket, opendkimTablesDir, opendkimTablesDir, opendkimTablesDir)
	if senderMacro {
		conf += "SenderMacro\t\t" + openDKIMSenderMacro + "\n"
	}
	if layout.trustAnchor != "" {
		conf += "TrustAnchorFile\t\t" + layout.trustAnchor + "\n"
	}
	return conf
}

type ConfigureDKIMSigningResponse = transport.ConfigureDKIMSigningResponse

// planOpenDKIMConfForSigning decides what a domain's signing setup does with
// opendkim.conf (16 Dec 2026, bag 1): an owner's file is kept with
// CelikPanel's text beside it (conf nil); otherwise conf is CelikPanel's text,
// a pending text beside the file goes, and packageOriginal holds the bytes of
// the opendkim package's own file the text replaces (nil for any other file).
func planOpenDKIMConfForSigning(run postconfRunner, layout opendkimLayout, current []byte, exists bool, want []byte, supported bool) (conf, packageOriginal []byte, confNote string) {
	kind, packageFile := openDKIMConfKindOnHost(run, layout, current, exists, want)
	if kind == "owner" {
		_, confNote = holdOpenDKIMPending(run, layout.confPath, current, layout, supported, packageFile)
		return nil, nil, confNote
	}
	if exists {
		dropOpenDKIMPending(layout.confPath, layout)
	}
	if kind == "package" {
		packageOriginal = current
	}
	if !supported {
		confNote = unsupportedNote()
	}
	return want, packageOriginal, confNote
}

// ConfigureDKIMSigning installs OpenDKIM if needed, regenerates the tables
// from the key directory and wires the milter into Postfix. Idempotent —
// also the resync path whenever a new domain key is created.
// ConfigureDKIMSigning, gerekirse OpenDKIM'i kurar, tabloları anahtar
// dizininden yeniden üretir ve milter'ı Postfix'e bağlar. Idempotent —
// yeni bir domain anahtarı üretildiğinde de aynı yol yeniden senkronlar.
func (a *Agent) ConfigureDKIMSigning(req *ServiceMutationRequest, resp *ConfigureDKIMSigningResponse) error {
	*resp = ConfigureDKIMSigningResponse{}
	if req == nil {
		return fmt.Errorf("DKIM signing configuration request is required")
	}
	ctx, finishStep, err := a.requiredServiceMutationStep(
		req.ServiceMutationBinding,
		newServiceMutationStepClaim(serviceMutationStepConfigureDKIMSigning, "opendkim", "", "configure"),
	)
	if err != nil {
		*resp = ConfigureDKIMSigningResponse{Error: err.Error()}
		return nil
	}
	defer finishStep()
	// CELIKPANEL_MAIL_DIR marks a non-root dev agent (CELIKPANEL_DKIM_DIR
	// alone does not: installed units set it to the production default).
	// CELIKPANEL_MAIL_DIR root olmayan dev agent'ı işaretler (tek başına
	// CELIKPANEL_DKIM_DIR etmez: kurulu unit'ler onu üretim varsayılanına
	// ayarlar).
	if os.Getenv("CELIKPANEL_MAIL_DIR") != "" {
		resp.Error = "DKIM signing is a production action; not available with CELIKPANEL_MAIL_DIR set"
		return nil
	}
	if _, err := exec.LookPath("postconf"); err != nil {
		resp.Error = "postfix is not installed"
		resp.Signing = &transport.MailSigningState{State: mailSigningNoDKIM}
		return nil
	}
	// Every later return records the signing state (review finding 5): a
	// step that stopped part-way is unknown, never an earlier "in place".
	defer func() {
		if resp.Signing == nil && resp.Error != "" {
			resp.Signing = mailSigningNotRun(errors.New(resp.Error))
		}
	}()
	family := detectPkgFamily()
	layout, supported := opendkimLayoutFor(family)
	if !supported {
		resp.Error = "opendkim cannot be installed automatically on this distro yet"
		return nil
	}
	if _, err := exec.LookPath("opendkim"); err != nil {
		if _, err := installPackagesContext(ctx, family, layout.packages); err != nil {
			resp.Error = fmt.Sprintf("opendkim install: %v", err)
			return nil
		}
	}

	domains, err := dkimSignedDomains()
	if err != nil {
		resp.Error = err.Error()
		return nil
	}
	// 20 Nov 2026 (D-022): an opendkim.conf the server owner changed is kept
	// as he wrote it, with CelikPanel's text beside it; before, it was
	// replaced. Only an absent file or CelikPanel's own text is written.
	// Sahibin değiştirdiği opendkim.conf korunur; yalnız yok olan ya da
	// CelikPanel'in metni olan dosya yazılır.
	run := func(name string, args ...string) ([]byte, error) {
		return serviceMutationCommand(ctx, name, args...).CombinedOutput()
	}
	current, exists, err := readOpenDKIMConf(layout.confPath)
	if err != nil {
		resp.Error = fmt.Sprintf("read %s: %v", layout.confPath, err)
		return nil
	}
	// SenderMacro only where the installed OpenDKIM knows it (a build without
	// it refuses to start with the line); the probe is run after the install
	// above, so it asks the OpenDKIM that will run.
	supported, known := openDKIMSupportsSenderMacro(run)
	if !known {
		resp.Error = "whether the installed OpenDKIM knows SenderMacro could not be checked (opendkim -n did not run); nothing was changed"
		return nil
	}
	want := desiredOpenDKIMConf(layout, supported)
	// 16 Dec 2026 (bag 1): the opendkim package's own untouched file (proven
	// by the package manager's record) is replaced like an earlier text, its
	// bytes kept once beside it; CelikPanel's text beside a file that is not
	// the owner's goes. A fresh install reaches this step with exactly that
	// file: the package was just installed above.
	conf, packageOriginal, confNote := planOpenDKIMConfForSigning(run, layout, current, exists, want, supported)
	// 22 Nov 2026 (second review of alpha.143, B9): the same order as the
	// start's reconcileOpenDKIMConf, so that "checked before it is used, and
	// put back when OpenDKIM does not run with it" holds here too. The tables
	// are written first (the check reads the key and signing tables the new
	// text names); the new opendkim.conf is written beside the file and
	// checked with `opendkim -n` (a refusal changes nothing); the owed
	// restart is recorded (review finding 4); only then is the text renamed
	// over the file; a restart OpenDKIM does not come up from puts the
	// earlier text back and restarts OpenDKIM with it.
	changed := conf != nil && (!exists || !bytes.Equal(conf, current))
	if err := writeDKIMTables(ctx, domains, layout.confPath, nil); err != nil {
		resp.Error = err.Error()
		return nil
	}
	if changed {
		held, err := installCheckedOpenDKIMConf(run, layout.confPath, conf, packageOriginal)
		if err != nil {
			resp.Error = err.Error()
			resp.Signing = &transport.MailSigningState{State: mailSigningFailed, Detail: err.Error()}
			return nil
		}
		if packageOriginal != nil {
			confNote = joinNotes(packageOriginalReplacedNote(layout.confPath, held), confNote)
		}
	}

	if out, err := serviceMutationCommand(ctx, "systemctl", "enable", "opendkim").CombinedOutput(); err != nil {
		resp.Error = fmt.Sprintf("opendkim enable: %s", firstLine(string(out)))
		if changed {
			// Not restarted with the new text: the start finishes the owed restart.
			resp.Signing = &transport.MailSigningState{State: mailSigningFailed,
				Detail: "OpenDKIM could not be enabled; " + layout.confPath + " is CelikPanel's new text and the next panel start restarts OpenDKIM with it"}
		}
		return nil
	}
	// The restart window (review finding 7): said when the server owner's
	// milter_default_action is not accept.
	windowNote := milterDefaultActionNote(run)
	if err := restartOpenDKIMOrPutBack(run, layout.confPath, current, exists, changed, packageOriginal != nil); err != nil {
		resp.Error = err.Error()
		resp.Signing = &transport.MailSigningState{State: mailSigningFailed, Detail: err.Error()}
		return nil
	}

	// Wire the milters through the ONE composer: writing smtpd_milters here
	// directly used to erase any spam filter already wired (last writer wins,
	// silently). applyMilterChain composes every installed filter instead.
	// Milter'ları TEK besteciden bağla: burada doğrudan smtpd_milters yazmak,
	// önceden bağlanmış bir spam filtresini siliyordu (son yazan kazanır,
	// sessizce). applyMilterChain bunun yerine kurulu her filtreyi birleştirir.
	milterNote, chain, err := applyMilterChainDetailed(ctx)
	resp.Signing = observedMailSigning(run, chain, err)
	if err != nil {
		resp.Error = err.Error()
		return nil
	}

	resp.Configured = true
	resp.Domains = len(domains)
	resp.Detail = joinNotes(fmt.Sprintf("DKIM signing active for %d domain(s)", len(domains)), confNote, windowNote, milterNote)
	return nil
}

// dkimSignedDomains lists the domains that have a private key on disk.
// dkimSignedDomains, diskte özel anahtarı olan domain'leri listeler.
func dkimSignedDomains() ([]string, error) {
	if err := ensureDKIMStorageMigrated(); err != nil {
		return nil, err
	}
	base := dkimBaseDir
	entries, err := os.ReadDir(base)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var domains []string
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		key, err := dkimKeyPath(e.Name(), signingSelector)
		if err != nil {
			return nil, fmt.Errorf("invalid DKIM key directory %q: %w", e.Name(), err)
		}
		exists, err := secureMailFileExists(key)
		if err != nil {
			return nil, fmt.Errorf("inspect DKIM private key for %s: %w", e.Name(), err)
		}
		if exists {
			domains = append(domains, e.Name())
		}
	}
	sort.Strings(domains)
	return domains, nil
}

// writeDKIMTables generates the OpenDKIM key/signing/trust tables and makes
// the private keys readable by the opendkim group (root keeps ownership).
// writeDKIMTables, OpenDKIM anahtar/imzalama/güven tablolarını üretir ve
// özel anahtarları opendkim grubunca okunur yapar (sahiplik root'ta kalır).
func writeDKIMTables(ctx context.Context, domains []string, confPath string, conf []byte) error {
	if err := ensureDKIMStorageMigrated(); err != nil {
		return err
	}
	if err := secureMkdirAll(dkimStoreRoot, 0o750); err != nil {
		return fmt.Errorf("create DKIM store: %w", err)
	}
	if err := secureMkdirAll(opendkimTablesDir, 0o750); err != nil {
		return fmt.Errorf("create OpenDKIM table directory: %w", err)
	}
	if err := secureMkdirAll(dkimBaseDir, 0o750); err != nil {
		return fmt.Errorf("create DKIM key directory: %w", err)
	}
	// The whole directory chain must be traversable by opendkim, not just the
	// key file — a parent it cannot enter blocks the key silently. The store
	// root is root:opendkim, and everything above it (/var, /var/lib) is
	// world-traversable, so opendkim gets there through its own group and the
	// celikpanel group membership the old layout required is now removed.
	// Tüm dizin zinciri opendkim'ce geçilebilir olmalı, yalnız anahtar dosyası
	// değil — giremediği bir üst dizin anahtarı sessizce keser. Depo kökü
	// root:opendkim'dir ve üstündeki her şey (/var, /var/lib) herkesçe
	// geçilebilirdir; dolayısıyla opendkim oraya kendi grubu üzerinden ulaşır ve
	// eski düzenin gerektirdiği celikpanel grup üyeliği artık kaldırılır.
	dropOpenDKIMFromPanelGroup(ctx)
	opendkimGroup, err := user.LookupGroup("opendkim")
	if err != nil {
		return fmt.Errorf("look up opendkim group: %w", err)
	}
	opendkimGID, err := strconv.Atoi(opendkimGroup.Gid)
	if err != nil {
		return fmt.Errorf("parse opendkim group id %q: %w", opendkimGroup.Gid, err)
	}
	if err := secureSetMailDirectoryMetadata(dkimStoreRoot, 0o750, 0, opendkimGID); err != nil {
		return err
	}
	if err := secureSetMailDirectoryMetadata(dkimBaseDir, 0o750, 0, opendkimGID); err != nil {
		return err
	}
	// The tables name every key path and every signing domain. They are not
	// secrets, but they are not the world's business either, and the store root
	// is already group-scoped — so they follow the same rule rather than
	// staying 0755 out of habit.
	// Tablolar her anahtar yolunu ve her imzalama alan adını adlandırır. Sır
	// değildirler ama herkesin işi de değildir; depo kökü zaten grup kapsamlıdır
	// — bu yüzden alışkanlıktan 0755 kalmak yerine aynı kurala uyarlar.
	if err := secureSetMailDirectoryMetadata(opendkimTablesDir, 0o750, 0, opendkimGID); err != nil {
		return err
	}
	for _, d := range domains {
		key, err := dkimKeyPath(d, signingSelector)
		if err != nil {
			return fmt.Errorf("invalid DKIM domain %q: %w", d, err)
		}
		// OpenDKIM drops to its own user; give the group read access.
		// OpenDKIM kendi kullanıcısına düşer; gruba okuma izni ver.
		if err := secureSetMailFileMetadata(key, 0o640, 0, opendkimGID); err != nil {
			return fmt.Errorf("secure DKIM private key for %s: %w", d, err)
		}
		if err := secureSetMailDirectoryMetadata(filepath.Dir(key), 0o750, 0, opendkimGID); err != nil {
			return fmt.Errorf("secure DKIM key directory for %s: %w", d, err)
		}
	}
	trusted := "127.0.0.1\n::1\nlocalhost\n"
	tables := []string{
		filepath.Join(opendkimTablesDir, "keytable"),
		filepath.Join(opendkimTablesDir, "signingtable"),
		filepath.Join(opendkimTablesDir, "trustedhosts"),
	}
	// Lines the owner added to the tables are carried over, not dropped
	// (30 Oct 2026, D-022): only CelikPanel's own lines are regenerated.
	// Sahibin tablolara eklediği satırlar korunur; yalnız CelikPanel'inkiler
	// yeniden üretilir.
	existingKeys, _, err := readOptionalDKIMTable(tables[0])
	if err != nil {
		return err
	}
	existingSigning, _, err := readOptionalDKIMTable(tables[1])
	if err != nil {
		return err
	}
	kt, st, ownerLines, err := renderDKIMTables(existingKeys, existingSigning, domains)
	if err != nil {
		return err
	}
	if ownerLines > 0 {
		log.Printf("[dkim] kept %d line(s) the owner added to the OpenDKIM tables in %s", ownerLines, opendkimTablesDir)
	}
	// The tables belong to the opendkim group, like the keys: Arch's unit
	// starts opendkim as its own user (Debian's starts it as root and drops
	// privileges after reading them), so root:celikpanel 0640 tables stopped
	// it with "dkimf_db_open(): Permission denied" (Arch VM, 2026-10-30).
	// Tablolar, anahtarlar gibi opendkim grubuna aittir.
	tablesToGroup := func() (func() error, error) {
		for _, path := range tables {
			if err := secureSetMailFileMetadata(path, 0o640, 0, opendkimGID); err != nil {
				return nil, fmt.Errorf("give the OpenDKIM table %s to the opendkim group: %w", path, err)
			}
		}
		return nil, nil
	}
	writes := []mailFileWrite{
		{path: tables[0], content: kt, mode: 0o640},
		{path: tables[1], content: st, mode: 0o640},
		{path: tables[2], content: []byte(trusted), mode: 0o640},
	}
	// conf nil: the owner's opendkim.conf, kept as it is.
	if conf != nil {
		writes = append(writes, mailFileWrite{path: confPath, content: conf, mode: 0o644})
	}
	return applyMailFileMutation(ctx, writes, nil, tablesToGroup)
}
