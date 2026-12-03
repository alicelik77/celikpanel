package transport

// PostgreSQL roles named like system accounts (R4a, 3 December 2026).
//
// PostgreSQL's own access file gives local socket connections the "peer"
// rule on Debian and Ubuntu (pg_createcluster's default; CelikPanel writes
// only hostssl lines): a system account named X signs in over the socket as
// the role X without a password. A site's system account is named after its
// domain, so a site whose account equals another customer's database user
// could use that user's databases. Agent.PostgreSQLRoleNamesV1 answers, read
// only, which of the names asked are roles of a cluster on this server; the
// Panel refuses such a site before anything is written and lists existing
// collisions in Problems now. Nothing is changed by this read.
//
// Sistem hesabı adında PostgreSQL rolleri: salt okunur sorgu.

// PostgreSQLRoleNamesAskedMax is the most names one request may ask; the
// Panel asks in parts of at most this many (review M5).
const PostgreSQLRoleNamesAskedMax = 20000

// PostgreSQLRoleNameAsked is the shape of a name the Agent answers for:
// letters, digits and underscores, at most 63 characters (the longest role
// name). A request with another name is refused as a whole (Error).
const PostgreSQLRoleNameAsked = `^[A-Za-z0-9_]{1,63}$`

// PostgreSQLRoleNamesRequest names the system account names to look for.
type PostgreSQLRoleNamesRequest struct {
	Names []string `json:"names"`
}

// PostgreSQLRoleNameFound is one asked name that is a role of a cluster.
// Login is false only when the cluster said the role cannot sign in;
// FromFiles: the cluster does not run and its roles were read from its files
// (whether such a role can sign in is not known there, so Login is true).
type PostgreSQLRoleNameFound struct {
	Name      string `json:"name"`
	Cluster   string `json:"cluster"`
	Port      int    `json:"port,omitempty"`
	Login     bool   `json:"login"`
	FromFiles bool   `json:"from_files,omitempty"`
}

// PostgreSQLRoleNamesUnread is a cluster whose roles could not be read.
type PostgreSQLRoleNamesUnread struct {
	Cluster string `json:"cluster"`
	Port    int    `json:"port,omitempty"`
	Reason  string `json:"reason"`
}

// PostgreSQLRoleNamesResponse: Installed is false when this server has no
// PostgreSQL (then nothing is found and nothing is unread). Error: the
// request itself was refused (a name CelikPanel never makes, too many names).
type PostgreSQLRoleNamesResponse struct {
	Installed bool                        `json:"installed"`
	Found     []PostgreSQLRoleNameFound   `json:"found"`
	Unread    []PostgreSQLRoleNamesUnread `json:"unread"`
	Error     string                      `json:"error,omitempty"`
}
