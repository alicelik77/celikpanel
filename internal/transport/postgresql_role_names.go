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

// postgreSQLKeptRoleNames (second review B1) are the fixed PostgreSQL role
// names CelikPanel itself makes, kept from every site's system account
// whether PostgreSQL is installed or not: the role can be made after the
// site, and the site's code would then sign in as it by "peer". The Panel's
// name check and the Agent's CreateSite both read this one list.
//
// Every other PostgreSQL role CelikPanel makes is named by a person or after
// a domain or database (a site's database user, an added user, an
// account-level user, a role copied by a move): those are checked against
// the roles that exist, not kept here. CelikPanel's other fixed database
// accounts are MariaDB's (celikpanel_admin there too, and the temporary
// celikpanel_load_* accounts of an import), whose socket sign-in is for root
// and mysql only, so a system account of the same name gains nothing.
//
// CelikPanel'in kendi oluşturduğu sabit PostgreSQL rol adları: hiçbir sitenin
// sistem hesabı olamaz; Panel ve Agent aynı listeyi okur.
var postgreSQLKeptRoleNames = []string{DatabaseAdminAccountName}

// PostgreSQLRoleNameKept: account is one of the fixed role names CelikPanel
// makes in PostgreSQL, so it is never a site's system account.
func PostgreSQLRoleNameKept(account string) bool {
	for _, kept := range postgreSQLKeptRoleNames {
		if account == kept {
			return true
		}
	}
	return false
}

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
