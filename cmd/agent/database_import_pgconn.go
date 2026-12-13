package main

import (
	"context"
	"errors"
	"io"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
)

// pgconnLoadExecutor sends a file's statements over one connection.
type pgconnLoadExecutor struct{ conn *pgconn.PgConn }

func (e pgconnLoadExecutor) Exec(ctx context.Context, sql string) error {
	results, err := e.conn.Exec(ctx, sql).ReadAll()
	if err != nil {
		return err
	}
	for _, result := range results {
		if result.Err != nil {
			return result.Err
		}
	}
	return nil
}

func (e pgconnLoadExecutor) CopyFrom(ctx context.Context, sql string, data io.Reader) error {
	_, err := e.conn.CopyFrom(ctx, data, sql)
	return err
}

// pgLoadConn is one session a file is loaded through (a seam for tests).
type pgLoadConn interface {
	pgLoadExecutor
	// ParameterStatus is what the server reported at sign-in
	// (is_superuser: "on" or "off").
	ParameterStatus(key string) string
	// QueryValues runs one fixed statement and returns its rows as text.
	QueryValues(ctx context.Context, sql string) ([][]string, error)
	Close(ctx context.Context) error
}

// pgconnLoadSession is a pgLoadConn over a real connection.
type pgconnLoadSession struct {
	pgconnLoadExecutor
}

func (s pgconnLoadSession) ParameterStatus(key string) string { return s.conn.ParameterStatus(key) }

func (s pgconnLoadSession) Close(ctx context.Context) error { return s.conn.Close(ctx) }

func (s pgconnLoadSession) QueryValues(ctx context.Context, sql string) ([][]string, error) {
	results, err := s.conn.Exec(ctx, sql).ReadAll()
	if err != nil {
		return nil, err
	}
	var rows [][]string
	for _, result := range results {
		if result.Err != nil {
			return nil, result.Err
		}
		for _, row := range result.Rows {
			values := make([]string, len(row))
			for i, value := range row {
				values[i] = string(value)
			}
			rows = append(rows, values)
		}
	}
	return rows, nil
}

// connectPGAsDatabaseUser signs in to the cluster on port as the database's
// own role, with its password, over loopback TCP (the distributions' default
// pg_hba.conf accepts a password there; peer authentication on the socket
// would need the role's operating-system account).
func connectPGAsDatabaseUser(ctx context.Context, port int, database, user, password string) (pgLoadConn, error) {
	cfg, err := pgDatabaseUserConfig(port, database, user, password, "celikpanel-load")
	if err != nil {
		return nil, err
	}
	cfg.ConnectTimeout = 15 * time.Second
	conn, err := pgconn.ConnectConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return pgconnLoadSession{pgconnLoadExecutor{conn: conn}}, nil
}

// pgDatabaseUserConfig is the one sign-in as a database's own role over
// loopback TCP: the load's (above) and the check of a current password
// (database_password_check.go). The password is set on the config only.
func pgDatabaseUserConfig(port int, database, user, password, application string) (*pgconn.Config, error) {
	if port <= 0 {
		port = 5432
	}
	cfg, err := pgconn.ParseConfig("host=127.0.0.1 port=" + strconv.Itoa(port) + " sslmode=disable")
	if err != nil {
		return nil, err
	}
	cfg.User, cfg.Password, cfg.Database = user, password, database
	cfg.Fallbacks = nil
	cfg.RuntimeParams = map[string]string{"application_name": application}
	return cfg, nil
}

// pgAuthRefusal tells a refused sign-in apart from other failures.
func pgAuthRefusal(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "28P01":
			return "PostgreSQL refused the password CelikPanel has stored for this database's user; it was probably changed outside the panel", true
		case "28000":
			return "PostgreSQL's access rules (pg_hba.conf) do not let this database's user sign in with a password from 127.0.0.1", true
		}
	}
	return "", false
}

func pgErrorText(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		text := pgErr.Message
		if pgErr.Detail != "" {
			text += " (" + pgErr.Detail + ")"
		}
		return text
	}
	return err.Error()
}
