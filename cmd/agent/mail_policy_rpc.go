package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log"
	"os/exec"
	"strconv"
	"strings"
	"sync"

	"github.com/alicelik/celikpanel/internal/hostcmd"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Server-wide mail policy — the Plesk "server-wide mail settings" core:
// message size limit, DNSBL protection for incoming mail and an outgoing rate
// limit. These are the server owner's Postfix values, so (8 Oct 2026; D-022,
// D-024, D-025 invariants 1 and 2):
//
//   - a read that fails is an error, never zeros. Before this a failed
//     `postconf` read answered "0 MB, no DNSBL, no limit" with success, the
//     form filled itself with defaults and one Save wrote them to main.cf;
//   - a read returns a version of the exact values it saw, and a write must
//     carry it back. A write without it, or after the values changed on the
//     server, changes nothing;
//   - a write touches only the values that differ from the server's, in one
//     `postconf -e`, and never rebuilds the recipient restrictions (see
//     mail_policy_restrictions.go);
//   - every accepted save ends with the verified reload, also one that writes
//     nothing (10 Oct 2026). Postfix cannot be asked which values its running
//     master holds, and the Agent keeps no record of an earlier "not
//     reloaded", so a save cannot tell "already in effect" from "written
//     before and never taken". An owner who corrected main.cf after "not
//     reloaded" and presses Save gets the reload, or the reason again.
//
// Sunucu geneli posta politikası: mesaj boyutu sınırı, gelen posta için DNSBL
// koruması ve giden hız sınırı. Bunlar sunucu sahibinin Postfix değerleridir:
// başarısız okuma sıfır değil hatadır; okuma gördüğü değerlerin sürümünü
// döndürür ve yazma onu geri taşır; yazma yalnız sunucudakinden farklı olan
// değerlere dokunur ve alıcı kısıtlarını baştan kurmaz.

type MailPolicy = transport.MailPolicy

type MailPolicyResponse = transport.MailPolicyResponse

const (
	mailPolicyMebibyte  = 1024 * 1024
	mailPolicyMaxSizeMB = 200
	mailPolicyMaxRate   = 10000
	// alpha.128 (G30): Postfix's default is 50.
	mailPolicyMaxConnections = 1000
	mailPolicyRateUnit       = "60s"
	mailPolicyNotInstalled   = "postfix is not installed"
)

// The Postfix values the policy is read from, in the order the version is
// computed over.
// Politikanın okunduğu Postfix değerleri; sürüm bu sırayla hesaplanır.
var mailPolicyParameters = []string{
	"message_size_limit",
	"smtpd_recipient_restrictions",
	"smtpd_client_message_rate_limit",
	"anvil_rate_time_unit",
	// alpha.128 (G30): connections one client may hold at once.
	"smtpd_client_connection_count_limit",
}

// The Postfix values that cap one mailbox file (19 Dec 2026). Postfix's
// virtual and local delivery agents refuse to start when a non-zero one of
// them is smaller than message_size_limit ("fatal: configuration error:
// virtual_mailbox_limit is smaller than message_size_limit"); master then
// throttles the agent and every message for it waits in the queue. `postfix
// check` does not see it, so a save of 49 MB or more answered "applied" while
// hosted mail stopped (measured on Debian 13; Postfix's default for both is
// 51200000 bytes, Debian's and Ubuntu's main.cf sets mailbox_size_limit = 0).
// The waiting mail stays in the active queue; after a save that raises the
// limit, master's next retry of the throttled agent (every 60 s) delivers it,
// so no flush or restart is needed (measured: 3 s and 39 s after the reload).
// Mailbox quotas are Dovecot's; these two only cap a single file. They are
// read with the policy but are not part of its version: the page never shows
// or sends them, and a save computes their raise from its own pre-image
// under mailPolicyMu, never from what the page saw.
// Tek posta dosyasını sınırlayan Postfix değerleri. Sıfır olmayan biri
// message_size_limit'ten küçükse Postfix'in virtual ve local teslim
// ajanları başlamaz ve posta kuyrukta bekler; `postfix check` bunu görmez.
// Politikayla okunurlar ama sürümüne girmezler.
var mailboxFileLimitParameters = []string{"virtual_mailbox_limit", "mailbox_size_limit"}

// Swapped by tests. Production reads and writes through postconf and makes the
// running Postfix take the change through mail_service_verify.go: its own
// check, its own reload command, and a master that is still running afterwards.
// A stopped Postfix is left stopped. `systemctl reload-or-restart postfix` was
// the reload until 10 Oct 2026; on Ubuntu that unit is a wrapper whose job
// succeeds whatever happened to the daemon.
// Testlerde değiştirilir. Üretimde çalışan Postfix değişikliği kendi denetimi,
// kendi yeniden yükleme komutu ve sonrasında hâlâ çalışan ana süreçle alır.
var (
	mailPolicyLookPath = exec.LookPath
	mailPolicyPostconf = func(args ...string) ([]byte, error) {
		return exec.Command("postconf", args...).Output()
	}
	mailPolicyReload = func() (string, error) {
		return applyPostfixVerified(runMailTLSCommand, mailServiceReload)
	}
)

// mailPolicyMu makes read, compare and write one step for the Panel's own
// requests. An owner editing main.cf by hand at the same instant is outside it.
// mailPolicyMu, Panel'in kendi istekleri için oku-karşılaştır-yaz adımını tek
// adım yapar.
var mailPolicyMu sync.Mutex

var errMailPolicyUnreadable = errors.New("the current Postfix mail policy could not be read")

type mailPolicyNative struct {
	values map[string]string
	// fileLimits holds mailboxFileLimitParameters as postconf printed them.
	fileLimits  map[string]string
	sizeBytes   int
	rate        int
	connections int
	version     string
}

// readMailPolicyNative reads every value or none. A value is known only when
// postconf succeeded and printed a line for it; the two numbers must also be
// numbers. Anything else is an unknown state, logged here and reported as one
// fixed error.
// readMailPolicyNative ya bütün değerleri okur ya hiçbirini. Değer, yalnız
// postconf başarılı olup onun için bir satır yazdıysa bilinir.
func readMailPolicyNative() (mailPolicyNative, error) {
	native := mailPolicyNative{values: map[string]string{}, fileLimits: map[string]string{}}
	digest := sha256.New()
	for _, name := range mailPolicyParameters {
		value, err := readMailPolicyValue(name)
		if err != nil {
			return mailPolicyNative{}, err
		}
		native.values[name] = value
		digest.Write([]byte(name))
		digest.Write([]byte{0})
		digest.Write([]byte(value))
		digest.Write([]byte{0})
	}
	// A limit that is not a number is kept as printed: only a save that
	// must compare it with a size refuses (planMailboxFileLimits).
	// Sayı olmayan sınır olduğu gibi tutulur; yalnız onu bir boyutla
	// karşılaştırması gereken kayıt reddeder.
	for _, name := range mailboxFileLimitParameters {
		value, err := readMailPolicyValue(name)
		if err != nil {
			return mailPolicyNative{}, err
		}
		native.fileLimits[name] = value
	}
	var err error
	if native.sizeBytes, err = strconv.Atoi(native.values["message_size_limit"]); err != nil || native.sizeBytes < 0 {
		log.Printf("mail policy: message_size_limit is not a number")
		return mailPolicyNative{}, errMailPolicyUnreadable
	}
	if native.rate, err = strconv.Atoi(native.values["smtpd_client_message_rate_limit"]); err != nil || native.rate < 0 {
		log.Printf("mail policy: smtpd_client_message_rate_limit is not a number")
		return mailPolicyNative{}, errMailPolicyUnreadable
	}
	if native.connections, err = strconv.Atoi(native.values["smtpd_client_connection_count_limit"]); err != nil || native.connections < 0 {
		log.Printf("mail policy: smtpd_client_connection_count_limit is not a number")
		return mailPolicyNative{}, errMailPolicyUnreadable
	}
	native.version = "mp1-" + hex.EncodeToString(digest.Sum(nil))
	return native, nil
}

// readMailPolicyValue is one known value: postconf succeeded and printed a
// line for it.
func readMailPolicyValue(name string) (string, error) {
	out, err := mailPolicyPostconf("-h", name)
	if err != nil {
		log.Printf("mail policy: postconf -h %s failed: %s", name, hostcmd.Diagnostic(out, err))
		return "", errMailPolicyUnreadable
	}
	if !strings.HasSuffix(string(out), "\n") {
		log.Printf("mail policy: postconf -h %s printed no value line", name)
		return "", errMailPolicyUnreadable
	}
	return strings.TrimSpace(string(out)), nil
}

// mailboxFileLimitBlocks says whether a limit on one mailbox file stops
// Postfix's delivery agent with this message size, which is Postfix's own
// rule: a limit of 0 is no limit and never does; a non-zero one does when it
// is smaller than the message size, or when the message size is 0 (no limit).
// mailboxFileLimitBlocks, tek posta dosyası sınırının bu mesaj boyutuyla
// Postfix'in teslim ajanını durdurup durdurmadığını söyler (Postfix'in kuralı).
func mailboxFileLimitBlocks(limit, size int) bool {
	return limit > 0 && (size == 0 || limit < size)
}

// mailboxFileLimitsBelow names the limits that stop delivery with this
// message size. A limit that is not a number is not named: what it means to
// Postfix is not known from the value.
// mailboxFileLimitsBelow, bu mesaj boyutuyla teslimi durduran sınırları
// adlandırır. Sayı olmayan sınır adlandırılmaz.
func mailboxFileLimitsBelow(limits map[string]string, size int) []string {
	var below []string
	for _, name := range mailboxFileLimitParameters {
		if limit, err := strconv.Atoi(limits[name]); err == nil && mailboxFileLimitBlocks(limit, size) {
			below = append(below, name)
		}
	}
	return below
}

// planMailboxFileLimits is the raise that keeps the limits on one mailbox
// file at or above the message size a save leaves: each limit that would stop
// delivery is set to that size. A limit of 0 (no limit), or one that is
// already large enough, is the owner's value and stays (D-022); none is ever
// lowered. A limit that is not a number cannot be compared, so the plan names
// it as unknown and the save writes nothing.
// planMailboxFileLimits, kaydın bıraktığı mesaj boyutunun altında kalan her
// sınırı o boyuta yükseltir. 0 (sınırsız) ya da yeterince büyük sınır
// sahibinindir ve kalır; hiçbiri düşürülmez. Sayı olmayan sınır
// karşılaştırılamaz; kayıt hiçbir şey yazmaz.
func planMailboxFileLimits(limits map[string]string, size int) (assignments []string, unknown string) {
	for _, name := range mailboxFileLimitParameters {
		limit, err := strconv.Atoi(limits[name])
		if err != nil || limit < 0 {
			return nil, name
		}
		if mailboxFileLimitBlocks(limit, size) {
			assignments = append(assignments, name+"="+strconv.Itoa(size))
		}
	}
	return assignments, ""
}

func (n mailPolicyNative) policy() MailPolicy {
	restrictions := parseRecipientRestrictions(n.values["smtpd_recipient_restrictions"])
	zones := restrictions.zones
	if zones == nil {
		zones = []string{}
	}
	connections := n.connections
	policy := MailPolicy{
		MessageSizeMB:     n.sizeBytes / mailPolicyMebibyte,
		DNSBLZones:        zones,
		OutboundRateLimit: n.rate,
		ConnectionLimit:   &connections,
		Version:           n.version,
		DNSBLLocked:       restrictions.lock,
	}
	if below := mailboxFileLimitsBelow(n.fileLimits, n.sizeBytes); len(below) > 0 {
		policy.DeliveryBlocked, policy.BlockedBy = transport.MailPolicyBlockedFileLimit, below
	}
	return policy
}

func refuseMailPolicy(resp *MailPolicyResponse, code, reason, text string) error {
	*resp = MailPolicyResponse{Error: text, Code: code, Reason: reason}
	return nil
}

func (a *Agent) GetMailPolicy(_ *transport.Empty, resp *MailPolicyResponse) error {
	if _, err := mailPolicyLookPath("postconf"); err != nil {
		resp.Error = mailPolicyNotInstalled
		return nil
	}
	native, err := readMailPolicyNative()
	if err != nil {
		return refuseMailPolicy(resp, transport.MailPolicyUnreadable, "", err.Error())
	}
	resp.Policy = native.policy()
	return nil
}

func (a *Agent) SetMailPolicy(req *MailPolicy, resp *MailPolicyResponse) error {
	if _, err := mailPolicyLookPath("postconf"); err != nil {
		resp.Error = mailPolicyNotInstalled
		return nil
	}
	mailPolicyMu.Lock()
	defer mailPolicyMu.Unlock()

	// The pre-image comes first: a write is never built from a failed read.
	// Önce ön görüntü: başarısız okumadan asla yazı kurulmaz.
	native, err := readMailPolicyNative()
	if err != nil {
		return refuseMailPolicy(resp, transport.MailPolicyUnreadable, "", err.Error())
	}
	if req.Version == "" {
		return refuseMailPolicy(resp, transport.MailPolicyVersionRequired, "",
			"the mail policy request carried no version of the settings it was built from")
	}
	if req.Version != native.version {
		return refuseMailPolicy(resp, transport.MailPolicyChanged, "",
			"the Postfix mail policy is not the one the request was built from")
	}

	// Only what differs from the server is written, so a value the form
	// cannot express exactly (a limit that is not a whole number of MiB, a
	// larger rate the owner set) survives a save that did not change it.
	// Yalnız sunucudakinden farklı olan yazılır.
	var assignments []string
	// The message size the save leaves, and whether the limits on one
	// mailbox file must follow it: when the save writes a size, and when the
	// screen's repair asks for it without changing the size (19 Dec 2026).
	// The raise joins the same postconf as the size, so both are written or
	// neither is.
	// Kaydın bıraktığı mesaj boyutu ve tek posta dosyası sınırlarının onu
	// izleyip izlemeyeceği: kayıt bir boyut yazdığında ve ekrandaki onarım
	// boyutu değiştirmeden istediğinde. Yükseltme boyutla aynı postconf'a
	// girer; ikisi birlikte yazılır ya da hiçbiri.
	size, follow := native.sizeBytes, req.RepairDelivery
	if req.MessageSizeMB != native.sizeBytes/mailPolicyMebibyte {
		if req.MessageSizeMB < 1 || req.MessageSizeMB > mailPolicyMaxSizeMB {
			return refuseMailPolicy(resp, transport.MailPolicyInvalid, transport.MailPolicyInvalidSize,
				"message_size_mb must be between 1 and 200")
		}
		size, follow = req.MessageSizeMB*mailPolicyMebibyte, true
		assignments = append(assignments, "message_size_limit="+strconv.Itoa(size))
	}
	if follow {
		raise, unknown := planMailboxFileLimits(native.fileLimits, size)
		if unknown != "" {
			log.Printf("mail policy: %s is not a number, so it cannot be compared with the message size", unknown)
			return refuseMailPolicy(resp, transport.MailPolicyUnreadable, "", errMailPolicyUnreadable.Error())
		}
		assignments = append(assignments, raise...)
	}

	var zones []string
	for _, zone := range req.DNSBLZones {
		zone = strings.ToLower(strings.TrimSpace(zone))
		if zone == "" {
			continue
		}
		if !validDNSBLZone(zone) {
			return refuseMailPolicy(resp, transport.MailPolicyInvalid, transport.MailPolicyInvalidZone,
				"a DNSBL zone is not a plain host name")
		}
		zones = append(zones, zone)
	}
	restrictions, changed, lock := planRecipientRestrictions(native.values["smtpd_recipient_restrictions"], zones)
	if lock != "" {
		return refuseMailPolicy(resp, transport.MailPolicyRestrictionsUnmanaged, lock,
			"the recipient restrictions on this server are not rewritten by the panel")
	}
	if changed {
		assignments = append(assignments, "smtpd_recipient_restrictions="+restrictions)
	}

	// Outbound rate: 0 leaves Postfix without a limit; a positive value caps
	// messages per minute per sending client, so the window is set with it.
	// Giden hız: 0 sınırsız bırakır; pozitif değer gönderen istemci başına
	// dakikadaki mesajı sınırlar, bu yüzden pencere onunla birlikte ayarlanır.
	if req.OutboundRateLimit != native.rate {
		if req.OutboundRateLimit < 0 || req.OutboundRateLimit > mailPolicyMaxRate {
			return refuseMailPolicy(resp, transport.MailPolicyInvalid, transport.MailPolicyInvalidRate,
				"outbound_rate_limit must be between 0 and 10000")
		}
		assignments = append(assignments, "smtpd_client_message_rate_limit="+strconv.Itoa(req.OutboundRateLimit))
		if req.OutboundRateLimit > 0 && native.values["anvil_rate_time_unit"] != mailPolicyRateUnit {
			assignments = append(assignments, "anvil_rate_time_unit="+mailPolicyRateUnit)
		}
	}

	// Connections one client may hold at once (alpha.128, G30); absent from
	// the request means "leave it".
	if req.ConnectionLimit != nil && *req.ConnectionLimit != native.connections {
		if *req.ConnectionLimit < 0 || *req.ConnectionLimit > mailPolicyMaxConnections {
			return refuseMailPolicy(resp, transport.MailPolicyInvalid, transport.MailPolicyInvalidConnections,
				"connection_limit must be between 0 and 1000")
		}
		assignments = append(assignments, "smtpd_client_connection_count_limit="+strconv.Itoa(*req.ConnectionLimit))
	}

	wrote := len(assignments) > 0
	if wrote {
		// One postconf edits main.cf once, so the save is whole or absent.
		// Tek postconf main.cf'i bir kez düzenler; kayıt ya tamdır ya yoktur.
		if out, err := mailPolicyPostconf(append([]string{"-e"}, assignments...)...); err != nil {
			log.Printf("mail policy: postconf -e failed: %s", hostcmd.Diagnostic(out, err))
			return refuseMailPolicy(resp, transport.MailPolicyWriteFailed, "",
				"the Postfix mail policy could not be written")
		}
	}
	// The verified reload follows every accepted save, also one that wrote
	// nothing (10 Oct 2026). Until then an unchanged save answered
	// "unchanged" without asking Postfix anything: after "not reloaded" the
	// owner corrected main.cf, pressed Save, and Postfix went on running the
	// settings from before. Whether a running master already holds the file
	// cannot be read from Postfix, and nothing here remembers the earlier
	// outcome, so the reload is asked for each time. It is Postfix's own check
	// and reload command; a stopped Postfix is still left stopped.
	// Doğrulanmış yeniden yükleme, hiçbir şey yazmayan kayıt dahil kabul edilen
	// her kaydı izler. Çalışan ana sürecin dosyayı zaten tutup tutmadığı
	// Postfix'ten okunamaz ve burada önceki sonuç hatırlanmaz; bu yüzden
	// yeniden yükleme her seferinde istenir. Durmuş Postfix yine durmuş kalır.
	applied, err := mailPolicyReload()
	if err != nil {
		// main.cf holds the values and Postfix was not seen to take them.
		// After a write that is a failure after a change, not something to
		// log and call saved (9 Oct 2026; D-024): the answer carries what is
		// written now, so the screen shows it. A refusal by Postfix's own
		// check, a reload that failed and a master that stopped are verified
		// failures; a command that could not be run or did not answer leaves
		// the outcome unknown, and is said as unknown. Unwritten says that
		// this request itself changed nothing in main.cf.
		// main.cf değerleri tutuyor ve Postfix'in onları aldığı görülmedi.
		// Yazıdan sonra bu, günlüğe yazıp "kaydedildi" denecek bir şey değil,
		// bir değişiklik sonrası hatadır; sonucu bilinmeyen durum da
		// bilinmeyen olarak söylenir. Unwritten, bu isteğin main.cf'te
		// hiçbir şeyi değiştirmediğini söyler.
		subject := "the mail policy was written to main.cf"
		if !wrote {
			subject = "the mail policy in main.cf was already the requested one"
		}
		log.Printf("mail policy: %s; the postfix reload failed: %v", subject, err)
		answer := MailPolicyResponse{
			Error:     subject + ", but Postfix could not be reloaded",
			Code:      transport.MailPolicyNotReloaded,
			Unwritten: !wrote,
		}
		var failure *mailServiceError
		if errors.As(err, &failure) {
			answer.Reason, answer.Stage = failure.detail, failure.stage
			if failure.unknown {
				answer.Code = transport.MailPolicyReloadUnknown
				answer.Error = subject + ", but whether Postfix took it could not be established"
			}
		} else {
			answer.Code = transport.MailPolicyReloadUnknown
			answer.Error = subject + ", but whether Postfix took it could not be established"
			answer.Reason = hostcmd.Bounded(strings.Join(strings.Fields(err.Error()), " "), 300)
		}
		if fresh, readErr := readMailPolicyNative(); readErr == nil {
			answer.Policy = fresh.policy()
		}
		*resp = answer
		return nil
	}
	switch {
	case wrote:
		resp.Applied = applied
	case applied == mailServiceReloaded:
		resp.Applied = transport.MailPolicyAppliedUnchangedReloaded
	default:
		// Nothing to write, and a stopped Postfix has nothing to reload.
		// Yazılacak bir şey yok; durmuş Postfix'in yeniden yükleyeceği de yok.
		resp.Applied = transport.MailPolicyAppliedUnchanged
	}

	// The answer is what the server holds now, with the version the next save
	// needs. If it cannot be read back the save still happened; the screen
	// reloads and reports the unreadable state itself.
	// Yanıt, sunucunun şimdi tuttuğu değerdir.
	if fresh, err := readMailPolicyNative(); err == nil {
		resp.Policy = fresh.policy()
	} else {
		resp.Policy = MailPolicy{
			MessageSizeMB: req.MessageSizeMB, DNSBLZones: zones, OutboundRateLimit: req.OutboundRateLimit,
		}
	}
	return nil
}
