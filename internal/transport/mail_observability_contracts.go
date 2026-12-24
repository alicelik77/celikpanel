package transport

type DKIMStatusRequest struct {
	Domain   string `json:"domain"`
	Selector string `json:"selector"`
}

type DKIMStatusResponse struct {
	HasKey           bool   `json:"has_key"`
	PublicKeyB64     string `json:"public_key_b64"`
	SigningInstalled bool   `json:"signing_installed"`
	// Signed: the domain is in the OpenDKIM signing table CelikPanel writes,
	// so its mail is signed while OpenDKIM runs (30 Oct 2026).
	// Signed: alan adı CelikPanel'in yazdığı OpenDKIM imzalama tablosunda.
	Signed bool   `json:"signed"`
	Error  string `json:"error,omitempty"`
}

type DKIMEnsureRequest struct {
	Domain   string `json:"domain"`
	Selector string `json:"selector"`
}

type DKIMEnsureResponse struct {
	Created      bool   `json:"created"`
	PublicKeyB64 string `json:"public_key_b64"`
	Error        string `json:"error,omitempty"`
}

// DKIMRemoveRequest asks the Agent to remove the DKIM key CelikPanel made for
// a domain that is being deleted (30 Oct 2026). A key CelikPanel did not make
// is kept and named.
// DKIMRemoveRequest: silinen alan adı için CelikPanel'in ürettiği DKIM
// anahtarını kaldırır; CelikPanel'in üretmediği anahtar korunur ve bildirilir.
type DKIMRemoveRequest struct {
	ExpectedBuildCommit string `json:"expected_build_commit"`
	Domain              string `json:"domain"`
	Selector            string `json:"selector"`
}

type DKIMRemoveResponse struct {
	// Removed: CelikPanel's key and its origin record were removed now.
	Removed bool `json:"removed"`
	// Absent: there was no key for the domain.
	Absent bool `json:"absent"`
	// KeptKey is the path of a key kept because CelikPanel did not make it
	// (no matching origin record: placed by the owner, or made by a release
	// before 30 Oct 2026).
	KeptKey string `json:"kept_key,omitempty"`
	// OwnerTableLines are lines in CelikPanel's OpenDKIM key or signing
	// table that name the domain but were not written by CelikPanel; they
	// are kept.
	OwnerTableLines []string `json:"owner_table_lines,omitempty"`
	// SigningConfigured: CelikPanel's OpenDKIM signing table exists on this
	// host, so the caller regenerates it (ConfigureDKIMSigning) after a
	// removal.
	SigningConfigured bool   `json:"signing_configured"`
	Error             string `json:"error,omitempty"`
}

type MailPolicy struct {
	MessageSizeMB     int      `json:"message_size_mb"`
	DNSBLZones        []string `json:"dnsbl_zones"`
	OutboundRateLimit int      `json:"outbound_rate_limit"`
	// ConnectionLimit (alpha.128, G30): smtpd_client_connection_count_limit,
	// the connections one client may hold open at once (0 = no limit). A
	// write without it leaves the server's value as it is.
	ConnectionLimit *int `json:"connection_limit,omitempty"`
	// Version identifies the exact Postfix values this policy was read from.
	// A read returns it and a write carries it back (8 Oct 2026); a write
	// without it, or with one that no longer matches, changes nothing.
	// Version, bu politikanın okunduğu Postfix değerlerini tanımlar. Okuma onu
	// döndürür, yazma geri taşır; yoksa ya da eşleşmiyorsa hiçbir şey değişmez.
	Version string `json:"version,omitempty"`
	// DNSBLLocked is set on a read when the Panel will not rewrite the
	// recipient restrictions found on the server (a MailPolicyLock* value).
	// The DNSBL setting is then read-only; size and rate stay editable.
	// DNSBLLocked, Panel sunucudaki alıcı kısıtlarını yeniden yazmayacaksa
	// okumada dolar. DNSBL ayarı salt okunur olur; boyut ve hız düzenlenebilir.
	DNSBLLocked string `json:"dnsbl_locked,omitempty"`
	// DeliveryBlocked is set on a read when Postfix cannot deliver to the
	// mailboxes on this server (a MailPolicyBlocked* value, 19 Dec 2026);
	// BlockedBy names the Postfix parameters that cause it. Additive.
	// DeliveryBlocked, Postfix bu sunucudaki posta kutularına teslim
	// edemiyorsa okumada dolar; BlockedBy buna yol açan Postfix ayarlarıdır.
	DeliveryBlocked string   `json:"delivery_blocked,omitempty"`
	BlockedBy       []string `json:"blocked_by,omitempty"`
	// RepairDelivery, on a write, raises the limits on one mailbox file to
	// the message size the save leaves, also when the size itself does not
	// change: the screen's repair of DeliveryBlocked (19 Dec 2026).
	// RepairDelivery, yazmada tek posta dosyası sınırlarını kaydın bıraktığı
	// mesaj boyutuna yükseltir; boyut değişmese de.
	RepairDelivery bool `json:"repair_delivery,omitempty"`
}

// Why Postfix cannot deliver to the mailboxes on this server
// (MailPolicy.DeliveryBlocked).
// Postfix'in bu sunucudaki posta kutularına neden teslim edemediği.
const (
	// The largest message is above a non-zero limit on one mailbox file
	// (virtual_mailbox_limit, mailbox_size_limit). Postfix's virtual and
	// local delivery agents then refuse to start ("fatal: configuration
	// error: virtual_mailbox_limit is smaller than message_size_limit"),
	// and mail for them waits in the queue. `postfix check` does not see it.
	MailPolicyBlockedFileLimit = "mailbox_file_limit"
	// A limit on one mailbox file is a value Postfix refuses as a number (a
	// unit such as 50M, a word, or an expression that names nothing);
	// Postfix's delivery agent then stops with "bad numerical configuration".
	// Measured on Debian 13 and Ubuntu 26.04 (19 Dec 2026). The panel does
	// not know what was meant, so the server owner corrects it.
	// Tek posta dosyası sınırı Postfix'in sayı olarak kabul etmediği bir
	// değerdir; teslim ajanı durur. Sunucu sahibi düzeltir.
	MailPolicyBlockedFileLimitInvalid = "mailbox_file_limit_invalid"
)

// Mail policy refusal codes, carried in MailPolicyResponse.Code. The Panel
// turns each into its typed HTTP answer. Error stays a fixed sentence and
// never carries postconf output.
// Posta politikası ret kodları; MailPolicyResponse.Code içinde taşınır. Error
// sabit bir cümledir ve postconf çıktısı taşımaz.
const (
	// A Postfix value could not be read or understood: the state is unknown,
	// so nothing is offered as a setting and nothing is written.
	MailPolicyUnreadable = "mail_policy_unreadable"
	// The write carried no version, or one that no longer matches the server.
	MailPolicyVersionRequired = "mail_policy_version_required"
	MailPolicyChanged         = "mail_policy_changed"
	// A requested value is outside what the Panel writes; Reason names it.
	MailPolicyInvalid = "mail_policy_invalid"
	// The DNSBL change needs a rewrite of the recipient restrictions that the
	// Panel will not make; Reason is a MailPolicyLock* value.
	MailPolicyRestrictionsUnmanaged = "mail_policy_restrictions_unmanaged"
	// postconf refused the write; this request left main.cf as it was.
	MailPolicyWriteFailed = "mail_policy_write_failed"
	// The values were written to main.cf, and Postfix verifiably did not take
	// them: its own check refuses the configuration, its reload failed, or its
	// master stopped. Policy is what main.cf holds now, with its version; Stage
	// says which (a MailPolicyStage* value); Reason is the one line Postfix
	// said, bounded.
	// Değerler main.cf'e yazıldı ve Postfix'in onları almadığı doğrulandı.
	// Policy, main.cf'in şimdi tuttuğudur; Stage hangi adım olduğunu söyler.
	MailPolicyNotReloaded = "mail_policy_not_reloaded"
	// The values were written to main.cf, but whether Postfix took them could
	// not be established (a command could not be run or did not answer). Not
	// a verified failure and never a success (10 Oct 2026).
	// Değerler main.cf'e yazıldı, ancak Postfix'in onları alıp almadığı
	// belirlenemedi. Doğrulanmış hata değildir, başarı hiç değildir.
	MailPolicyReloadUnknown = "mail_policy_reload_unknown"
)

// Where a mail policy reload stopped (MailPolicyResponse.Stage).
// Posta politikası yeniden yüklemesinin durduğu adım.
const (
	// `postfix check` refuses main.cf or master.cf as they are now.
	MailPolicyStageCheck = "check"
	// `postfix reload` failed.
	MailPolicyStageReload = "reload"
	// The master was not running after the reload.
	MailPolicyStageVerify = "verify"
)

// What a successful mail policy write came to (MailPolicyResponse.Applied).
// Başarılı bir posta politikası yazısının sonucu.
const (
	// The running Postfix reloaded and is still running.
	MailPolicyAppliedReloaded = "reloaded"
	// Postfix is not running; it reads main.cf when it starts. It is not
	// started by a policy save.
	MailPolicyAppliedNotRunning = "not_running"
	// Nothing differed from the server, so nothing was written, and Postfix is
	// not running, so there was nothing to reload.
	MailPolicyAppliedUnchanged = "unchanged"
	// Nothing differed from the server, so nothing was written; the running
	// Postfix was reloaded all the same and is still running. This is what a
	// save comes to after the owner corrected main.cf following "not
	// reloaded" (10 Oct 2026).
	MailPolicyAppliedUnchangedReloaded = "unchanged_reloaded"
)

// Why the Panel will not rewrite smtpd_recipient_restrictions.
// Panel'in smtpd_recipient_restrictions değerini neden yeniden yazmadığı.
const (
	// The value refers to another parameter ($name); what that expands to is
	// not known from this value.
	MailPolicyLockVariable = "variable"
	// Unbalanced braces, or reject_rbl_client without a zone.
	MailPolicyLockMalformed = "malformed"
	// A list written by hand without both permit_mynetworks and
	// permit_sasl_authenticated: a DNSBL check could reject the owner's own
	// users, and the Panel does not add entries to a list it did not write.
	MailPolicyLockNoBaseline = "no_baseline"
	// The list ends with permit, reject or defer, so a DNSBL check added after
	// it would never run; its place is the owner's decision.
	MailPolicyLockTerminal = "terminal"
)

// Which requested value MailPolicyInvalid refused.
// MailPolicyInvalid'in reddettiği değer.
const (
	MailPolicyInvalidSize        = "message_size_mb"
	MailPolicyInvalidZone        = "dnsbl_zone"
	MailPolicyInvalidRate        = "outbound_rate_limit"
	MailPolicyInvalidConnections = "connection_limit"
)

// PostfixQueueUnreadable is the Agent's exact answer when the mail queue could
// not be read. The queue is then unknown; it is not an empty queue.
// PostfixQueueUnreadable, posta kuyruğu okunamadığında Agent'ın tam yanıtıdır.
const PostfixQueueUnreadable = "the mail queue could not be read; what it holds is unknown"

type MailPolicyResponse struct {
	Policy MailPolicy `json:"policy"`
	Error  string     `json:"error,omitempty"`
	// Code and Reason classify Error. Additive; empty from older Agents.
	// Code ve Reason, Error'ı sınıflandırır. Eklemelidir.
	Code   string `json:"code,omitempty"`
	Reason string `json:"reason,omitempty"`
	// Stage refines MailPolicyNotReloaded and MailPolicyReloadUnknown; Applied
	// says what a successful write came to. Additive (10 Oct 2026).
	// Stage, yeniden yükleme hatasını inceltir; Applied başarılı yazının
	// sonucudur. Eklemelidir.
	Stage   string `json:"stage,omitempty"`
	Applied string `json:"applied,omitempty"`
	// Unwritten is true on MailPolicyNotReloaded and MailPolicyReloadUnknown
	// when this request wrote nothing: main.cf already held the values, and
	// only the reload was asked of Postfix. Additive (10 Oct 2026).
	// Unwritten, bu istek hiçbir şey yazmadığında doğrudur: main.cf değerleri
	// zaten tutuyordu ve Postfix'ten yalnız yeniden yükleme istendi.
	Unwritten bool `json:"unwritten,omitempty"`
	// Raised names each limit on one mailbox file this write raised with the
	// message size, from what main.cf held to what it holds now (D-022: a
	// change of the owner's value is said). Empty when none was. Additive
	// (19 Dec 2026).
	// Raised, bu yazının mesaj boyutuyla birlikte yükselttiği her tek posta
	// dosyası sınırını, main.cf'in tuttuğu değerden şimdikine adlandırır.
	Raised []MailPolicyRaise `json:"raised,omitempty"`
}

// MailPolicyRaise is one limit on one mailbox file a save raised. From is
// the value as main.cf held it (a number, or an expression such as
// $my_limit), FromBytes what Postfix made of it, To the number written.
// MailPolicyRaise, bir kaydın yükselttiği tek posta dosyası sınırıdır.
type MailPolicyRaise struct {
	Name      string `json:"name"`
	From      string `json:"from"`
	FromBytes int    `json:"from_bytes"`
	To        int    `json:"to"`
}

type MailHealthResponse struct {
	ServerIP       string `json:"server_ip"`
	Myhostname     string `json:"myhostname"`
	HostnameFQDN   bool   `json:"hostname_fqdn"`
	PTR            string `json:"ptr"`
	FCrDNS         bool   `json:"fcrdns"`
	PTRAligned     bool   `json:"ptr_aligned"`
	TLSEnabled     bool   `json:"tls_enabled"`
	OutboundPort25 string `json:"outbound_port_25"`
	Error          string `json:"error,omitempty"`
	// Additive (2026-10-10): the outcome of the public DNS identity lookup
	// behind PTR, PTRAligned and FCrDNS. "looked_up": those fields are what the
	// resolvers answered (an empty PTR is a verified absence). "failed": no
	// resolver gave an answer, so the three fields say nothing, and
	// ReverseDNSLookupError carries the class (one of MailDNSLookupError*).
	// Empty: no lookup was made (no public address, a host name that cannot be
	// looked up) or an older Agent answered.
	// Ek alan: PTR/FCrDNS arkasindaki genel DNS sorgusunun sonucu; "failed"
	// iken bu alanlar bir sey soylemez (bilinmeyen bilinmeyen kalir).
	ReverseDNSLookup      string `json:"reverse_dns_lookup,omitempty"`
	ReverseDNSLookupError string `json:"reverse_dns_lookup_error,omitempty"`
	// Additive (2026-10-15): the public resolver whose reverse DNS answer PTR
	// is (its IP address), and whether the resolvers asked gave different
	// answers, as they do while a change made at the server provider spreads.
	// Set only when ReverseDNSLookup is "looked_up". Empty from an older Agent.
	// Ek alan: PTR yanitini veren genel cozumleyici ve cozumleyicilerin farkli
	// yanit verip vermedigi; eski Agent'ta bostur.
	ReverseDNSResolver          string `json:"reverse_dns_resolver,omitempty"`
	ReverseDNSResolversDisagree bool   `json:"reverse_dns_resolvers_disagree,omitempty"`
	// Additive (2026-12-23): every address mail can leave this server from (at
	// most one IPv4 and one IPv6), each with its own reverse DNS. An IPv6 entry
	// is there only when the mail server sends over IPv6 and has a public IPv6
	// address. Empty: an older Agent, or the mail server could not say; nothing
	// is then known about IPv6.
	// Ek alan: postanin bu sunucudan cikabilecegi her adres, kendi ters DNS'iyle.
	Addresses []MailSendingAddress `json:"addresses,omitempty"`
	// MailPortsIPv6 (additive, 2026-12-23): whether the mail services listen on
	// IPv6 wherever they listen (25, 465, 587, 993): MailPortsIPv6Listen,
	// MailPortsIPv6Missing, or empty when not known or from an older Agent.
	MailPortsIPv6 string `json:"mail_ports_ipv6,omitempty"`
}

const (
	MailPortsIPv6Listen  = "listen"
	MailPortsIPv6Missing = "missing"
)

// MailSendingAddress is one address mail can leave the server from.
type MailSendingAddress struct {
	Family string `json:"family"` // MailFamilyIPv4 or MailFamilyIPv6
	IP     string `json:"ip"`
	// Lookup, LookupError, PTR and PTRAligned: as ReverseDNSLookup,
	// ReverseDNSLookupError, PTR and PTRAligned above, for this address.
	Lookup      string `json:"lookup,omitempty"`
	LookupError string `json:"lookup_error,omitempty"`
	PTR         string `json:"ptr,omitempty"`
	PTRAligned  bool   `json:"ptr_aligned,omitempty"`
	// LeadsBack: whether the reverse name PTR itself has this address in
	// public DNS (MailNameLeads*). Empty when there is no PTR.
	LeadsBack string `json:"leads_back,omitempty"`
	// HostLookup and HostAddresses: the mail server's own name in public DNS,
	// for this family. MailDNSLookupFailed: no resolver answered.
	HostLookup    string   `json:"host_lookup,omitempty"`
	HostAddresses []string `json:"host_addresses,omitempty"`
}

const (
	MailFamilyIPv4 = "ipv4"
	MailFamilyIPv6 = "ipv6"

	MailNameLeadsBack      = "yes"
	MailNameLeadsElsewhere = "no"
	MailNameLeadsUnknown   = "unknown"
)

const (
	MailDNSLookupDone   = "looked_up"
	MailDNSLookupFailed = "failed"

	MailDNSLookupErrorTimeout    = "timeout"
	MailDNSLookupErrorNoResolver = "no_resolver"
	MailDNSLookupErrorRefused    = "refused"
	MailDNSLookupErrorOther      = "other"
)

// RBLResult is one blocklist's answer about the server's sending address.
//
// Additive (alpha.133): Outcome, Reason and Sublists. Before alpha.133 the
// Agent read ANY address answer as "listed", so a list refusing the question
// (Spamhaus answers 127.255.255.254 to queries that come through a public
// resolver) was shown as a listing. A current Agent always sets Outcome and
// sets Listed only for an answer the list documents as a listing. An older
// Agent sends neither new field; its Listed cannot tell a refusal from a
// listing (nor its false a failed lookup from "not listed"), so the Panel
// says such an answer could not be checked (RBLReasonOlderAgent). An older
// Panel ignores the new fields and reads Listed, which a current Agent keeps
// truthful: a refusal is never true.
//
// Ek alanlar (alpha.133): Outcome, Reason, Sublists. Eski Agent her adres
// yanitini "listede" sayardi; guncel Agent Listed'i yalniz listenin belgeledigi
// listeleme yanitinda true yapar. Eski Agent'in yaniti panelde "denetlenemedi"
// sayilir; eski Panel yeni alanlari yok sayar.
type RBLResult struct {
	Zone   string `json:"zone"`
	Listed bool   `json:"listed"`
	Detail string `json:"detail,omitempty"`
	// Outcome: RBLListed, RBLNotListed or RBLNotChecked. Empty from an
	// Agent older than alpha.133.
	Outcome string `json:"outcome,omitempty"`
	// Reason: why a list could not be checked (RBLReason*); set only with
	// RBLNotChecked.
	Reason string `json:"reason,omitempty"`
	// Sublists: for a listing on a combined list, the documented parts it
	// came from (Spamhaus ZEN: "sbl", "css", "xbl", "pbl"). "pbl" is a
	// policy entry for an address range, not a spam report.
	Sublists []string `json:"sublists,omitempty"`
}

const (
	RBLListed     = "listed"
	RBLNotListed  = "not_listed"
	RBLNotChecked = "not_checked"

	// The list refused the question because it came through a public DNS
	// resolver (Spamhaus 127.255.255.254).
	RBLReasonPublicResolver = "public_resolver"
	// The list refused the question because of the resolver's query volume
	// (Spamhaus 127.255.255.255).
	RBLReasonTooManyQueries = "too_many_queries"
	// The list answered with an address it does not document as a listing.
	RBLReasonUnknownAnswer = "unknown_answer"
	// No answer: a DNS error or the lookup's time limit.
	RBLReasonLookupFailed = "lookup_failed"
	// Panel-side only: an Agent older than alpha.133 answered; its "listed"
	// may be a refusal.
	RBLReasonOlderAgent = "older_agent"
)

type CheckRBLResponse struct {
	IP      string      `json:"ip"`
	Results []RBLResult `json:"results"`
	Error   string      `json:"error,omitempty"`
}
