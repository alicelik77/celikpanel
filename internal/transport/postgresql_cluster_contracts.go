package transport

// PostgreSQL majors side by side (alpha.108; owner direction of 2026-10-25,
// replacing D-038 §7's "major upgrade flow"): every PostgreSQL major runs as
// its own cluster on its own port (Debian and Ubuntu's postgresql-common);
// another major is installed beside the old one, a cluster's port can be
// changed with proof and rollback, a database is copied to another cluster
// with per-table row counts as proof, and the old major is removed only when
// its cluster holds no database. Nothing is converted in place.
//
// PostgreSQL ana sürümleri yan yana: her ana sürüm kendi portunda kendi
// kümesidir; veri yerinde dönüştürülmez.

// PostgreSQLEncodingsResponse (20 Nov 2026) answers, read only, the encoding
// of every database on this server's running PostgreSQL clusters, in one
// call: a database list shows each database's encoding without one request
// per row. Single is set where PostgreSQL is one server without
// postgresql-common (Arch): one entry then, Port its own. A cluster that is
// down or did not answer has Known false and Error says why; its databases
// are "not known", never "fine".
//
// Sunucudaki her PostgreSQL veritabanının kodlaması tek çağrıda okunur.
type PostgreSQLEncodingsResponse struct {
	Single   bool                         `json:"single"`
	Clusters []PostgreSQLClusterEncodings `json:"clusters"`
	Error    string                       `json:"error,omitempty"`
}

// PostgreSQLClusterEncodings is one cluster's databases and their encodings
// (pg_encoding_to_char: "UTF8", "SQL_ASCII", "LATIN1"...).
type PostgreSQLClusterEncodings struct {
	Version   string            `json:"version"`
	Name      string            `json:"name"`
	Port      int               `json:"port"`
	Online    bool              `json:"online"`
	Known     bool              `json:"known"`
	Error     string            `json:"error,omitempty"`
	Encodings map[string]string `json:"encodings"`
}

// PostgreSQLCluster is one cluster as pg_lsclusters and its configuration
// say it is. Port is pg_lsclusters' answer; ConfiguredPort is the port line
// of its postgresql.conf (0 when the file names none, which means 5432).
// Databases are the user databases (not template0, template1, postgres) the
// cluster answered with; DatabasesKnown is false when it could not be asked
// (the cluster is down or did not answer), and DatabasesError says why.
type PostgreSQLCluster struct {
	Version        string   `json:"version"`
	Name           string   `json:"name"`
	Port           int      `json:"port"`
	ConfiguredPort int      `json:"configured_port"`
	Status         string   `json:"status"`
	Online         bool     `json:"online"`
	Owner          string   `json:"owner"`
	DataDirectory  string   `json:"data_directory"`
	ConfigPath     string   `json:"config_path"`
	Databases      []string `json:"databases"`
	DatabasesKnown bool     `json:"databases_known"`
	DatabasesError string   `json:"databases_error,omitempty"`
	// Leftover (alpha.130) is set for a cluster whose PostgreSQL program
	// was removed and whose files stayed (pg_lsclusters
	// "down,binaries_missing"): what its data directory holds.
	Leftover *PostgreSQLLeftover `json:"leftover,omitempty"`
}

// PostgreSQLLeftover is what a removed major's cluster left on disk, read
// from its files (alpha.130; the owner's rule of 8 Nov 2026: "no leftovers,
// ever"). Fresh is true only when the data directory holds nothing but what
// initdb made: the template0, template1 and postgres databases with only
// their own catalogue files, no tablespace, no role other than PostgreSQL's
// own and CelikPanel's account. Such a cluster is removed by the Agent
// itself. Anything else may hold the owner's data: Reason says what, and
// the owner chooses "Archive and remove" explicitly.
type PostgreSQLLeftover struct {
	Fresh     bool   `json:"fresh"`
	Reason    string `json:"reason,omitempty"`
	DataBytes int64  `json:"data_bytes"`
}

// PostgreSQLLeftoverRemoval is one leftover cluster removed: its config
// directory, data directory and logs; Archive is where its files were kept
// first (for one that held only what initdb made, an archive named
// "-auto" that the Agent deletes 30 days later).
type PostgreSQLLeftoverRemoval struct {
	Version       string   `json:"version"`
	Name          string   `json:"name"`
	Port          int      `json:"port"`
	DataDirectory string   `json:"data_directory"`
	DataBytes     int64    `json:"data_bytes"`
	Removed       []string `json:"removed"`
	Archive       string   `json:"archive,omitempty"`
}

// PostgreSQLLeftoverCleanupRequest removes every leftover cluster that holds
// only what initdb made (the Panel asks once after it starts).
type PostgreSQLLeftoverCleanupRequest struct {
	ServiceMutationBinding
}

// PostgreSQLLeftoverCleanupResponse names what was removed and the leftovers
// kept because they may hold data (left to the owner).
type PostgreSQLLeftoverCleanupResponse struct {
	Removed []PostgreSQLLeftoverRemoval `json:"removed"`
	Kept    []PostgreSQLCluster         `json:"kept"`
	Error   string                      `json:"error,omitempty"`
	// Purged are the removed majors' leftover packages purged through the
	// package manager's simulation; PurgeNotes say why any were not (the
	// simulation would have taken something else). Additive.
	Purged     []string `json:"purged,omitempty"`
	PurgeNotes []string `json:"purge_notes,omitempty"`
}

// PostgreSQLLeftoverRemoveRequest archives one leftover cluster under
// /var/backups/celikpanel and then removes it (the owner's explicit choice).
type PostgreSQLLeftoverRemoveRequest struct {
	ServiceMutationBinding
	PostgreSQLClusterRef
}

// PostgreSQLLeftoverRemoveResponse: Removed with the archive path, or a
// typed refusal (nothing changed unless Changed says otherwise).
type PostgreSQLLeftoverRemoveResponse struct {
	Removed   bool                      `json:"removed"`
	Removal   PostgreSQLLeftoverRemoval `json:"removal"`
	Changed   bool                      `json:"changed,omitempty"`
	ErrorCode string                    `json:"error_code,omitempty"`
	Error     string                    `json:"error,omitempty"`
}

// PostgreSQLMajorOffer is one PostgreSQL major that is not installed and
// whether the package manager can install it now: Origin "distribution"
// (the operating system's own lists offer postgresql-NN), "pgdg" (only the
// enabled PGDG repository offers it) or "" with NeedsRepository when neither
// does (the PGDG repository card enables it). Port is the port the cluster
// Debian creates would get now (next free from 5432); KeptCluster is true
// when a cluster of this major is still on disk from an earlier removal, in
// which case the install uses it on its own configured port.
type PostgreSQLMajorOffer struct {
	Major           string `json:"major"`
	Package         string `json:"package"`
	Candidate       string `json:"candidate,omitempty"`
	Origin          string `json:"origin,omitempty"`
	NeedsRepository bool   `json:"needs_repository"`
	Port            int    `json:"port"`
	KeptCluster     bool   `json:"kept_cluster,omitempty"`
}

// PostgreSQLClustersResponse answers Agent.PostgreSQLClustersV1 (read only).
// Supported is false on a system without postgresql-common (not Debian or
// Ubuntu, or PostgreSQL not installed), with Reason. CreatesCluster is false
// when the owner's /etc/postgresql-common/createcluster.conf says
// create_main_cluster = false: an install then makes no cluster.
type PostgreSQLClustersResponse struct {
	Supported      bool                   `json:"supported"`
	Reason         string                 `json:"reason,omitempty"`
	Clusters       []PostgreSQLCluster    `json:"clusters"`
	Offers         []PostgreSQLMajorOffer `json:"offers"`
	NextPort       int                    `json:"next_port"`
	UsedPorts      []int                  `json:"used_ports"`
	CreatesCluster bool                   `json:"creates_cluster"`
	RepositoryOn   bool                   `json:"repository_on"`
	Error          string                 `json:"error,omitempty"`
	// LeftoverPackages (alpha.130) are the packages a removed major left in
	// dpkg (its server package in state rc, its client still installed)
	// while no cluster of it is left; the cleanup job purges them.
	LeftoverPackages []string `json:"leftover_packages,omitempty"`
}

// PostgreSQLClusterRef names one cluster: its major version and name
// ("17", "main").
type PostgreSQLClusterRef struct {
	Version string `json:"version"`
	Name    string `json:"name"`
}

// PostgreSQLPortPreviewRequest asks what changing a cluster's port to Port
// would do.
type PostgreSQLPortPreviewRequest struct {
	PostgreSQLClusterRef
	Port int `json:"port"`
}

// PostgreSQLSession is a group of live connections to the cluster, from
// pg_stat_activity (this read's own connection excluded).
type PostgreSQLSession struct {
	Database    string `json:"database"`
	User        string `json:"user"`
	Client      string `json:"client"`
	Application string `json:"application,omitempty"`
	Count       int    `json:"count"`
}

// PostgreSQLPortPreviewResponse is the plan: the configuration file, its
// SHA-256 (the change is written only over exactly this file), the line now
// and the line after, who is connected now, the port phpPgAdmin's own
// configuration names, and a Refusal when the change cannot be made (port
// below 1024, in use, set in another file).
type PostgreSQLPortPreviewResponse struct {
	Cluster     PostgreSQLCluster   `json:"cluster"`
	ConfigPath  string              `json:"config_path"`
	ConfigSHA   string              `json:"config_sha256"`
	LineBefore  string              `json:"line_before"`
	LineAfter   string              `json:"line_after"`
	From        int                 `json:"from"`
	To          int                 `json:"to"`
	Sessions    []PostgreSQLSession `json:"sessions"`
	SessionsOK  bool                `json:"sessions_known"`
	ToolPort    int                 `json:"phppgadmin_port,omitempty"`
	RefusalCode string              `json:"refusal_code,omitempty"`
	Refusal     string              `json:"refusal,omitempty"`
	Error       string              `json:"error,omitempty"`
}

// PostgreSQLSetPortRequest changes the port of one cluster, only over the
// configuration file the administrator saw (ExpectedSHA256).
type PostgreSQLSetPortRequest struct {
	ServiceMutationBinding
	PostgreSQLClusterRef
	Port           int    `json:"port"`
	ExpectedSHA256 string `json:"expected_sha256"`
}

// PostgreSQLSetPortResponse: Changed and Proved when the cluster answers on
// the new port; otherwise RolledBack says the previous file was written back
// and the cluster restarted, Restored that it answers on the old port again.
type PostgreSQLSetPortResponse struct {
	Changed    bool   `json:"changed"`
	Proved     bool   `json:"proved"`
	From       int    `json:"from"`
	To         int    `json:"to"`
	RolledBack bool   `json:"rolled_back,omitempty"`
	Restored   bool   `json:"restored,omitempty"`
	ErrorCode  string `json:"error_code,omitempty"`
	Error      string `json:"error,omitempty"`
}

// PostgreSQLCopyRequest copies one database from the cluster on SourcePort
// to the cluster on TargetPort. The source is never changed.
type PostgreSQLCopyRequest struct {
	ServiceMutationBinding
	Database   string `json:"database"`
	SourcePort int    `json:"source_port"`
	TargetPort int    `json:"target_port"`
	// OwnerUser and OwnerPassword (alpha.158) are the database's own account
	// from the panel's record, as a restore's credentials are sent: the copy
	// counts and loads the database signed in as that user, never as the
	// cluster's administrator. Never logged, never in an answer. Additive.
	OwnerUser     string `json:"owner_user,omitempty"`
	OwnerPassword string `json:"owner_password,omitempty"`
}

// PostgreSQLMoveRefusal (alpha.158) names what a refusal of a copy, a source
// check or a drop is about, for the screen's own words: the database, the
// user the panel holds for it, the database's owner and up to ten objects,
// tables or extensions. It never carries a password.
type PostgreSQLMoveRefusal struct {
	Database string   `json:"database"`
	User     string   `json:"user,omitempty"`
	Owner    string   `json:"owner,omitempty"`
	Names    []string `json:"names,omitempty"`
	Cluster  string   `json:"cluster,omitempty"`
}

// PostgreSQLCopyLeftOut (alpha.158) is what the copy did not carry because it
// is the database's own setting, not its content: the lines the
// administrator may run on the target himself (ALTER DATABASE … SET, ALTER
// ROLE … IN DATABASE … SET, the comment, the connection limit, the
// tablespace), and how many of the database's objects had rights other than
// PostgreSQL's defaults, with the users those rights named.
type PostgreSQLCopyLeftOut struct {
	Lines         []string `json:"lines,omitempty"`
	RightsObjects int      `json:"rights_objects,omitempty"`
	RightsUsers   []string `json:"rights_users,omitempty"`
}

// PostgreSQLTableCount is one table's rows on both sides.
type PostgreSQLTableCount struct {
	Schema string `json:"schema"`
	Table  string `json:"table"`
	Source int64  `json:"source"`
	Target int64  `json:"target"`
}

// PostgreSQLCopyProof is the proof of a copy: every ordinary table of the
// database, its rows on the source (read again after the copy) and on the
// target. Equal is true only when the two table lists are the same and every
// count is equal. Tables is capped (TablesTotal is the real number).
type PostgreSQLCopyProof struct {
	Equal         bool                   `json:"equal"`
	TablesTotal   int                    `json:"tables_total"`
	Tables        []PostgreSQLTableCount `json:"tables"`
	Mismatches    int                    `json:"mismatches"`
	SourceVersion string                 `json:"source_version,omitempty"`
	TargetVersion string                 `json:"target_version,omitempty"`
	RolesCreated  []string               `json:"roles_created"`
	RolesKept     []string               `json:"roles_kept"`
	Owner         string                 `json:"owner,omitempty"`
	SizeBytes     int64                  `json:"size_bytes,omitempty"`
	Seconds       int                    `json:"seconds,omitempty"`
	// SourceWrites (alpha.108 review) is the source database's write
	// counters when the copy was proved. The copy proves rows at copy time
	// only; a switch and the drop of the source read them again and refuse
	// when the source was written after the copy.
	SourceWrites *PostgreSQLWriteMark `json:"source_writes,omitempty"`
	// LeftOut (alpha.158) is what the copy did not carry; nil when nothing
	// was left out.
	LeftOut *PostgreSQLCopyLeftOut `json:"left_out,omitempty"`
}

// PostgreSQLWriteMark is one database's cumulative write counters from
// pg_stat_database (rows inserted, updated, deleted) and when they were last
// reset; a different reset means the counters cannot prove anything.
type PostgreSQLWriteMark struct {
	Inserted   int64  `json:"inserted"`
	Updated    int64  `json:"updated"`
	Deleted    int64  `json:"deleted"`
	StatsReset string `json:"stats_reset,omitempty"`
}

// PostgreSQLSourceExpectation is what the source looked like at the copy:
// its write counters and its tables' rows (the stored list may be shortened;
// TablesTotal is the real number).
type PostgreSQLSourceExpectation struct {
	Writes      PostgreSQLWriteMark    `json:"writes"`
	Tables      []PostgreSQLTableCount `json:"tables"`
	TablesTotal int                    `json:"tables_total"`
}

// PostgreSQLSourceCheckRequest asks, read only, whether a database is still
// as it was at the copy.
type PostgreSQLSourceCheckRequest struct {
	Database string                      `json:"database"`
	Port     int                         `json:"port"`
	Expect   PostgreSQLSourceExpectation `json:"expect"`
	// OwnerUser and OwnerPassword (alpha.158): the rows are counted signed in
	// as the database's own user (as PostgreSQLCopyRequest's).
	OwnerUser     string `json:"owner_user,omitempty"`
	OwnerPassword string `json:"owner_password,omitempty"`
}

// PostgreSQLSourceCheckResponse: Unchanged, or Code SOURCE_CHANGED (written
// after the copy) / SOURCE_UNKNOWN (it could not be read) with Error, or
// (alpha.158) a refusal of the database's own account or content (Refusal
// names it).
type PostgreSQLSourceCheckResponse struct {
	Unchanged bool                   `json:"unchanged"`
	Code      string                 `json:"code,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Refusal   *PostgreSQLMoveRefusal `json:"refusal,omitempty"`
}

// PostgreSQLCopyResponse: Copied and Proof.Equal when the copy is complete
// and proved. A copy that failed or did not prove is removed from the target
// (Cleaned) and the roles it created are dropped again.
type PostgreSQLCopyResponse struct {
	Copied    bool                `json:"copied"`
	Proof     PostgreSQLCopyProof `json:"proof"`
	Cleaned   bool                `json:"cleaned,omitempty"`
	ErrorCode string              `json:"error_code,omitempty"`
	Error     string              `json:"error,omitempty"`
	// RolesNamedLikeAccounts (R4a third review S1): with ErrorCode
	// ROLE_NAME_IS_ACCOUNT, the roles the database needs that the target
	// lacks and whose names are system accounts of the server; nothing was
	// created or copied.
	RolesNamedLikeAccounts []string `json:"roles_named_like_accounts,omitempty"`
	// Refusal (alpha.158) names what a refusal of the database's own account
	// or content is about.
	Refusal *PostgreSQLMoveRefusal `json:"refusal,omitempty"`
}

// PostgreSQLDropRequest drops one database on the cluster on Port, only
// while a copy of it exists on the cluster on KeepPort. Roles are kept.
type PostgreSQLDropRequest struct {
	ServiceMutationBinding
	Database string `json:"database"`
	Port     int    `json:"port"`
	KeepPort int    `json:"keep_port"`
	// ExpectSource (alpha.108 review): dropping the source of a move is
	// refused unless it is still as it was at the copy.
	ExpectSource *PostgreSQLSourceExpectation `json:"expect_source,omitempty"`
	// OwnerUser and OwnerPassword (alpha.158): with ExpectSource, the rows
	// are counted signed in as the database's own user.
	OwnerUser     string `json:"owner_user,omitempty"`
	OwnerPassword string `json:"owner_password,omitempty"`
}

// PostgreSQLDropResponse says whether the database is gone.
type PostgreSQLDropResponse struct {
	Dropped   bool                   `json:"dropped"`
	ErrorCode string                 `json:"error_code,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Refusal   *PostgreSQLMoveRefusal `json:"refusal,omitempty"`
}
