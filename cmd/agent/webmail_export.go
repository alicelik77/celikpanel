package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/alicelik/celikpanel/internal/systemsqlite"
	"github.com/alicelik/celikpanel/internal/transport"
)

// Webmail's own place (D-056) for giving out what it keeps about one mailbox:
// contacts as vCard, the rest as plain JSON. Only here is it known which
// program is the webmail, where its one database for the whole server lies and
// how its tables are named; a second webmail program writes an export of its
// own that answers the same two files.
//
// The live database is never opened here. The panel's own place for the
// server's SQLite files copies it, under the account webmail runs as, into a
// file whose name is removed once it is open; that copy is read
// read-only and serves the mailboxes that follow within ten minutes. The
// contents were written by webmail's users: they are read as data, no view of
// the file runs, and the amount is bounded.
//
// Web postasının bir kutu hakkında tuttuğu bilgileri veren tek yer: kişiler
// vCard, kalanı JSON.

const (
	webmailExportFreshFor = 10 * time.Minute
	webmailExportMaxRows  = 100_000
	webmailExportMaxBytes = 64 << 20
	webmailExportMaxDB    = 2 << 30
	webmailExportSpare    = 64 << 20
	webmailExportPrefix   = ".webmail-export-"
)

// webmailExportCopy is the opened copy; its file has no name any more, so it is
// gone when it is closed and when the Agent ends.
var webmailExportCopy struct {
	sync.Mutex
	db *sql.DB
	at time.Time
}

// dropWebmailExportCopy closes the copy; the caller holds webmailExportCopy.
func dropWebmailExportCopy() {
	if webmailExportCopy.db != nil {
		webmailExportCopy.db.Close()
		webmailExportCopy.db = nil
	}
}

// webmailExportLimits bounds the copy by the size the database has now, with
// room for what is written meanwhile, and never above webmailExportMaxDB.
func webmailExportLimits(path string) (systemsqlite.SnapshotLimits, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return systemsqlite.SnapshotLimits{}, err
	}
	size := info.Size()
	if wal, err := os.Lstat(path + "-wal"); err == nil {
		size += wal.Size()
	}
	return systemsqlite.SnapshotLimits{MaxBytes: min(2*size+webmailExportSpare, webmailExportMaxDB), FreeSpaceFloor: webmailExportSpare}, nil
}

// webmailExportSnapshot copies the live database into file (a seam); found is
// false when this server has no webmail.
var webmailExportSnapshot = func(ctx context.Context, file *os.File) (found bool, err error) {
	for _, definition := range systemSQLiteDefinitions() {
		if definition.ID != systemsqlite.DatabaseRoundcube {
			continue
		}
		if _, err := os.Lstat(definition.Path); errors.Is(err, fs.ErrNotExist) {
			return false, nil
		} else if err != nil {
			return false, err
		}
		limits, err := webmailExportLimits(definition.Path)
		if err != nil {
			return true, err
		}
		// The mail's part of the disk stays free where the copy lies. The
		// copy's workspace is /tmp, often a small piece of memory: only what
		// this database needs is asked for there.
		if free, err := mailCopyFreeBytes(filepath.Dir(file.Name())); err != nil {
			return true, err
		} else if free < transport.MailNightDiskFloorBytes+limits.MaxBytes {
			return true, errors.New("the disk is too full to copy webmail's database")
		}
		return true, systemSQLiteCurrentOperations{workspaceRoot: systemSQLiteOwnerWorkspaceRoot()}.Snapshot(ctx, definition, file, limits)
	}
	return false, nil
}

// webmailExportDatabase gives the copy, made again when it is old; nil when
// this server has no webmail. The caller holds webmailExportCopy.
func webmailExportDatabase(ctx context.Context) (*sql.DB, error) {
	kept := &webmailExportCopy
	if kept.db != nil && time.Since(kept.at) >= 0 && time.Since(kept.at) <= webmailExportFreshFor {
		return kept.db, nil
	}
	dropWebmailExportCopy()
	dir := serviceMutationStateDirectory()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	// What an Agent killed before the name was removed left behind.
	if left, err := filepath.Glob(filepath.Join(dir, webmailExportPrefix+"*")); err == nil {
		for _, name := range left {
			os.Remove(name)
		}
	}
	file, err := os.CreateTemp(dir, webmailExportPrefix+"*")
	if err != nil {
		return nil, err
	}
	defer file.Close()
	defer os.Remove(file.Name())
	found, err := webmailExportSnapshot(ctx, file)
	if err != nil || !found {
		return nil, err
	}
	name := (&url.URL{Scheme: "file", Path: file.Name(), RawQuery: "mode=ro&immutable=1&_pragma=trusted_schema(0)&_pragma=query_only(1)"}).String()
	db, err := sql.Open("sqlite", name)
	if err != nil {
		return nil, err
	}
	// One connection that stays: it holds the file after its name is gone.
	db.SetMaxOpenConns(1)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	kept.db, kept.at = db, time.Now()
	time.AfterFunc(webmailExportFreshFor+time.Minute, func() {
		kept.Lock()
		defer kept.Unlock()
		if kept.db == db {
			dropWebmailExportCopy()
		}
	})
	return db, nil
}

// webmailMailbox is webmail.json.
type webmailMailbox struct {
	Version  int              `json:"version"`
	Address  string           `json:"address"`
	Accounts []webmailAccount `json:"accounts"`
}

// webmailAccount is one webmail user of the address: normally one; webmail
// makes a second when it was once set up with another server name.
type webmailAccount struct {
	Language string `json:"language,omitempty"`
	// Preferences is the program's own stored text, as it is.
	Preferences string              `json:"preferences,omitempty"`
	Identities  []map[string]string `json:"identities,omitempty"`
	Groups      []webmailGroup      `json:"contact_groups,omitempty"`
	Collected   []map[string]string `json:"collected_addresses,omitempty"`
	Responses   []map[string]string `json:"responses,omitempty"`
}

type webmailGroup struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// webmailMailboxExport answers contacts.vcf (nil without contacts) and
// webmail.json; both nil when there is no webmail here or the mailbox never
// used it.
var webmailMailboxExport = exportWebmailMailbox

func exportWebmailMailbox(ctx context.Context, address string) (contacts, settings []byte, err error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	webmailExportCopy.Lock()
	defer webmailExportCopy.Unlock()
	db, err := webmailExportDatabase(ctx)
	if err != nil || db == nil {
		return nil, nil, err
	}
	defer func() {
		if err != nil {
			// The next mailbox starts with a copy made anew.
			dropWebmailExportCopy()
		}
	}()
	x := &webmailExport{ctx: ctx, db: db}
	// A view under a table's name could make reading it run other queries.
	var views int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE type = 'view' AND name IN ('users', 'identities',
		'responses', 'collected_addresses', 'contacts', 'contactgroups', 'contactgroupmembers')`).Scan(&views); err != nil {
		return nil, nil, err
	}
	if views > 0 {
		return nil, nil, errors.New("a table of webmail's database was replaced by a view")
	}
	users := x.rows(`SELECT user_id, language, preferences FROM users WHERE username = ? COLLATE NOCASE ORDER BY user_id LIMIT 20`,
		[]string{"id", "language", "preferences"}, address)
	if x.err != nil || len(users) == 0 {
		return nil, nil, x.err
	}
	out := webmailMailbox{Version: 1, Address: address}
	var cards strings.Builder
	for _, user := range users {
		id := user["id"]
		account := webmailAccount{Language: user["language"], Preferences: user["preferences"]}
		account.Identities = x.rows(`SELECT standard, name, organization, email, "reply-to", bcc, signature, html_signature
			FROM identities WHERE user_id = ? AND del = 0 ORDER BY identity_id`,
			[]string{"standard", "name", "organization", "email", "reply_to", "bcc", "signature", "html_signature"}, id)
		account.Responses = x.optional("responses", `SELECT name, data, is_html FROM responses WHERE user_id = ? AND del = 0 ORDER BY response_id`,
			[]string{"name", "text", "is_html"}, id)
		account.Collected = x.optional("collected_addresses", `SELECT name, email, type FROM collected_addresses WHERE user_id = ? ORDER BY address_id`,
			[]string{"name", "email", "type"}, id)
		for _, group := range x.rows(`SELECT contactgroup_id, name FROM contactgroups WHERE user_id = ? AND del = 0 ORDER BY contactgroup_id`,
			[]string{"id", "name"}, id) {
			one := webmailGroup{Name: group["name"], Members: []string{}}
			for _, member := range x.rows(`SELECT c.name, c.email FROM contactgroupmembers m JOIN contacts c ON c.contact_id = m.contact_id
				WHERE m.contactgroup_id = ? AND c.user_id = ? AND c.del = 0 ORDER BY c.contact_id`, []string{"name", "email"}, group["id"], id) {
				one.Members = append(one.Members, strings.TrimSpace(member["name"]+" <"+member["email"]+">"))
			}
			account.Groups = append(account.Groups, one)
		}
		for _, contact := range x.rows(`SELECT name, email, firstname, surname, vcard FROM contacts WHERE user_id = ? AND del = 0 ORDER BY contact_id`,
			[]string{"name", "email", "firstname", "surname", "vcard"}, id) {
			cards.WriteString(webmailCard(contact))
		}
		out.Accounts = append(out.Accounts, account)
	}
	if x.err != nil {
		return nil, nil, x.err
	}
	settings, err = json.MarshalIndent(out, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	if cards.Len() > 0 {
		contacts = []byte(cards.String())
	}
	return contacts, append(settings, '\n'), nil
}

// webmailExport reads rows as text; the first error stays and every later
// call answers nothing.
type webmailExport struct {
	ctx   context.Context
	db    *sql.DB
	count int
	bytes int
	err   error
}

func (x *webmailExport) optional(table, query string, names []string, args ...any) []map[string]string {
	if x.err != nil {
		return nil
	}
	var there int
	if x.err = x.db.QueryRowContext(x.ctx, `SELECT COUNT(*) FROM sqlite_schema WHERE type = 'table' AND name = ?`, table).Scan(&there); x.err != nil || there == 0 {
		return nil
	}
	return x.rows(query, names, args...)
}

func (x *webmailExport) rows(query string, names []string, args ...any) []map[string]string {
	if x.err != nil {
		return nil
	}
	rows, err := x.db.QueryContext(x.ctx, query, args...)
	if err != nil {
		x.err = err
		return nil
	}
	defer rows.Close()
	var out []map[string]string
	for rows.Next() {
		values, targets := make([]sql.NullString, len(names)), make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if x.err = rows.Scan(targets...); x.err != nil {
			return nil
		}
		row := map[string]string{}
		for i, name := range names {
			if values[i].String != "" {
				row[name] = values[i].String
				x.bytes += len(values[i].String)
			}
		}
		if x.count++; x.count > webmailExportMaxRows || x.bytes > webmailExportMaxBytes {
			x.err = errors.New("the mailbox's webmail data is larger than one copy may hold")
			return nil
		}
		out = append(out, row)
	}
	x.err = rows.Err()
	return out
}

// webmailCard is a contact's own vCard, or one made from its fields.
func webmailCard(contact map[string]string) string {
	card := strings.TrimSpace(strings.ReplaceAll(contact["vcard"], "\r\n", "\n"))
	if strings.HasPrefix(card, "BEGIN:VCARD") && strings.HasSuffix(card, "END:VCARD") {
		return strings.ReplaceAll(card, "\n", "\r\n") + "\r\n"
	}
	escape := strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\r", "", ",", "\\,", ";", "\\;").Replace
	name := contact["name"]
	if name == "" {
		name = strings.TrimSpace(contact["firstname"] + " " + contact["surname"])
	}
	lines := []string{"BEGIN:VCARD", "VERSION:3.0",
		"N:" + escape(contact["surname"]) + ";" + escape(contact["firstname"]) + ";;;", "FN:" + escape(name)}
	for _, email := range strings.Split(contact["email"], ",") {
		if email = strings.TrimSpace(email); email != "" {
			lines = append(lines, "EMAIL;TYPE=INTERNET:"+escape(email))
		}
	}
	return strings.Join(append(lines, "END:VCARD"), "\r\n") + "\r\n"
}
