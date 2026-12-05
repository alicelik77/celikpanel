package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/alicelik/celikpanel/internal/backupspec"
	"github.com/alicelik/celikpanel/internal/services"
	"github.com/alicelik/celikpanel/internal/transport"
)

// A database copied to another cluster is read, counted and loaded as its
// own user (alpha.158, security).
//
// Until alpha.157 the copy counted every table's rows and loaded the copy as
// the cluster's administrator. Counting a table and loading its rows evaluate
// what the table's owner attached to it (index and partial-index
// expressions, statistics, CHECK constraints, domains, generated columns,
// partition keys), and those call functions the owner wrote: they ran with
// the administrator's rights, so a customer who owns a database could have
// his own code run as PostgreSQL's administrator the day the server's
// administrator moved it. SET ROLE inside an administrator's session is no
// boundary (such a function can reset it).
//
// The rule now: in a database that holds a customer's objects the
// administrator's session reads only PostgreSQL's catalogue and runs only
// fixed statements CelikPanel writes. Rows are counted and loaded in a
// session signed in as the database's own user with its stored password (the
// path restores, imports and the database tools' Copy use since alpha.141):
// an administrator role is refused by the server's own report at sign-in, and
// the user must be the database's owner. What the owner may not do himself
// is refused before anything is copied, with what to do.
//
// Taşınan veritabanı yalnız kendi kullanıcısıyla sayılır ve yüklenir;
// yönetici oturumu yalnız katalog okur ve CelikPanel'in sabit ifadelerini
// çalıştırır.

// pgMoveLoadIdentityID stands for "this one database" in the loader's
// identity: a move names its database by name and cluster port, and the
// loader's identity check needs an ID.
const pgMoveLoadIdentityID = 1

// pgMoveNamesCap is how many objects a refusal names.
const pgMoveNamesCap = 10

// pgMoveLineCap bounds one line of what the copy left out.
const pgMoveLineCap = 4000

var (
	pgEncodingNameRe = regexp.MustCompile(`^[A-Z0-9_]{1,24}$`)
	pgLocaleValueRe  = regexp.MustCompile(`^[A-Za-z0-9_.@-]{1,64}$`)
	pgExtensionRe    = regexp.MustCompile(`^[A-Za-z0-9_-]{1,63}$`)
	pgSettingNameRe  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]{0,62}$`)
	pgDatabaseRights = map[string]bool{"CREATE": true, "CONNECT": true, "TEMPORARY": true}
	// pgListSettings are the settings PostgreSQL keeps as a list of quoted
	// names (GUC_LIST_QUOTE): written back one literal per element.
	pgListSettings = map[string]bool{"search_path": true, "temp_tablespaces": true, "session_preload_libraries": true, "local_preload_libraries": true, "shared_preload_libraries": true}
)

// pgPlainDumpOptions are the backup's own pg_dump options (backup_db.go):
// the copy is dumped exactly as a backup is, plain SQL without owners and
// rights, and loaded as the database's own user.
var pgPlainDumpOptions = []string{"--no-owner", "--no-privileges"}

// pgMoveDumpArgs is the copy's pg_dump command line: the backup's options,
// the source cluster's port, never a password prompt.
func pgMoveDumpArgs(port int, database string) []string {
	return append(append([]string{}, pgPlainDumpOptions...), "--dbname", database, "--port", strconv.Itoa(port), "--no-password")
}

// pgMoveRefusal is a copy, a source check or a drop refused before anything
// was changed (or after the copy was removed again), with its code, words and
// what the screen names.
type pgMoveRefusal struct {
	code    string
	message string
	refusal *transport.PostgreSQLMoveRefusal
}

func (r *pgMoveRefusal) Error() string { return r.message }

func moveRefusal(code string, refusal transport.PostgreSQLMoveRefusal, format string, args ...any) error {
	return &pgMoveRefusal{code: code, message: fmt.Sprintf(format, args...), refusal: &refusal}
}

// pgMoveAccountFrom is the account the panel sent with a request.
func pgMoveAccountFrom(user, password string) databaseLoadAccount {
	return databaseLoadAccount{User: user, Password: password}
}

// pgMoveIdentity is the loader's identity of database on the cluster on port.
func pgMoveIdentity(database string, port int) backupspec.DatabaseIdentity {
	return backupspec.DatabaseIdentity{ID: pgMoveLoadIdentityID, Name: database, Type: "postgresql", ClusterPort: port}
}

// pgOwnerSession signs in to database on cluster as account and proves, as a
// restore does, that it is no administrator role (pgOpenLoadSession: the
// server's own report at sign-in) and that it is the database's owner
// (pgCheckLoadOwner). A refusal is a *pgMoveRefusal.
func pgOwnerSession(ctx context.Context, cluster transport.PostgreSQLCluster, database string, account databaseLoadAccount) (pgLoadConn, error) {
	ref := pgClusterRef(cluster.Version, cluster.Name)
	named := transport.PostgreSQLMoveRefusal{Database: database, User: account.User, Cluster: ref}
	if services.ValidateSQLIdentifier(account.User) != nil || account.Password == "" {
		return nil, pgOwnerAccountMissing(database, ref)
	}
	identity := pgMoveIdentity(database, cluster.Port)
	conn, err := pgOpenLoadSession(ctx, identity, account)
	if err != nil {
		if errors.Is(err, errLoadAdministratorRole) {
			return nil, moveRefusal("OWNER_IS_ADMINISTRATOR", named,
				"the user %s of database %s is an administrator role of PostgreSQL, so CelikPanel does not count or copy the database as it; nothing was changed. The server's administrator moves this database on the server himself, or makes an ordinary user its owner first",
				account.User, database)
		}
		if text, ok := pgAuthRefusal(err); ok {
			return nil, moveRefusal("OWNER_ACCOUNT", named,
				"PostgreSQL did not let the user %s of database %s sign in on cluster %s (%s), so CelikPanel cannot count or copy the database as its own user; nothing was changed. Set that user's password again in the panel (Databases), then try again; or the server's administrator moves the database on the server himself",
				account.User, database, ref, text)
		}
		return nil, fmt.Errorf("could not sign in to %s on cluster %s as its user %s: %s", database, ref, account.User, boundedText(pgErrorText(err), 200))
	}
	if err := pgCheckLoadOwner(ctx, conn, identity, account); err != nil {
		conn.Close(context.Background())
		var refusal *databaseLoadRefusal
		if errors.As(err, &refusal) {
			return nil, pgOwnerNotOwner(database, account.User, "", ref)
		}
		return nil, err
	}
	return conn, nil
}

func pgOwnerAccountMissing(database, ref string) error {
	return moveRefusal("OWNER_ACCOUNT", transport.PostgreSQLMoveRefusal{Database: database, Cluster: ref},
		"CelikPanel holds no user with a stored password for database %s, so it cannot count or copy the database as its own user; nothing was changed. Set the password of the database's user in the panel (Databases), then try again; or the server's administrator moves the database on the server himself",
		database)
}

func pgOwnerNotOwner(database, user, owner, ref string) error {
	shown := ""
	if owner != "" {
		shown = " (its owner is " + owner + ")"
	}
	return moveRefusal("OWNER_NOT_OWNER", transport.PostgreSQLMoveRefusal{Database: database, User: user, Owner: owner, Cluster: ref},
		"the user %s CelikPanel holds for database %s is not the database's owner%s, so it could not count or copy every table; nothing was changed. The server's administrator moves this database on the server himself",
		user, database, shown)
}

// pgOwnerTableCountsStatement is every ordinary table of the database and its
// rows, asked in the database's own user's session; every name is
// schema-qualified to pg_catalog and every operator written out, so nothing
// the database holds can steer the statement itself.
const pgOwnerTableCountsStatement = `SELECT n.nspname::pg_catalog.text, c.relname::pg_catalog.text, ` +
	`(pg_catalog.xpath('/row/c/text()', pg_catalog.query_to_xml(pg_catalog.format('SELECT pg_catalog.count(*) AS c FROM %I.%I', n.nspname, c.relname), false, true, '')))[1]::pg_catalog.text ` +
	`FROM pg_catalog.pg_class c JOIN pg_catalog.pg_namespace n ON n.oid OPERATOR(pg_catalog.=) c.relnamespace ` +
	`WHERE c.relkind OPERATOR(pg_catalog.=) 'r' AND n.nspname OPERATOR(pg_catalog.<>) 'pg_catalog' AND n.nspname OPERATOR(pg_catalog.<>) 'information_schema' ` +
	`AND n.nspname::pg_catalog.text OPERATOR(pg_catalog.!~~) 'pg\_toast%' AND n.nspname::pg_catalog.text OPERATOR(pg_catalog.!~~) 'pg\_temp%'`

// pgOwnerTableCounts is every ordinary table of database on cluster and its
// rows, counted signed in as the database's own user (pgOwnerSession).
func pgOwnerTableCounts(ctx context.Context, cluster transport.PostgreSQLCluster, database string, account databaseLoadAccount) (map[string]int64, []string, error) {
	conn, err := pgOwnerSession(ctx, cluster, database, account)
	if err != nil {
		return nil, nil, err
	}
	defer conn.Close(context.Background())
	rows, err := conn.QueryValues(ctx, pgOwnerTableCountsStatement)
	if err != nil {
		return nil, nil, fmt.Errorf("%s", boundedText(pgErrorText(err), 200))
	}
	counts := map[string]int64{}
	var order []string
	for _, row := range rows {
		if len(row) != 3 {
			return nil, nil, fmt.Errorf("a table's row count could not be read")
		}
		count, err := strconv.ParseInt(strings.TrimSpace(row[2]), 10, 64)
		if err != nil {
			return nil, nil, fmt.Errorf("a table's row count could not be read")
		}
		key := row[0] + "\x1f" + row[1]
		counts[key] = count
		order = append(order, key)
	}
	sort.Strings(order)
	return counts, order, nil
}

// pgSchemasOfTheDatabase is the filter of the database's own schemas.
const pgSchemasOfTheDatabase = `n.nspname NOT IN ('pg_catalog', 'information_schema') AND n.nspname NOT LIKE 'pg\_toast%' AND n.nspname NOT LIKE 'pg\_temp%'`

// pgOwnedByOthersStatement (catalogue only): relations, functions, types and
// schemas of the database owned by another role than the database's owner;
// objects of PostgreSQL itself (below FirstNormalObjectId), objects of an
// extension, types made with another object (array and row types) and
// relations made with another object (a composite type's own relation, an
// identity column's sequence) are not the database's content; the object
// they belong to is judged. At most eleven, so ten are named and "more"
// known.
const pgOwnedByOthersStatement = `SELECT coalesce(json_agg(json_build_array(x.kind, x.name, pg_get_userbyid(x.owner))), '[]')::text FROM (` +
	`SELECT o.kind, o.name, o.owner FROM (` +
	`SELECT 'relation' AS kind, c.oid, 'pg_class'::regclass AS cat, quote_ident(n.nspname) || '.' || quote_ident(c.relname) AS name, c.relowner AS owner FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE ` + pgSchemasOfTheDatabase +
	` AND NOT EXISTS (SELECT 1 FROM pg_depend i WHERE i.classid = 'pg_class'::regclass AND i.objid = c.oid AND i.deptype = 'i')` +
	` UNION ALL SELECT 'function', p.oid, 'pg_proc'::regclass, quote_ident(n.nspname) || '.' || quote_ident(p.proname), p.proowner FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE ` + pgSchemasOfTheDatabase +
	` UNION ALL SELECT 'type', t.oid, 'pg_type'::regclass, quote_ident(n.nspname) || '.' || quote_ident(t.typname), t.typowner FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE ` + pgSchemasOfTheDatabase +
	` AND NOT EXISTS (SELECT 1 FROM pg_depend i WHERE i.classid = 'pg_type'::regclass AND i.objid = t.oid AND i.deptype = 'i')` +
	` UNION ALL SELECT 'schema', n.oid, 'pg_namespace'::regclass, quote_ident(n.nspname), n.nspowner FROM pg_namespace n WHERE ` + pgSchemasOfTheDatabase +
	`) o WHERE o.oid >= 16384 AND o.owner <> (SELECT datdba FROM pg_database WHERE datname = current_database())` +
	` AND NOT EXISTS (SELECT 1 FROM pg_depend e WHERE e.classid = o.cat AND e.objid = o.oid AND e.deptype = 'e')` +
	` ORDER BY 1, 2 LIMIT 11) x;`

// pgForcedRowSecurityStatement (catalogue only): tables whose row level
// security applies to their owner too; the owner's count would not see every
// row.
const pgForcedRowSecurityStatement = `SELECT coalesce(json_agg(x.name), '[]')::text FROM (SELECT quote_ident(n.nspname) || '.' || quote_ident(c.relname) AS name FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE c.relforcerowsecurity AND c.relkind IN ('r', 'p') ORDER BY 1 LIMIT 11) x;`

// pgExtensionsStatement (catalogue only): the database's extensions;
// plpgsql is in every database made from template0.
const pgExtensionsStatement = `SELECT coalesce(json_agg(e.extname), '[]')::text FROM pg_extension e WHERE e.extname <> 'plpgsql';`

// pgRightsStatement (catalogue only): how many of the database's objects
// carry rights other than PostgreSQL's defaults (the copy, like a backup,
// does not carry them) and which roles other than the objects' owners they
// name. Column rights are not counted.
const pgRightsStatement = `WITH acl AS (` +
	`SELECT c.oid, 'pg_class'::regclass AS cat, c.relacl AS acl, c.relowner AS owner FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE c.relacl IS NOT NULL AND ` + pgSchemasOfTheDatabase +
	` UNION ALL SELECT p.oid, 'pg_proc'::regclass, p.proacl, p.proowner FROM pg_proc p JOIN pg_namespace n ON n.oid = p.pronamespace WHERE p.proacl IS NOT NULL AND ` + pgSchemasOfTheDatabase +
	` UNION ALL SELECT t.oid, 'pg_type'::regclass, t.typacl, t.typowner FROM pg_type t JOIN pg_namespace n ON n.oid = t.typnamespace WHERE t.typacl IS NOT NULL AND ` + pgSchemasOfTheDatabase +
	` UNION ALL SELECT n.oid, 'pg_namespace'::regclass, n.nspacl, n.nspowner FROM pg_namespace n WHERE n.nspacl IS NOT NULL AND ` + pgSchemasOfTheDatabase +
	` UNION ALL SELECT l.oid, 'pg_largeobject_metadata'::regclass, l.lomacl, l.lomowner FROM pg_largeobject_metadata l WHERE l.lomacl IS NOT NULL` +
	` UNION ALL SELECT d.oid, 'pg_default_acl'::regclass, d.defaclacl, d.defaclrole FROM pg_default_acl d` +
	`), changed AS (SELECT a.acl, a.owner FROM acl a LEFT JOIN pg_init_privs i ON i.objoid = a.oid AND i.classoid = a.cat AND i.objsubid = 0` +
	` WHERE a.acl IS DISTINCT FROM i.initprivs AND NOT EXISTS (SELECT 1 FROM pg_depend e WHERE e.classid = a.cat AND e.objid = a.oid AND e.deptype = 'e'))` +
	` SELECT json_build_array(coalesce((SELECT sum(1) FROM changed), 0), coalesce((SELECT json_agg(DISTINCT g.name) FROM (SELECT CASE WHEN x.grantee = 0 THEN 'PUBLIC' ELSE pg_get_userbyid(x.grantee) END AS name, x.grantee, ch.owner FROM changed ch, aclexplode(ch.acl) x) g WHERE g.grantee <> g.owner), '[]'))::text;`

func pgDatabaseLiteral(database string) string {
	literal, _ := services.QuotePGStringLiteral(database)
	return literal
}

// pgMoveFactsStatement (catalogue only, in the database postgres): what
// the target database is made from and what the copy cannot carry.
func pgMoveFactsStatement(database string) string {
	return "SELECT json_build_object('owner', pg_get_userbyid(d.datdba), 'size', pg_database_size(d.oid), 'encoding', pg_encoding_to_char(d.encoding), " +
		"'comment', shobj_description(d.oid, 'pg_database'), 'tablespace', (SELECT t.spcname FROM pg_tablespace t WHERE t.oid = d.dattablespace), " +
		"'acl_null', d.datacl IS NULL, 'db', row_to_json(d))::text FROM pg_database d WHERE d.datname = " + pgDatabaseLiteral(database) + ";"
}

// pgDatabaseRightsStatement (catalogue only): the database's own rights, one
// entry per grantee and right ("" is PUBLIC).
func pgDatabaseRightsStatement(database string) string {
	return "SELECT coalesce(json_agg(json_build_array(CASE WHEN a.grantee = 0 THEN '' ELSE pg_get_userbyid(a.grantee) END, a.privilege_type, a.is_grantable)), '[]')::text " +
		"FROM pg_database d, aclexplode(d.datacl) a WHERE d.datname = " + pgDatabaseLiteral(database) + ";"
}

// pgDatabaseSettingsStatement (catalogue only): the database's own settings
// and its users' settings in it (ALTER DATABASE … SET, ALTER ROLE … IN
// DATABASE … SET).
func pgDatabaseSettingsStatement(database string) string {
	return "SELECT coalesce(json_agg(json_build_array(CASE WHEN s.setrole = 0 THEN '' ELSE pg_get_userbyid(s.setrole) END, s.setconfig)), '[]')::text " +
		"FROM pg_db_role_setting s JOIN pg_database d ON d.oid = s.setdatabase WHERE d.datname = " + pgDatabaseLiteral(database) + ";"
}

// pgDatabaseFacts is what the catalogue says of one database.
type pgDatabaseFacts struct {
	Owner      string           `json:"owner"`
	Size       int64            `json:"size"`
	Encoding   string           `json:"encoding"`
	Comment    *string          `json:"comment"`
	Tablespace string           `json:"tablespace"`
	ACLNull    bool             `json:"acl_null"`
	DB         pgDatabaseFields `json:"db"`
}

// pgDatabaseFields are the pg_database columns the copy uses; a column a
// version does not have stays empty (datlocprovider from 15, daticulocale in
// 15 and 16, datlocale from 17, daticurules from 16).
type pgDatabaseFields struct {
	Provider  string  `json:"datlocprovider"`
	Collate   string  `json:"datcollate"`
	Ctype     string  `json:"datctype"`
	Locale    *string `json:"datlocale"`
	ICULocale *string `json:"daticulocale"`
	ICURules  *string `json:"daticurules"`
	ConnLimit *int    `json:"datconnlimit"`
}

// pgReadJSON runs one catalogue statement that answers one JSON row.
func pgReadJSON(ctx context.Context, host pgClusterHost, owner string, port int, database, statement string, into any) error {
	out, err := host.query(ctx, owner, port, database, statement)
	if err != nil {
		return err
	}
	rows := pgRows(out)
	if len(rows) != 1 {
		return fmt.Errorf("the catalogue's answer could not be read")
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(rows[0])), into); err != nil {
		return fmt.Errorf("the catalogue's answer could not be read")
	}
	return nil
}

func pgReadDatabaseFacts(ctx context.Context, host pgClusterHost, cluster transport.PostgreSQLCluster, database string) (pgDatabaseFacts, error) {
	var facts pgDatabaseFacts
	err := pgReadJSON(ctx, host, cluster.Owner, cluster.Port, "postgres", pgMoveFactsStatement(database), &facts)
	return facts, err
}

// pgOwnerChecks refuses, before anything is changed, what keeps the
// database's own user from counting every row of it: no account, an account
// that is not the owner, cannot sign in or is an administrator role; objects
// of another role; tables with row level security forced on their owner.
// The objects are read from the catalogue by the cluster's owner; the
// sign-in is the user's own.
func pgOwnerChecks(ctx context.Context, host pgClusterHost, cluster transport.PostgreSQLCluster, database, owner string, account databaseLoadAccount) error {
	ref := pgClusterRef(cluster.Version, cluster.Name)
	if services.ValidateSQLIdentifier(account.User) != nil || account.Password == "" {
		return pgOwnerAccountMissing(database, ref)
	}
	if owner != "" && owner != account.User {
		return pgOwnerNotOwner(database, account.User, owner, ref)
	}
	conn, err := pgOwnerSession(ctx, cluster, database, account)
	if err != nil {
		var refusal *pgMoveRefusal
		if errors.As(err, &refusal) && refusal.code == "OWNER_NOT_OWNER" && owner != "" {
			return pgOwnerNotOwner(database, account.User, owner, ref)
		}
		return err
	}
	conn.Close(context.Background())
	var others [][]string
	if err := pgReadJSON(ctx, host, cluster.Owner, cluster.Port, database, pgOwnedByOthersStatement, &others); err != nil {
		return fmt.Errorf("the owners of %s's objects could not be read: %s", database, boundedText(err.Error(), 160))
	}
	if len(others) > 0 {
		names := make([]string, 0, len(others))
		for _, entry := range others {
			if len(entry) == 3 {
				names = append(names, entry[0]+" "+entry[1]+" ("+entry[2]+")")
			}
		}
		sort.Strings(names)
		shown := pgShownNames(names)
		return moveRefusal("FOREIGN_OWNED_OBJECTS", transport.PostgreSQLMoveRefusal{Database: database, User: account.User, Owner: account.User, Names: shown, Cluster: ref},
			"database %s holds objects that belong to another user than its owner %s: %s. Signed in as %s, CelikPanel could neither count nor copy them, so nothing was changed. The server's administrator gives them to %s (ALTER … OWNER TO) or moves the database on the server himself",
			database, account.User, strings.Join(shown, ", ")+pgMoreNames(len(names)), account.User, account.User)
	}
	var forced []string
	if err := pgReadJSON(ctx, host, cluster.Owner, cluster.Port, database, pgForcedRowSecurityStatement, &forced); err != nil {
		return fmt.Errorf("the row security of %s's tables could not be read: %s", database, boundedText(err.Error(), 160))
	}
	if len(forced) > 0 {
		sort.Strings(forced)
		shown := pgShownNames(forced)
		return moveRefusal("FORCED_ROW_SECURITY", transport.PostgreSQLMoveRefusal{Database: database, User: account.User, Names: shown, Cluster: ref},
			"in database %s row level security applies to the owner of these tables too (FORCE ROW LEVEL SECURITY): %s. Counted as the owner, their rows could not all be seen, so nothing was changed. The database's owner turns that off for the move (ALTER TABLE … NO FORCE ROW LEVEL SECURITY) and on again afterwards, or the server's administrator moves the database on the server himself",
			database, strings.Join(shown, ", ")+pgMoreNames(len(forced)))
	}
	return nil
}

func pgShownNames(names []string) []string {
	if len(names) > pgMoveNamesCap {
		return append([]string{}, names[:pgMoveNamesCap]...)
	}
	return append([]string{}, names...)
}

func pgMoreNames(total int) string {
	if total > pgMoveNamesCap {
		return " and more"
	}
	return ""
}

// pgCheckExtensions refuses a copy whose extensions the database's owner may
// not create on the target: not installed for the target's version, or one
// PostgreSQL lets only its administrator create.
func pgCheckExtensions(ctx context.Context, host pgClusterHost, source, target transport.PostgreSQLCluster, database, user string) error {
	var names []string
	if err := pgReadJSON(ctx, host, source.Owner, source.Port, database, pgExtensionsStatement, &names); err != nil {
		return fmt.Errorf("the extensions of %s could not be read: %s", database, boundedText(err.Error(), 160))
	}
	if len(names) == 0 {
		return nil
	}
	sort.Strings(names)
	ref := pgClusterRef(target.Version, target.Name)
	literals := make([]string, 0, len(names))
	for _, name := range names {
		if !pgExtensionRe.MatchString(name) {
			return moveRefusal("EXTENSION_MISSING", transport.PostgreSQLMoveRefusal{Database: database, User: user, Names: []string{boundedText(name, 64)}, Cluster: ref},
				"database %s uses the extension %q, whose name CelikPanel does not carry; nothing was changed. The server's administrator moves this database on the server himself", database, boundedText(name, 64))
		}
		literals = append(literals, pgDatabaseLiteral(name))
	}
	var available [][]any
	statement := "SELECT coalesce(json_agg(json_build_array(a.name, coalesce(v.trusted OR NOT v.superuser, false))), '[]')::text FROM pg_available_extensions a " +
		"LEFT JOIN pg_available_extension_versions v ON v.name = a.name AND v.version = a.default_version WHERE a.name IN (" + strings.Join(literals, ", ") + ");"
	if err := pgReadJSON(ctx, host, target.Owner, target.Port, "postgres", statement, &available); err != nil {
		return fmt.Errorf("the extensions cluster %s offers could not be read: %s", ref, boundedText(err.Error(), 160))
	}
	loadable := map[string]bool{}
	offered := map[string]bool{}
	for _, entry := range available {
		if len(entry) != 2 {
			continue
		}
		name, _ := entry[0].(string)
		ok, _ := entry[1].(bool)
		offered[name], loadable[name] = true, ok
	}
	var missing, untrusted []string
	for _, name := range names {
		switch {
		case !offered[name]:
			missing = append(missing, name)
		case !loadable[name]:
			untrusted = append(untrusted, name)
		}
	}
	if len(missing) > 0 {
		return moveRefusal("EXTENSION_MISSING", transport.PostgreSQLMoveRefusal{Database: database, User: user, Names: pgShownNames(missing), Cluster: ref},
			"database %s uses extensions that are not installed for PostgreSQL %s on this server: %s; nothing was changed. The server's administrator installs the package that provides each for PostgreSQL %s (apt search postgresql-%s- lists them), then copies again",
			database, target.Version, strings.Join(pgShownNames(missing), ", ")+pgMoreNames(len(missing)), target.Version, target.Version)
	}
	if len(untrusted) > 0 {
		return moveRefusal("EXTENSION_UNTRUSTED", transport.PostgreSQLMoveRefusal{Database: database, User: user, Names: pgShownNames(untrusted), Cluster: ref},
			"database %s uses extensions that PostgreSQL lets only its administrator create: %s. CelikPanel loads the copy as the database's own user %s, who may not create them, so nothing was changed. The server's administrator moves this database on the server himself",
			database, strings.Join(pgShownNames(untrusted), ", ")+pgMoreNames(len(untrusted)), user)
	}
	return nil
}

// pgCreateTargetStatement is the one statement that makes the empty target
// database, owned by the source's owner, from template0, with the source's
// encoding, locale provider, collation and ctype (each value checked against
// a closed pattern before it is written into the statement), as the target's
// version writes them.
func pgCreateTargetStatement(database string, facts pgDatabaseFacts, targetVersion string) (string, error) {
	ident, err := services.QuotePGIdentifier(database)
	if err != nil {
		return "", err
	}
	major, err := strconv.Atoi(targetVersion)
	if err != nil {
		return "", fmt.Errorf("the target's version %q could not be read", boundedText(targetVersion, 16))
	}
	if !pgRoleNameRe.MatchString(facts.Owner) {
		return "", fmt.Errorf("the owner's name %q is not one CelikPanel writes", boundedText(facts.Owner, 64))
	}
	if !pgEncodingNameRe.MatchString(facts.Encoding) {
		return "", fmt.Errorf("the encoding %q is not one CelikPanel writes", boundedText(facts.Encoding, 32))
	}
	if !pgLocaleValueRe.MatchString(facts.DB.Collate) || !pgLocaleValueRe.MatchString(facts.DB.Ctype) {
		return "", fmt.Errorf("the collation %q or ctype %q is not one CelikPanel writes", boundedText(facts.DB.Collate, 64), boundedText(facts.DB.Ctype, 64))
	}
	locale := ""
	if facts.DB.Locale != nil {
		locale = *facts.DB.Locale
	} else if facts.DB.ICULocale != nil {
		locale = *facts.DB.ICULocale
	}
	if facts.DB.ICURules != nil && *facts.DB.ICURules != "" {
		return "", fmt.Errorf("the database has ICU rules of its own, which CelikPanel does not carry")
	}
	var b strings.Builder
	b.WriteString("CREATE DATABASE " + ident + " OWNER " + quotePGIdent(facts.Owner) + " TEMPLATE template0 ENCODING '" + facts.Encoding + "'")
	switch facts.DB.Provider {
	case "", "c":
		if major >= 15 {
			b.WriteString(" LOCALE_PROVIDER libc")
		}
	case "i":
		if major < 15 {
			return "", fmt.Errorf("the database uses ICU collation, which PostgreSQL %d does not offer per database", major)
		}
		if !pgLocaleValueRe.MatchString(locale) {
			return "", fmt.Errorf("the ICU locale %q is not one CelikPanel writes", boundedText(locale, 64))
		}
		b.WriteString(" LOCALE_PROVIDER icu ICU_LOCALE '" + locale + "'")
	case "b":
		if major < 17 {
			return "", fmt.Errorf("the database uses PostgreSQL's builtin collation, which PostgreSQL %d does not have", major)
		}
		if !pgLocaleValueRe.MatchString(locale) {
			return "", fmt.Errorf("the builtin locale %q is not one CelikPanel writes", boundedText(locale, 64))
		}
		b.WriteString(" LOCALE_PROVIDER builtin BUILTIN_LOCALE '" + locale + "'")
	default:
		return "", fmt.Errorf("the locale provider %q is not one CelikPanel knows", boundedText(facts.DB.Provider, 8))
	}
	b.WriteString(" LC_COLLATE '" + facts.DB.Collate + "' LC_CTYPE '" + facts.DB.Ctype + "';")
	return b.String(), nil
}

// pgDatabaseRight is one entry of a database's rights.
type pgDatabaseRight struct {
	Grantee   string
	Right     string
	Grantable bool
}

func pgReadDatabaseRights(ctx context.Context, host pgClusterHost, cluster transport.PostgreSQLCluster, database string) ([]pgDatabaseRight, error) {
	var raw [][]any
	if err := pgReadJSON(ctx, host, cluster.Owner, cluster.Port, "postgres", pgDatabaseRightsStatement(database), &raw); err != nil {
		return nil, err
	}
	rights := make([]pgDatabaseRight, 0, len(raw))
	for _, entry := range raw {
		if len(entry) != 3 {
			return nil, fmt.Errorf("the database's rights could not be read")
		}
		grantee, ok1 := entry[0].(string)
		right, ok2 := entry[1].(string)
		grantable, ok3 := entry[2].(bool)
		if !ok1 || !ok2 || !ok3 {
			return nil, fmt.Errorf("the database's rights could not be read")
		}
		rights = append(rights, pgDatabaseRight{Grantee: grantee, Right: right, Grantable: grantable})
	}
	sort.Slice(rights, func(i, j int) bool {
		if rights[i].Grantee != rights[j].Grantee {
			return rights[i].Grantee < rights[j].Grantee
		}
		return rights[i].Right < rights[j].Right
	})
	return rights, nil
}

// pgDatabaseRightsScript gives the target database exactly the source's own
// rights (who may connect, make temporary tables, create schemas): a
// database made by CREATE DATABASE is open to every role of the cluster, and
// a database CelikPanel made is closed to them (alpha.141). Fixed statements
// of one shape, every role name checked; the roles exist on the target (the
// roles step carries every grantee). "" for a database with PostgreSQL's
// defaults.
func pgDatabaseRightsScript(database, owner string, rights []pgDatabaseRight) (string, error) {
	ident, err := services.QuotePGIdentifier(database)
	if err != nil {
		return "", err
	}
	if !pgRoleNameRe.MatchString(owner) {
		return "", fmt.Errorf("the owner's name is not one CelikPanel writes")
	}
	var b strings.Builder
	b.WriteString("BEGIN;\nREVOKE ALL ON DATABASE " + ident + " FROM PUBLIC;\nREVOKE ALL ON DATABASE " + ident + " FROM " + quotePGIdent(owner) + ";\n")
	for _, right := range rights {
		if !pgDatabaseRights[right.Right] {
			return "", fmt.Errorf("the database right %q is not one CelikPanel writes", boundedText(right.Right, 16))
		}
		to := "PUBLIC"
		if right.Grantee != "" {
			if !pgRoleNameRe.MatchString(right.Grantee) {
				return "", fmt.Errorf("the role %q is not one CelikPanel writes", boundedText(right.Grantee, 64))
			}
			to = quotePGIdent(right.Grantee)
		}
		line := "GRANT " + right.Right + " ON DATABASE " + ident + " TO " + to
		if right.Grantable && right.Grantee != "" {
			line += " WITH GRANT OPTION"
		}
		b.WriteString(line + ";\n")
	}
	b.WriteString("COMMIT;")
	return b.String(), nil
}

func pgSameRights(a, b []pgDatabaseRight) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// pgLeftOut is what the copy does not carry, with the lines the
// administrator may run on the target himself.
func pgLeftOut(ctx context.Context, host pgClusterHost, source transport.PostgreSQLCluster, database string, facts pgDatabaseFacts) (*transport.PostgreSQLCopyLeftOut, error) {
	ident, err := services.QuotePGIdentifier(database)
	if err != nil {
		return nil, err
	}
	var lines []string
	add := func(line string) {
		if len(line) > pgMoveLineCap {
			line = "-- one line longer than 4000 characters is not listed here"
		}
		lines = append(lines, line)
	}
	var settings [][]any
	if err := pgReadJSON(ctx, host, source.Owner, source.Port, "postgres", pgDatabaseSettingsStatement(database), &settings); err != nil {
		return nil, err
	}
	for _, entry := range settings {
		if len(entry) != 2 {
			continue
		}
		role, _ := entry[0].(string)
		values, _ := entry[1].([]any)
		prefix := "ALTER DATABASE " + ident
		if role != "" {
			prefix = "ALTER ROLE " + quotePGIdent(role) + " IN DATABASE " + ident
		}
		for _, value := range values {
			text, _ := value.(string)
			if line, ok := pgSettingLine(prefix, text); ok {
				add(line)
			}
		}
	}
	if facts.Comment != nil && *facts.Comment != "" {
		if literal, err := services.QuotePGStringLiteral(*facts.Comment); err == nil {
			add("COMMENT ON DATABASE " + ident + " IS " + literal + ";")
		}
	}
	if facts.DB.ConnLimit != nil && *facts.DB.ConnLimit != -1 {
		add("ALTER DATABASE " + ident + " CONNECTION LIMIT " + strconv.Itoa(*facts.DB.ConnLimit) + ";")
	}
	if facts.Tablespace != "" && facts.Tablespace != "pg_default" {
		add("ALTER DATABASE " + ident + " SET TABLESPACE " + quotePGIdent(facts.Tablespace) + ";")
	}
	var rights []any
	if err := pgReadJSON(ctx, host, source.Owner, source.Port, database, pgRightsStatement, &rights); err != nil {
		return nil, err
	}
	out := &transport.PostgreSQLCopyLeftOut{Lines: lines}
	if len(rights) == 2 {
		if count, ok := rights[0].(float64); ok {
			out.RightsObjects = int(count)
		}
		if users, ok := rights[1].([]any); ok {
			for _, user := range users {
				if name, ok := user.(string); ok {
					out.RightsUsers = append(out.RightsUsers, name)
				}
			}
			sort.Strings(out.RightsUsers)
		}
	}
	if len(out.Lines) == 0 && out.RightsObjects == 0 {
		return nil, nil
	}
	return out, nil
}

// pgSettingLine writes one stored setting ("name=value") as the statement
// that sets it again; a list setting is written one literal per element, as
// pg_dump writes it.
func pgSettingLine(prefix, setting string) (string, bool) {
	name, value, ok := strings.Cut(setting, "=")
	if !ok || !pgSettingNameRe.MatchString(name) {
		return "", false
	}
	elements := []string{value}
	if pgListSettings[strings.ToLower(name)] {
		elements = pgSplitListSetting(value)
	}
	literals := make([]string, 0, len(elements))
	for _, element := range elements {
		literal, err := services.QuotePGStringLiteral(element)
		if err != nil {
			return "", false
		}
		literals = append(literals, literal)
	}
	return prefix + " SET " + name + " TO " + strings.Join(literals, ", ") + ";", true
}

// pgSplitListSetting splits a list setting's stored value at its commas
// outside double quotes; a quoted element loses its quotes.
func pgSplitListSetting(value string) []string {
	var elements []string
	var b strings.Builder
	quoted := false
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c == '"' && quoted && i+1 < len(value) && value[i+1] == '"':
			b.WriteByte('"')
			i++
		case c == '"':
			quoted = !quoted
		case c == ',' && !quoted:
			elements = append(elements, strings.TrimSpace(b.String()))
			b.Reset()
		default:
			b.WriteByte(c)
		}
	}
	elements = append(elements, strings.TrimSpace(b.String()))
	return elements
}
