package transport

type VPNKeysResponse struct {
	PrivateKey   string `json:"private_key"`
	PublicKey    string `json:"public_key"`
	PresharedKey string `json:"preshared_key"`
	Error        string `json:"error,omitempty"`
}

type SetupVPNRequest struct {
	ServiceMutationBinding
	Port int `json:"port"`
}

type SetupVPNResponse struct {
	Created bool   `json:"created"`
	Detail  string `json:"detail,omitempty"`
	Error   string `json:"error,omitempty"`
	// HostRestartRequired is set only on the agent's structural proof that this
	// server is running a kernel whose module tree is gone, so it can load no
	// kernel module - and therefore no WireGuard - until it is restarted. It
	// exists so the panel can answer with the one action that fixes the server
	// instead of an opaque failure. R-055.
	// HostRestartRequired yalnizca, bu sunucunun modul agaci artik diskte
	// olmayan bir cekirdekle calistiginin yapisal olarak kanitlandigi durumda
	// ayarlanir. R-055.
	HostRestartRequired bool `json:"host_restart_required,omitempty"`
}

type VPNPeerSpec struct {
	PublicKey    string `json:"public_key"`
	PresharedKey string `json:"preshared_key"`
	IP           string `json:"ip"`
}

type SyncVPNPeersRequest struct {
	ServiceMutationBinding
	DesiredGeneration int64         `json:"desired_generation"`
	Peers             []VPNPeerSpec `json:"peers"`
}

type SyncVPNPeersResponse struct {
	Applied           bool   `json:"applied"`
	AppliedGeneration int64  `json:"applied_generation"`
	Error             string `json:"error,omitempty"`
	// HostRestartRequired carries the same structural proof as the setup
	// response above, for the same reason. R-055.
	// HostRestartRequired, yukaridaki kurulum yanitiyla ayni yapisal kaniti
	// tasir. R-055.
	HostRestartRequired bool `json:"host_restart_required,omitempty"`
	// NotConfigured is set only on the agent's structural proof that there is
	// no VPN server on this host at all: the configuration the sync would
	// amend does not exist. It is not set for a configuration that exists and
	// could not be read, which is a different fault with a different answer.
	// It exists so the panel can say what is wrong and what to do first
	// instead of answering with an opaque 500. R-058.
	// NotConfigured yalnizca, bu makinede hic VPN sunucusu olmadiginin yapisal
	// kaniti uzerine ayarlanir: esitlemenin degistirecegi yapilandirma yoktur.
	// Var olup okunamayan bir yapilandirma icin ayarlanmaz; o baska bir
	// arizadir ve baska bir yaniti vardir. R-058.
	NotConfigured bool `json:"not_configured,omitempty"`
}

type VPNPeerStat struct {
	PublicKey     string `json:"public_key"`
	LastHandshake int64  `json:"last_handshake"`
	RxBytes       int64  `json:"rx_bytes"`
	TxBytes       int64  `json:"tx_bytes"`
}

type VPNStatusResponse struct {
	Installed       bool          `json:"installed"`
	Configured      bool          `json:"configured"`
	Running         bool          `json:"running"`
	ServerPublicKey string        `json:"server_public_key,omitempty"`
	Port            int           `json:"port,omitempty"`
	Endpoint        string        `json:"endpoint,omitempty"`
	Peers           []VPNPeerStat `json:"peers,omitempty"`
	Error           string        `json:"error,omitempty"`
	// ForwardFilter is what a read of the VPN's nftables table says of the
	// filter (8 December 2026): VPNForwardFilterSeen (the running table holds
	// the current filter), VPNForwardFilterNotSeen (it does not, or the VPN
	// interface is up without the table), VPNForwardFilterChanged (second
	// fix round: the table holds the filter's chains, but changed from what
	// CelikPanel loaded: the owner's live change), or empty when the VPN is
	// not running or nothing could be read. An earlier Agent leaves it empty.
	ForwardFilter string `json:"forward_filter,omitempty"`
	// ForwardFilterConfig is what a read of the configuration says of the
	// filter line (first fix round, 10 December 2026): VPNForwardFilterSeen
	// (the configuration holds the current line), VPNForwardFilterNotSeen
	// (CelikPanel's VPN without it; ForwardFilterLine is the line to add) or
	// VPNForwardFilterConfigForeign (a WireGuard configuration with no marker
	// of CelikPanel at all). Empty: no configuration, one that could not be
	// read, or an earlier Agent.
	ForwardFilterConfig string `json:"forward_filter_config,omitempty"`
	ForwardFilterLine   string `json:"forward_filter_line,omitempty"`
}

// The VPN rules guard's states (alpha.165; cmd/agent/vpn_rules_guard.go),
// what the Agent reads of the guard where it is shown (the filter's step and
// Agent.VPNRulesGuardV1). An empty state (an earlier Agent, an answer kept
// from alpha.164, no CelikPanel VPN) says nothing of a guard and is never
// read as on.
const (
	// VPNRulesGuardOn: its three files are CelikPanel's, its timer runs
	// now, and its own last finding is not a failure: the rules come back by
	// themselves.
	VPNRulesGuardOn = "on"
	// VPNRulesGuardCouldNot: in place and its timer running, but its last finding is
	// that nft did not take a line, or the rules or the configuration could
	// not be read (or the finding itself could not be read).
	VPNRulesGuardCouldNot = "could_not"
	// VPNRulesGuardLeft: in place and its timer running; the configuration does not
	// hold the exact line the guard carries, or only part of the VPN's rules
	// is loaded, so the guard leaves them as they are.
	VPNRulesGuardLeft = "left"
	// VPNRulesGuardNotPlaced: no guard file and no record yet: the filter's
	// step has not put it in place since the update.
	VPNRulesGuardNotPlaced = "not_placed"
	// VPNRulesGuardPlacing: CelikPanel began putting it in place and did not
	// finish (its timer could not be turned on); the step tries again.
	VPNRulesGuardPlacing = "placing"
	// VPNRulesGuardOff: CelikPanel turned its timer on once, and it is now
	// not running (disabled, stopped, or both) or masked on the server.
	VPNRulesGuardOff = "off"
	// VPNRulesGuardRemoved: a guard file was removed on the server after
	// CelikPanel put the guard in place; it is not written again.
	VPNRulesGuardRemoved = "removed"
	// VPNRulesGuardChanged: a guard file was changed on the server; it is
	// kept as it is, and the Agent's log names it.
	VPNRulesGuardChanged = "changed"
	// VPNRulesGuardRecordLost: the Agent's record of the guard is missing or
	// cannot be read while some of its files are there; nothing is written.
	VPNRulesGuardRecordLost = "record_lost"
)

// VPNRulesGuardStates are every state the Agent answers.
func VPNRulesGuardStates() []string {
	return []string{VPNRulesGuardOn, VPNRulesGuardCouldNot, VPNRulesGuardLeft, VPNRulesGuardNotPlaced,
		VPNRulesGuardPlacing, VPNRulesGuardOff, VPNRulesGuardRemoved, VPNRulesGuardChanged, VPNRulesGuardRecordLost}
}

// VPNRulesGuardResponse is Agent.VPNRulesGuardV1's answer (a read only):
// the guard's state, empty where the configuration holds no line of
// CelikPanel's (no guard concerns it) or it could not be read.
type VPNRulesGuardResponse struct {
	State string `json:"state,omitempty"`
}

// The VPN's filter (8 December 2026; cmd/agent/vpn_forward_filter.go,
// docs/VPN.md): a packet that arrives on the VPN interface is forwarded only
// to a public address of another machine; nothing on this server but root
// opens a connection to a device; a device reaches no service on the
// server's private addresses.
const (
	VPNForwardFilterSeen          = "on"
	VPNForwardFilterNotSeen       = "off"
	VPNForwardFilterChanged       = "changed"
	VPNForwardFilterConfigForeign = "foreign"
)

// VPNForwardFilterRequest is Agent.VPNForwardFilterV1's request: the step
// that brings the filter to a server that already runs the VPN, run by the
// Panel once after its start in its own job (vpn_forward_filter).
type VPNForwardFilterRequest struct {
	ServiceMutationBinding
}

// The step's answers.
const (
	// VPNForwardFilterNone: no CelikPanel VPN configuration on this server.
	VPNForwardFilterNone = "none"
	// VPNForwardFilterFiltered: the configuration and the running table
	// already hold the filter; nothing was changed. Part owner (second fix
	// round): the configuration is the owner's own, holding the current line
	// as CelikPanel asked; Filtered and Unloaded then speak of that line.
	VPNForwardFilterFiltered = "filtered"
	// VPNForwardFilterApplied: the step added the filter (to the running
	// table without taking the interface down, and to the configuration).
	VPNForwardFilterApplied = "applied"
	// VPNForwardFilterOwnerChanged: the configuration (config), the running
	// table (table) or the configuration's permissions (permissions) are not
	// what CelikPanel set, the owner removed the line CelikPanel had written
	// (removed), or (second fix round) the configuration holds the current
	// line but the running filter's chains were changed (live: the owner's
	// live change, which a restart of the VPN discards); nothing was changed.
	VPNForwardFilterOwnerChanged = "owner_changed"
	// VPNForwardFilterFailed: the step could not finish (Part: read,
	// interface, table, apply, verify, write; record: the Agent's record of
	// the line could not be written; restarting: the VPN was restarting, the
	// result is not known and the Panel tries again); the VPN keeps running
	// as it was.
	VPNForwardFilterFailed = "failed"
	// VPNForwardFilterUnloaded: the configuration holds the line, but the
	// running VPN's rules are not loaded with it (a firewall service that
	// cleared every table, or a restart that raced the step); restarting the
	// VPN loads them again.
	VPNForwardFilterUnloaded = "unloaded"
	// VPNForwardFilterUnknown: kept by the Panel when the step could not run
	// after its attempts while a read says CelikPanel's VPN runs without the
	// filter; answered by the Agent (Part record, second fix round) when its
	// record of the line cannot be read, so it cannot tell a line its owner
	// removed from one never written (Detail names the file); nothing was
	// changed.
	VPNForwardFilterUnknown = "unknown"
)

// VPNForwardFilterResponse is the step's answer. Line is the exact
// configuration line that holds the filter (for the Problems now line;
// empty when it could not be known), Part names where an owner change or a
// failure was found.
type VPNForwardFilterResponse struct {
	State     string `json:"state,omitempty"`
	Part      string `json:"part,omitempty"`
	Line      string `json:"line,omitempty"`
	Detail    string `json:"detail,omitempty"`
	CheckedAt string `json:"checked_at,omitempty"`
	Error     string `json:"error,omitempty"`
	// Guard is the VPN rules guard's state (alpha.165; one of
	// VPNRulesGuardStates): from the step after it put the guard in place,
	// and kept by the Panel beside an "unloaded" answer from the latest read;
	// empty when nothing concerned it (no CelikPanel line in the
	// configuration, nothing could be read, an earlier Agent).
	Guard string `json:"guard,omitempty"`
}
