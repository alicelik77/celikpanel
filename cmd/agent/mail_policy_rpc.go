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
//
// Each is read twice (fix round 1, measured on Debian 13 and Ubuntu 26.04):
// `postconf -h` prints it as main.cf holds it, `postconf -xh` as Postfix uses
// it, with $name expanded ($virtual_mailbox_limit, ${message_size_limit},
// ${name:default}). -xh answered wherever -h did; an expression that names an
// undefined parameter expands to nothing (with a warning on stderr). Postfix's
// agents refuse a value that is not a whole number ("bad numerical
// configuration": 50M, 60k, a word, nothing) and accept a negative one,
// which delivered as no limit.
//
// Only main.cf is read. A master.cf `-o virtual_mailbox_limit=...` on the
// virtual service, or `-o mailbox_size_limit=...` on local, overrides it for
// that agent (measured): a smaller one there stops the agent while this read
// says nothing, and a larger one there keeps it running while this read
// reports it stopped. `postconf -P` shows such an override.
// Tek posta dosyasını sınırlayan Postfix değerleri. Sıfır olmayan biri
// message_size_limit'ten küçükse Postfix'in virtual ve local teslim
// ajanları başlamaz ve posta kuyrukta bekler; `postfix check` bunu görmez.
// Politikayla okunurlar ama sürümüne girmezler. Her biri iki kez okunur:
// main.cf'teki yazılışıyla (-h) ve Postfix'in kullandığı değeriyle (-xh).
// Yalnız main.cf okunur; master.cf'teki -o bunu o ajan için geçersiz kılar.
var mailboxFileLimitParameters = []string{"virtual_mailbox_limit", "mailbox_size_limit"}

// mailboxFileLimit is one of them as main.cf holds it and as Postfix uses it.
// Known is false for a value Postfix refuses as a number.
// mailboxFileLimit, bunlardan birinin main.cf'teki ve Postfix'teki hâlidir.
type mailboxFileLimit struct {
	name    string
	written string
	value   int
	known   bool
}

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
	// fileLimits holds mailboxFileLimitParameters, in that order.
	fileLimits  []mailboxFileLimit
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
	native := mailPolicyNative{values: map[string]string{}}
	digest := sha256.New()
	for _, name := range mailPolicyParameters {
		value, err := readMailPolicyValue("-h", name)
		if err != nil {
			return mailPolicyNative{}, err
		}
		native.values[name] = value
		digest.Write([]byte(name))
		digest.Write([]byte{0})
		digest.Write([]byte(value))
		digest.Write([]byte{0})
	}
	// A limit Postfix refuses as a number is kept with known false: the read
	// names it and no save writes over it.
	// Postfix'in sayı olarak kabul etmediği sınır known=false ile tutulur.
	for _, name := range mailboxFileLimitParameters {
		written, err := readMailPolicyValue("-h", name)
		if err != nil {
			return mailPolicyNative{}, err
		}
		expanded, err := readMailPolicyValue("-xh", name)
		if err != nil {
			return mailPolicyNative{}, err
		}
		limit := mailboxFileLimit{name: name, written: written}
		limit.value, err = strconv.Atoi(expanded)
		limit.known = err == nil
		native.fileLimits = append(native.fileLimits, limit)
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
// line for it. flag is -h (as main.cf holds it) or -xh (expanded).
func readMailPolicyValue(flag, name string) (string, error) {
	out, err := mailPolicyPostconf(flag, name)
	if err != nil {
		log.Printf("mail policy: postconf %s %s failed: %s", flag, name, hostcmd.Diagnostic(out, err))
		return "", errMailPolicyUnreadable
	}
	if !strings.HasSuffix(string(out), "\n") {
		log.Printf("mail policy: postconf %s %s printed no value line", flag, name)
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
// message size, as Postfix uses them.
// mailboxFileLimitsBelow, bu mesaj boyutuyla teslimi durduran sınırları
// Postfix'in kullandığı değerle adlandırır.
func mailboxFileLimitsBelow(limits []mailboxFileLimit, size int) []string {
	var below []string
	for _, limit := range limits {
		if limit.known && mailboxFileLimitBlocks(limit.value, size) {
			below = append(below, limit.name)
		}
	}
	return below
}

// mailboxFileLimitsRefused names the limits Postfix refuses as a number.
// mailboxFileLimitsRefused, Postfix'in sayı olarak kabul etmediği sınırlardır.
func mailboxFileLimitsRefused(limits []mailboxFileLimit) []string {
	var refused []string
	for _, limit := range limits {
		if !limit.known {
			refused = append(refused, limit.name)
		}
	}
	return refused
}

// mailPolicyReference is the parameter a value names when it is nothing but
// one reference: $name, ${name} or $(name).
// mailPolicyReference, değer yalnız tek bir başvuruysa adlandırdığı ayardır.
func mailPolicyReference(written string) (string, bool) {
	name, ok := strings.CutPrefix(written, "$")
	if !ok {
		return "", false
	}
	if inner, braced := strings.CutPrefix(name, "{"); braced {
		name, ok = strings.CutSuffix(inner, "}")
	} else if inner, round := strings.CutPrefix(name, "("); round {
		name, ok = strings.CutSuffix(inner, ")")
	}
	if !ok || name == "" || strings.Trim(name, "abcdefghijklmnopqrstuvwxyz0123456789_") != "" {
		return "", false
	}
	return name, true
}

// planMailboxFileLimits is the raise that keeps the limits on one mailbox
// file at or above the message size a save leaves: each limit that would stop
// delivery is set to that size. A limit of 0 (no limit), or one that is
// already large enough, is the owner's value and stays (D-022); none is ever
// lowered.
//
// What a limit will be after the save is what Postfix will make of it:
//   - a value that is only $message_size_limit follows the size by itself,
//     and one that is only the other limit's name follows that limit after its
//     own raise, so neither is written (fix round 1: mailbox_size_limit =
//     $virtual_mailbox_limit is repaired by raising virtual_mailbox_limit);
//   - any other expression keeps what it expands to now; when that stops
//     delivery the number is written over the owner's expression, and the
//     raise names the expression it replaced (Raised.From);
//   - a value Postfix refuses as a number is left as written: it stops the
//     agent whatever the size, the panel does not know what was meant, and the
//     read names it for the server owner. It does not stop the raise of the
//     other limit, and it never refuses a save.
//
// planMailboxFileLimits, kaydın bıraktığı mesaj boyutunun altında kalan her
// sınırı o boyuta yükseltir; 0 ya da yeterince büyük sınır sahibinindir ve
// kalır, hiçbiri düşürülmez. Yalnız $message_size_limit olan değer boyutu,
// yalnız öteki sınırın adı olan değer o sınırı kendiliğinden izler; başka bir
// ifade yerine sayı yazılırsa bu söylenir; Postfix'in sayı saymadığı değer
// olduğu gibi kalır ve okumada adlandırılır.
func planMailboxFileLimits(limits []mailboxFileLimit, size int) (assignments []string, raised []transport.MailPolicyRaise) {
	after := map[string]int{"message_size_limit": size}
	names := map[string]bool{}
	for _, limit := range limits {
		names[limit.name] = true
	}
	// A limit that names the other one comes after it.
	// Ötekini adlandıran sınır ondan sonra gelir.
	ordered := make([]mailboxFileLimit, 0, len(limits))
	var following []mailboxFileLimit
	for _, limit := range limits {
		if ref, ok := mailPolicyReference(limit.written); ok && names[ref] {
			following = append(following, limit)
		} else {
			ordered = append(ordered, limit)
		}
	}
	for _, limit := range append(ordered, following...) {
		if !limit.known {
			continue
		}
		effective := limit.value
		if ref, ok := mailPolicyReference(limit.written); ok {
			if value, set := after[ref]; set {
				effective = value
			}
		}
		if mailboxFileLimitBlocks(effective, size) {
			assignments = append(assignments, limit.name+"="+strconv.Itoa(size))
			raised = append(raised, transport.MailPolicyRaise{Name: limit.name, From: limit.written, FromBytes: limit.value, To: size})
			effective = size
		}
		after[limit.name] = effective
	}
	return assignments, raised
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
	// A limit the repair raises comes first; one only the server owner can
	// correct is named once none is left.
	// Onarımın yükselttiği sınır önce gelir; yalnız sunucu sahibinin
	// düzeltebileceği sınır, o kalmayınca adlandırılır.
	if below := mailboxFileLimitsBelow(n.fileLimits, n.sizeBytes); len(below) > 0 {
		policy.DeliveryBlocked, policy.BlockedBy = transport.MailPolicyBlockedFileLimit, below
	} else if refused := mailboxFileLimitsRefused(n.fileLimits); len(refused) > 0 {
		policy.DeliveryBlocked, policy.BlockedBy = transport.MailPolicyBlockedFileLimitInvalid, refused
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
	var raised []transport.MailPolicyRaise
	if follow {
		var raise []string
		raise, raised = planMailboxFileLimits(native.fileLimits, size)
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
			Raised:    raised,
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
	resp.Raised = raised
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
