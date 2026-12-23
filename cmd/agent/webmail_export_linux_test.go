//go:build linux

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/systemsqlite"
)

// The tables as the shipped webmail makes them (SQL/sqlite.initial.sql).
const webmailTestSchema = `
CREATE TABLE users (user_id integer NOT NULL PRIMARY KEY, username varchar(128) NOT NULL default '', mail_host varchar(128) NOT NULL default '', created datetime, last_login datetime, language varchar(16), preferences text);
CREATE TABLE identities (identity_id integer NOT NULL PRIMARY KEY, user_id integer NOT NULL, changed datetime, del tinyint NOT NULL default '0', standard tinyint NOT NULL default '0', name varchar(128) NOT NULL, organization varchar(128) default '', email varchar(128) NOT NULL, "reply-to" varchar(128) NOT NULL default '', bcc varchar(128) NOT NULL default '', signature text NOT NULL default '', html_signature tinyint NOT NULL default '0');
CREATE TABLE contacts (contact_id integer NOT NULL PRIMARY KEY, user_id integer NOT NULL, changed datetime, del tinyint NOT NULL default '0', name varchar(128) NOT NULL default '', email text NOT NULL default '', firstname varchar(128) NOT NULL default '', surname varchar(128) NOT NULL default '', vcard text NOT NULL default '', words text NOT NULL default '');
CREATE TABLE contactgroups (contactgroup_id integer NOT NULL PRIMARY KEY, user_id integer NOT NULL, changed datetime, del tinyint NOT NULL default '0', name varchar(128) NOT NULL default '');
CREATE TABLE contactgroupmembers (contactgroup_id integer NOT NULL, contact_id integer NOT NULL default '0', created datetime, PRIMARY KEY (contactgroup_id, contact_id));
CREATE TABLE collected_addresses (address_id integer NOT NULL PRIMARY KEY, user_id integer NOT NULL, changed datetime, name varchar(255) NOT NULL default '', email varchar(255) NOT NULL, type integer NOT NULL);
INSERT INTO users VALUES (1, 'info@example.test', 'localhost', '', '', 'tr_TR', 'a:1:{s:4:"skin";s:7:"elastic";}'), (2, 'other@example.test', 'localhost', '', '', 'en_US', 'OTHER');
INSERT INTO identities (user_id, standard, name, email, "reply-to", signature) VALUES (1, 1, 'Ayşe', 'info@example.test', 'reply@example.test', 'Selam'), (2, 1, 'OTHER', 'other@example.test', '', '');
INSERT INTO contacts (contact_id, user_id, del, name, email, firstname, surname, vcard) VALUES
 (1, 1, 0, 'Bir, Kişi', 'bir@example.test', 'Bir', 'Kişi', ''),
 (2, 1, 0, 'İki', 'iki@example.test', '', '', 'BEGIN:VCARD' || char(10) || 'VERSION:3.0' || char(10) || 'FN:İki' || char(10) || 'END:VCARD'),
 (3, 1, 1, 'DELETED', 'deleted@example.test', '', '', ''),
 (4, 2, 0, 'OTHER', 'theirs@example.test', '', '', '');
INSERT INTO contactgroups (contactgroup_id, user_id, name) VALUES (1, 1, 'İş');
INSERT INTO contactgroupmembers (contactgroup_id, contact_id) VALUES (1, 1), (1, 4);
INSERT INTO collected_addresses (user_id, name, email, type) VALUES (1, '', 'seen@example.test', 1);`

func configureWebmailExportTest(t *testing.T, script string) {
	t.Helper()
	t.Setenv("CELIKPANEL_AGENT_STATE_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "webmail.sqlite3")
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("PRAGMA journal_mode=WAL;" + script); err != nil {
		t.Fatal(err)
	}
	db.Close()
	drop := func() {
		webmailExportCopy.Lock()
		defer webmailExportCopy.Unlock()
		dropWebmailExportCopy()
	}
	drop()
	saved := webmailExportSnapshot
	webmailExportSnapshot = func(_ context.Context, file *os.File) (bool, error) {
		in, err := os.Open(path)
		if err != nil {
			return false, err
		}
		defer in.Close()
		_, err = io.Copy(file, in)
		return true, err
	}
	t.Cleanup(func() { webmailExportSnapshot = saved; drop() })
}

func TestWebmailExportGivesOneMailboxItsOwnDataOnly(t *testing.T) {
	configureWebmailExportTest(t, webmailTestSchema)
	contacts, settings, err := exportWebmailMailbox(context.Background(), "info@example.test")
	if err != nil {
		t.Fatal(err)
	}
	if text := string(contacts); strings.Count(text, "BEGIN:VCARD\r\n") != 2 || !strings.Contains(text, `FN:Bir\, Kişi`) || !strings.Contains(text, "FN:İki\r\n") {
		t.Fatalf("contacts = %q", text)
	}
	if all := string(contacts) + string(settings); strings.Contains(all, "OTHER") || strings.Contains(all, "theirs@") || strings.Contains(all, "deleted@") {
		t.Fatalf("another mailbox's or deleted data: %s", all)
	}
	var out webmailMailbox
	if err := json.Unmarshal(settings, &out); err != nil || len(out.Accounts) != 1 {
		t.Fatalf("%v %s", err, settings)
	}
	one := out.Accounts[0]
	if one.Language != "tr_TR" || !strings.Contains(one.Preferences, "elastic") || one.Identities[0]["reply_to"] != "reply@example.test" ||
		one.Groups[0].Members[0] != "Bir, Kişi <bir@example.test>" || len(one.Groups[0].Members) != 1 || one.Collected[0]["email"] != "seen@example.test" {
		t.Fatalf("settings = %s", settings)
	}
	contacts, settings, err = exportWebmailMailbox(context.Background(), "never@example.test")
	if err != nil || contacts != nil || settings != nil {
		t.Fatalf("a mailbox that never used webmail: %v %s %s", err, contacts, settings)
	}
	if left, _ := os.ReadDir(os.Getenv("CELIKPANEL_AGENT_STATE_DIR")); len(left) != 0 {
		t.Fatalf("the copy of the database has a name: %v", left)
	}
}

func TestWebmailExportRefusesAViewInPlaceOfATable(t *testing.T) {
	configureWebmailExportTest(t, webmailTestSchema+`DROP TABLE contacts; CREATE VIEW contacts AS SELECT 1 AS contact_id, 1 AS user_id, 0 AS del, 'x' AS name, 'x' AS email, '' AS firstname, '' AS surname, '' AS vcard;`)
	if _, _, err := exportWebmailMailbox(context.Background(), "info@example.test"); err == nil || !strings.Contains(err.Error(), "replaced by a view") {
		t.Fatalf("a view was read: %v", err)
	}
}

// A small database must fit through a small /tmp: a server with little memory
// has one of 1 to 2 GiB, and asking for the largest size there left webmail's
// contacts out of every nightly copy.
func TestWebmailExportAsksForWhatTheDatabaseNeeds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "webmail.db")
	need := func(size, wal int64) systemsqlite.SnapshotLimits {
		t.Helper()
		for name, bytes := range map[string]int64{path: size, path + "-wal": wal} {
			file, err := os.Create(name)
			mustDo(t, err)
			mustDo(t, errors.Join(file.Truncate(bytes), file.Close()))
		}
		limits, err := webmailExportLimits(path)
		mustDo(t, err)
		return limits
	}
	if got := need(512<<10, 0); got.MaxBytes+got.FreeSpaceFloor > 256<<20 {
		t.Fatalf("half a MiB asks for %d", got.MaxBytes+got.FreeSpaceFloor)
	}
	if got := need(100<<20, 50<<20); got.MaxBytes < 150<<20 {
		t.Fatalf("what waits in the -wal file is not counted: %d", got.MaxBytes)
	}
	if got := need(3<<30, 0); got.MaxBytes != webmailExportMaxDB {
		t.Fatalf("the largest size: %d", got.MaxBytes)
	}
	if _, err := webmailExportLimits(path + ".none"); err == nil {
		t.Fatal("a missing database has a size")
	}
}
