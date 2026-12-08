package transport

// The Agent's DBManager.* calls (docs/DBMANAGER-JOIN-DESIGN.md §D.5; slice
// S1). No Panel calls them in S1; S2b's door is their first caller. A Panel
// that calls them on an older Agent gets net/rpc's "can't find service" and
// reads it as "the Agent is too old" (an unknown result, D-024), never as a
// refusal.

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
}

// DBManagerUnit is one unit's state as systemd shows it.
type DBManagerUnit struct {
	Unit        string `json:"unit"`
	ActiveState string `json:"active_state"`
	SubState    string `json:"sub_state"`
	Result      string `json:"result"`
}

// DBManagerFinding is one owner change or setting the reading found (§D.6).
type DBManagerFinding struct {
	Code    string `json:"code"`
	Unit    string `json:"unit,omitempty"`
	File    string `json:"file,omitempty"`
	Setting string `json:"setting,omitempty"`
	Got     string `json:"got,omitempty"`
	Want    string `json:"want,omitempty"`
}

// DBManagerFileState is one of the four files and what the seal rule says.
type DBManagerFileState struct {
	Path    string `json:"path"`
	State   string `json:"state"`
	Outcome string `json:"outcome,omitempty"`
	Detail  string `json:"detail,omitempty"`
}

// DBManagerResponse is every call's typed answer. OK false carries a code of
// §C.7's family and its kind; OK true may still carry findings that do not
// close Open.
type DBManagerResponse struct {
	OK       bool                 `json:"ok"`
	Code     string               `json:"code,omitempty"`
	Kind     string               `json:"kind,omitempty"`
	Detail   string               `json:"detail,omitempty"`
	Engines  []DBManagerEngine    `json:"engines,omitempty"`
	Units    []DBManagerUnit      `json:"units,omitempty"`
	Findings []DBManagerFinding   `json:"findings,omitempty"`
	Files    []DBManagerFileState `json:"files,omitempty"`
	// Probe is the address-rule probe's last result, ProbeProven its last
	// proven verdict ("" never proven), ProbeEvidence what it reached.
	Probe         string `json:"probe,omitempty"`
	ProbeProven   string `json:"probe_proven,omitempty"`
	ProbeEvidence string `json:"probe_evidence,omitempty"`
}
