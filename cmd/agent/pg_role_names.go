package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/transport"
)

// PostgreSQL roles named like system accounts (R4a, 3 December 2026;
// transport/postgresql_role_names.go).
//
// On Debian and Ubuntu every cluster's pg_hba.conf gives local socket
// connections the "peer" rule (pg_createcluster's default; the lab read
// "local all all peer" on both systems). A system account X then signs in
// over the socket as the role X without a password. CelikPanel does not
// change those lines: the file is the owner's (D-022), and the Agent's own
// access as the cluster's owner relies on them. So the names are kept apart
// instead, both ways and before anything is written:
//
//   - a new site is refused when the system account it would get is the name
//     of a role of any PostgreSQL cluster on this server (CreateSite);
//   - a new PostgreSQL database user (the one made with a database, or an
//     added one) is refused when its name is a system account's name.
//
// Roles are read from every cluster. A cluster that does not run is read
// from its own files (pg_authid's heap file, as the leftover check does); a
// cluster that can be read neither way is "unread", and a site is then
// refused with that reason (it can be tried again): an installed PostgreSQL
// whose roles cannot be read never lets a site through silently. A server
// without PostgreSQL has no roles. Nothing here changes a role or an account.
//
// Sistem hesabı adında PostgreSQL rolü: yeni site ve yeni veritabanı
// kullanıcısı, hiçbir şey yazılmadan reddedilir; okunamayan küme siteyi
// sessizce geçirmez.

// pgRoleNamesStatement lists every role of a cluster and whether it can sign
// in, one per line ("role=<name><US><true|false>").
const pgRoleNamesStatement = "SELECT 'role=' || rolname || chr(31) || rolcanlogin::text FROM pg_catalog.pg_roles;"

// pgRoleAskedName: the names asked are system account names CelikPanel makes
// or reads (letters, digits, underscores; at most 63 characters, the longest
// role name).
var pgRoleAskedName = regexp.MustCompile(transport.PostgreSQLRoleNameAsked)

const (
	pgRoleNamesAskedCap = transport.PostgreSQLRoleNamesAskedMax
	// pgAuthidReadCap bounds the read of a stopped cluster's role file.
	pgAuthidReadCap = 16 << 20
	// pgRoleNamesBudget bounds one whole read (the Panel waits 60 seconds).
	pgRoleNamesBudget = 45 * time.Second
)

// accountRoleNamesMu keeps a site account's check and creation apart from a
// PostgreSQL user's check and creation: neither name can be taken between
// the other's check and its write.
var accountRoleNamesMu sync.Mutex

var (
	// pgSingleServerInstalled: where postgresql-common is not there (one
	// PostgreSQL), whether a PostgreSQL server program is installed.
	pgSingleServerInstalled = func() bool {
		_, err := exec.LookPath("postgres")
		return err == nil
	}
	// pgSingleServerRoleNames runs the statement with the Agent's own runner.
	pgSingleServerRoleNames = func(context.Context) (string, error) {
		run, err := postgreSQLStatementFor(0)
		if err != nil {
			return "", err
		}
		out, err := run(pgRoleNamesStatement)
		if err != nil {
			if text := strings.TrimSpace(string(out)); text != "" {
				return "", errors.New(boundedText(text, 200))
			}
			return "", err
		}
		return string(out), nil
	}
	// pgAuthidRead reads a stopped cluster's pg_authid heap file (no link
	// followed, bounded). The size is read from the opened file itself (no
	// second look-up by its path) before any byte, so a file over the bound
	// is never read as a shorter one (review S4): its whole pages would parse,
	// and a role on a page after the bound would be missed without a word.
	pgAuthidRead = func(path string) ([]byte, error) {
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if !info.Mode().IsRegular() {
			return nil, fmt.Errorf("%s is not a plain file", path)
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer file.Close()
		opened, err := file.Stat()
		if err != nil {
			return nil, err
		}
		if !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
			return nil, fmt.Errorf("%s changed while it was opened", path)
		}
		return pgAuthidReadWhole(file, opened.Size())
	}
	// pgAuthidRead's errors that say why a role file was not read whole.
	errPGAuthidTooLarge   = errors.New("it is larger than the 16 MiB CelikPanel reads")
	errPGAuthidNotPages   = errors.New("its size is not a whole number of 8 KiB pages")
	errPGAuthidShortRead  = errors.New("fewer bytes could be read than its size")
	errPGAuthidGrewInRead = errors.New("it grew while it was read")
	// pgRoleNameAccountLookup finds a system account by name (a variable for
	// tests).
	pgRoleNameAccountLookup = user.Lookup
)

// pgAuthidReadWhole reads exactly size bytes of an opened role file, or says
// why it cannot: over pgAuthidReadCap, not whole pages, a short read or a file
// that grew. Each of these makes the cluster "unread", never a clean prefix.
func pgAuthidReadWhole(r io.Reader, size int64) ([]byte, error) {
	switch {
	case size > pgAuthidReadCap:
		return nil, fmt.Errorf("%w (%d bytes)", errPGAuthidTooLarge, size)
	case size <= 0 || size%pgPageSize != 0:
		return nil, fmt.Errorf("%w (%d bytes)", errPGAuthidNotPages, size)
	}
	data := make([]byte, size)
	if n, err := io.ReadFull(r, data); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, fmt.Errorf("%w (%d of %d bytes)", errPGAuthidShortRead, n, size)
		}
		return nil, err
	}
	var more [1]byte
	if n, _ := r.Read(more[:]); n > 0 {
		return nil, errPGAuthidGrewInRead
	}
	return data, nil
}

// parsePGRoleNames reads pgRoleNamesStatement's answer: role -> can sign in.
func parsePGRoleNames(out string) map[string]bool {
	roles := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "role=")
		if !ok {
			continue
		}
		name, login, found := strings.Cut(rest, "\x1f")
		if !found || name == "" {
			continue
		}
		roles[name] = roles[name] || strings.TrimSpace(login) == "true"
	}
	return roles
}

func pgRoleClusterLabel(cluster transport.PostgreSQLCluster) string {
	return "PostgreSQL " + pgClusterRef(cluster.Version, cluster.Name)
}

// pgStoppedClusterRoles reads the roles of a cluster that does not run from
// its own files: every role made after initdb (pg_authid's heap file of
// PostgreSQL 12 and later), whether it can sign in or not.
func pgStoppedClusterRoles(cluster transport.PostgreSQLCluster) (map[string]bool, error) {
	if major, _ := strconv.Atoi(cluster.Version); major < 12 {
		return nil, errors.New("its roles cannot be read from its files before PostgreSQL 12")
	}
	if cluster.DataDirectory == "" || !filepath.IsAbs(cluster.DataDirectory) {
		return nil, errors.New("its data directory is not named")
	}
	data, err := pgAuthidRead(filepath.Join(filepath.Clean(cluster.DataDirectory), "global", "1260"))
	if err != nil {
		return nil, fmt.Errorf("its role file could not be read (%s)", boundedText(err.Error(), 120))
	}
	names, ok := pgAuthidUserRoles(data)
	if !ok {
		return nil, errors.New("its role file could not be read as PostgreSQL pages")
	}
	roles := map[string]bool{}
	for _, name := range names {
		roles[name] = true
	}
	return roles, nil
}

// pgRoleNamesRead answers which of names are roles of a cluster on this
// server. Read only; every cluster is asked within pgReadBound.
func pgRoleNamesRead(ctx context.Context, host pgClusterHost, names []string) transport.PostgreSQLRoleNamesResponse {
	resp := transport.PostgreSQLRoleNamesResponse{Found: []transport.PostgreSQLRoleNameFound{}, Unread: []transport.PostgreSQLRoleNamesUnread{}}
	if len(names) > pgRoleNamesAskedCap {
		resp.Error = "too many names were asked"
		return resp
	}
	asked := map[string]bool{}
	for _, name := range names {
		if !pgRoleAskedName.MatchString(name) {
			resp.Error = "a name asked is not a system account name CelikPanel makes"
			return resp
		}
		asked[name] = true
	}
	found := func(roles map[string]bool, cluster string, port int, fromFiles bool) {
		var hits []string
		for name := range roles {
			if asked[name] {
				hits = append(hits, name)
			}
		}
		sort.Strings(hits)
		for _, name := range hits {
			resp.Found = append(resp.Found, transport.PostgreSQLRoleNameFound{Name: name, Cluster: cluster, Port: port, Login: roles[name], FromFiles: fromFiles})
		}
	}
	if host.family() != "apt" {
		if !pgSingleServerInstalled() {
			return resp
		}
		resp.Installed = true
		readCtx, cancel := context.WithTimeout(ctx, pgReadBound)
		out, err := pgSingleServerRoleNames(readCtx)
		cancel()
		if err != nil {
			resp.Unread = append(resp.Unread, transport.PostgreSQLRoleNamesUnread{Cluster: "PostgreSQL", Reason: "it did not answer: " + boundedText(err.Error(), 200)})
			return resp
		}
		found(parsePGRoleNames(out), "PostgreSQL", 0, false)
		return resp
	}
	readCtx, cancel := context.WithTimeout(ctx, pgReadBound)
	out, err := host.lsclusters(readCtx)
	cancel()
	if errors.Is(err, errPGLsclustersMissing) {
		// No postgresql-common: no PostgreSQL on this server.
		return resp
	}
	resp.Installed = true
	if err != nil {
		resp.Unread = append(resp.Unread, transport.PostgreSQLRoleNamesUnread{Cluster: "PostgreSQL", Reason: "its clusters could not be listed: " + boundedText(err.Error(), 200)})
		return resp
	}
	for _, cluster := range parsePGLsClusters(out) {
		label := pgRoleClusterLabel(cluster)
		if !cluster.Online {
			roles, err := pgStoppedClusterRoles(cluster)
			if err != nil {
				resp.Unread = append(resp.Unread, transport.PostgreSQLRoleNamesUnread{Cluster: label, Port: cluster.Port, Reason: "it does not run and " + err.Error()})
				continue
			}
			found(roles, label, cluster.Port, true)
			continue
		}
		if !pgOwnerRe.MatchString(cluster.Owner) {
			resp.Unread = append(resp.Unread, transport.PostgreSQLRoleNamesUnread{Cluster: label, Port: cluster.Port, Reason: "its owner is not an account CelikPanel can ask as"})
			continue
		}
		queryCtx, cancel := context.WithTimeout(ctx, pgReadBound)
		answer, err := host.query(queryCtx, cluster.Owner, cluster.Port, "postgres", pgRoleNamesStatement)
		cancel()
		if err != nil {
			resp.Unread = append(resp.Unread, transport.PostgreSQLRoleNamesUnread{Cluster: label, Port: cluster.Port, Reason: "it did not answer: " + boundedText(err.Error(), 200)})
			continue
		}
		found(parsePGRoleNames(answer), label, cluster.Port, false)
	}
	return resp
}

// readPGRoleNames is the read with the host's own clusters.
func readPGRoleNames(names []string) transport.PostgreSQLRoleNamesResponse {
	ctx, cancel := context.WithTimeout(context.Background(), pgRoleNamesBudget)
	defer cancel()
	return pgRoleNamesRead(ctx, pgClusterHostActive(), names)
}

// PostgreSQLRoleNamesV1 is the read; it changes nothing.
func (a *Agent) PostgreSQLRoleNamesV1(req *transport.PostgreSQLRoleNamesRequest, resp *transport.PostgreSQLRoleNamesResponse) error {
	if req == nil || resp == nil {
		return errors.New("request and response are required")
	}
	*resp = readPGRoleNames(req.Names)
	return nil
}

// siteAccountRoleRefusal says why a site's account name cannot be made:
// the error code and the cluster(s) concerned, or "" when the name is free.
func siteAccountRoleRefusal(read transport.PostgreSQLRoleNamesResponse, account string) (code, detail string) {
	if read.Error != "" {
		return transport.SiteAccountDatabaseRolesUnread, "the roles could not be asked: " + read.Error
	}
	var clusters []string
	for _, hit := range read.Found {
		if hit.Name == account {
			clusters = append(clusters, hit.Cluster)
		}
	}
	if len(clusters) > 0 {
		return transport.SiteAccountDatabaseRole, strings.Join(clusters, ", ")
	}
	if len(read.Unread) > 0 {
		var lines []string
		for _, unread := range read.Unread {
			lines = append(lines, unread.Cluster+": "+unread.Reason)
		}
		return transport.SiteAccountDatabaseRolesUnread, strings.Join(lines, "; ")
	}
	return "", ""
}

// databaseUserNameIsAccount: name is a system account's name on this server
// (any account, not only sites'). An error means the accounts could not be
// read.
func databaseUserNameIsAccount(name string) (bool, error) {
	_, err := pgRoleNameAccountLookup(name)
	if err == nil {
		return true, nil
	}
	var unknown user.UnknownUserError
	if errors.As(err, &unknown) {
		return false, nil
	}
	return false, err
}

// refusePGUserNamedLikeAccount is the database side's check: a new
// PostgreSQL user whose name is a system account's name is refused (true),
// with the words in errorText; nothing has run.
func refusePGUserNamedLikeAccount(name string) (refused, reserved bool, errorText string) {
	is, err := databaseUserNameIsAccount(name)
	if err != nil {
		return true, false, "the server's accounts could not be read to check the name " + name + "; nothing was changed"
	}
	if is {
		return true, true, "the name " + name + " is a system account's name on this server; PostgreSQL would let that account sign in as this database user without a password; nothing was changed"
	}
	return false, false, ""
}
