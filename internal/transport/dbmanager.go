package transport

// The Agent's DBManager.* calls (docs/DBMANAGER-JOIN-DESIGN.md §D.5; slice
// S1). No Panel calls them in this build. An Agent that has them says so by
// code, never by text (fix round 1, B8): Agent.Version lists
// AgentCapabilityDBManagerV1. An Agent without it has neither the DBManager
// service nor the carried-program install kind; its answers ("unknown
// service", net/rpc's "can't find service") are never read for a code. The
// catalogue's Install and Remove of the tool answer their code in
// InstallServiceResponse.ErrorCode and UninstallServiceResponse.ErrorCode
// (DBManagerCode tells one of this family).

// AgentCapabilityDBManagerV1: this Agent offers the DBManager service and
// the carried-program install kind of the database tool.
const AgentCapabilityDBManagerV1 = "dbmanager_v1"

// DBManagerCode says whether an ErrorCode is one of the database tool's
// codes (the DBM_ family).
func DBManagerCode(code string) bool {
	return len(code) > len("DBM_") && code[:len("DBM_")] == "DBM_"
}

// DBManagerRequest names a subscription (Prepare, Stop, State); the other
// calls take none.
type DBManagerRequest struct {
	Subscription int64 `json:"subscription,omitempty"`
}

// The kinds of a DBManagerResponse's code (D-024).
const (
	DBManagerKindVerified     = "verified"
	DBManagerKindPrerequisite = "prerequisite"
	DBManagerKindUnknown      = "unknown"
)

// DBManagerEngine is one engine the Agent read on this server (Prepare
// step 6): MariaDB with the socket it is configured with, or one PostgreSQL
// cluster with its port.
type DBManagerEngine struct {
	Engine string `json:"engine"`
	// Socket is MariaDB's configured socket; SocketProblem says why the
	// instance cannot use it (missing, or under a path its sandbox hides).
	Socket        string `json:"socket,omitempty"`
	SocketProblem string `json:"socket_problem,omitempty"`
	Version       string `json:"version,omitempty"`
	Cluster       string `json:"cluster,omitempty"`
	Port          int    `json:"port,omitempty"`
	Online        bool   `json:"online,omitempty"`
	// Closed is the code that closes Open for this engine's databases ("" for
	// none): DBM_NO_MAIL_BLOCK on a PostgreSQL engine where the server cannot
	// hold the SMTP block (fix round 1 of part D, 11 December 2026).
	Closed string `json:"closed,omitempty"`
}

// DBManagerUnit is one unit's state as systemd shows it. Restarts is
// systemd's NRestarts (services only); Note says how a stop read it.
type DBManagerUnit struct {
	Unit        string `json:"unit"`
	LoadState   string `json:"load_state,omitempty"`
	ActiveState string `json:"active_state"`
	SubState    string `json:"sub_state"`
	Result      string `json:"result"`
	Restarts    string `json:"restarts,omitempty"`
	Note        string `json:"note,omitempty"`
}

// DBManagerFinding is one owner change or setting the reading found (§D.6).
type DBManagerFinding struct {
	Code     string `json:"code"`
	Unit     string `json:"unit,omitempty"`
	File     string `json:"file,omitempty"`
	Setting  string `json:"setting,omitempty"`
	Got      string `json:"got,omitempty"`
	Want     string `json:"want,omitempty"`
	Blocking bool   `json:"blocking,omitempty"`
}

// DBManagerFileState is one of the four files and what the seal rule says.
type DBManagerFileState struct {
	Path    string `json:"path"`
	State   string `json:"state"`
	Outcome string `json:"outcome,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// DBManagerResponse is every call's typed answer. OK false carries a code of
// §C.7's family and its kind; OK true carries no code and may still carry
// findings that do not close Open (State included: a tool that is not
// installed, or a state that could not be read, is OK false).
type DBManagerResponse struct {
	OK bool `json:"ok"`
	// Tool is the carried release of the tool (its version as the pin names
	// it) whose program Prepare had just found installed when it answered OK;
	// "" on every other answer and from an Agent before v0.1.0-beta.12.
	Tool    string            `json:"tool,omitempty"`
	Code    string            `json:"code,omitempty"`
	Kind    string            `json:"kind,omitempty"`
	Detail  string            `json:"detail,omitempty"`
	Engines []DBManagerEngine `json:"engines,omitempty"`
	// Found are the units as this call found them, before it stopped or
	// reset any (a failed unit's result and restarts are kept here before
	// reset-failed erases them); Units are the units after the call.
	Found    []DBManagerUnit      `json:"found,omitempty"`
	Units    []DBManagerUnit      `json:"units,omitempty"`
	Findings []DBManagerFinding   `json:"findings,omitempty"`
	Files    []DBManagerFileState `json:"files,omitempty"`
	// Probe is the address-rule probe's last result, ProbeProven its last
	// proven verdict ("" never proven), ProbeEvidence what it reached.
	Probe         string `json:"probe,omitempty"`
	ProbeProven   string `json:"probe_proven,omitempty"`
	ProbeEvidence string `json:"probe_evidence,omitempty"`
	// Owed is the work an earlier change of the tool's files still owes
	// ("reload", "stop_sockets", "stop_instances"), owed since OwedSince;
	// State answers it (fix round 2).
	Owed      []string `json:"owed,omitempty"`
	OwedSince string   `json:"owed_since,omitempty"`
	// NothingToRemove: Remove found nothing of the tool to stop or remove
	// and changed nothing (fix round 3); the catalogue then answers
	// MutationApplied false.
	NothingToRemove bool `json:"nothing_to_remove,omitempty"`
	// Prepare is State's answer, for a subscription, to "would Prepare
	// refuse now on what this reading found", decided by the function
	// Prepare uses (fix round 3). nil: not judged (no subscription, or State
	// answered a code first). OK keeps meaning only that the state could be
	// read, never that an Open would work.
	Prepare *DBManagerPrepareVerdict `json:"prepare,omitempty"`
}

// DBManagerPrepareVerdict: Refuses with the code and words Prepare would
// answer and the finding that decides it, or not refused by what the reading
// found. Prepare's own checks that State does not make (the locks, owed work,
// the instance's account, the program's checksum, an engine present) are
// Prepare's alone.
type DBManagerPrepareVerdict struct {
	Refuses bool              `json:"refuses"`
	Code    string            `json:"code,omitempty"`
	Kind    string            `json:"kind,omitempty"`
	Detail  string            `json:"detail,omitempty"`
	Finding *DBManagerFinding `json:"finding,omitempty"`
}
