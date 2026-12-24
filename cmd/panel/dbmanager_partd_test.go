package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/alicelik/celikpanel/internal/transport"
)

// TestDBManagerNoMailBlockClosesOnlyPostgreSQL (fix round 1 of part D, 11
// December 2026): a PostgreSQL engine the Agent marks closed refuses Open for
// that engine's databases with DBM_NO_MAIL_BLOCK, an unmet prerequisite the
// server's administrator clears; MariaDB databases on the same server open.
// The administrator's words name what is missing; everyone else is told to
// tell the administrator and that the database itself works.
func TestDBManagerNoMailBlockClosesOnlyPostgreSQL(t *testing.T) {
	engines := []transport.DBManagerEngine{
		{Engine: "mariadb", Socket: "/run/mysqld/mysqld.sock"},
		{Engine: "postgresql", Version: "17", Cluster: "main", Port: 5432, Online: true, Closed: "DBM_NO_MAIL_BLOCK"},
	}
	_, err := dbmEngineCheck(dbmTarget{Engine: "postgresql", Port: 5432}, engines)
	var refused *dbmSeamRefusal
	if !errors.As(err, &refused) || refused.Code != string(dbmCodeNoMailBlock) {
		t.Fatalf("PostgreSQL: %v", err)
	}
	if got, err := dbmEngineCheck(dbmTarget{Engine: "mariadb"}, engines); err != nil || got.Socket != "/run/mysqld/mysqld.sock" {
		t.Fatalf("MariaDB: %+v %v", got, err)
	}
	engines[1].Closed = ""
	if _, err := dbmEngineCheck(dbmTarget{Engine: "postgresql", Port: 5432}, engines); err != nil {
		t.Fatalf("PostgreSQL open again: %v", err)
	}
	if row := dbmStateFor(dbmCodeNoMailBlock); row.Kind != dbmKindPrerequisite || row.Who != dbmWhoAdmin {
		t.Fatalf("row %+v", row)
	}
	everyone, admin := dbmWordsAs(dbmCodeNoMailBlock, 0, false), dbmWordsAs(dbmCodeNoMailBlock, 0, true)
	if !strings.Contains(everyone["en"], "Tell the server's administrator") || !strings.Contains(everyone["tr"], "Sunucu yöneticisine söyleyin") ||
		!strings.Contains(everyone["en"], "The database itself works") || strings.Contains(everyone["en"], "nftables") || strings.Contains(everyone["tr"], "nftables") {
		t.Fatalf("everyone's words: %q", everyone)
	}
	if !strings.Contains(admin["en"], "nftables") || !strings.Contains(admin["en"], "unified cgroup hierarchy") || !strings.Contains(admin["en"], "the next Open") ||
		!strings.Contains(admin["en"], "MariaDB databases open as before") || !strings.Contains(admin["tr"], "nftables") || !strings.Contains(admin["tr"], "kendiliğinden") {
		t.Fatalf("the administrator's words: %q", admin)
	}
}
