// Package database opens the Margaret SQLite database and applies pending
// schema migrations with goose.
package database

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

var (
	// ErrCorruptDatabase is returned when the file is not a valid SQLite database.
	ErrCorruptDatabase = errors.New("database file is corrupt or not a SQLite database")
	// ErrNewerSchema is returned when the database was created by a newer version
	// of Margaret with a schema version this build does not know about.
	ErrNewerSchema = errors.New("database schema is newer than this version of Margaret")
)

// Open opens the SQLite database at path, creating parent directories and
// applying pending migrations. The returned connection is limited to a single
// connection so writes are serialized.
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" {
		if dir := filepath.Dir(path); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create database directory: %w", err)
			}
		}
	}

	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := goose.SetDialect("sqlite3"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("set goose dialect: %w", err)
	}
	goose.SetBaseFS(migrationsFS)
	goose.SetLogger(goose.NopLogger())

	current, err := Version(db)
	if err != nil {
		_ = db.Close()
		if isCorruptionError(err) {
			return nil, fmt.Errorf("%w: %v", ErrCorruptDatabase, err)
		}
		return nil, err
	}

	latest, err := LatestVersion()
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	if current > latest {
		_ = db.Close()
		return nil, fmt.Errorf(
			"%w: database version %d, supported version %d",
			ErrNewerSchema, current, latest,
		)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		_ = db.Close()
		if isCorruptionError(err) {
			return nil, fmt.Errorf("%w: %v", ErrCorruptDatabase, err)
		}
		return nil, fmt.Errorf("apply migrations: %w", err)
	}
	return db, nil
}

// Version returns the highest applied goose migration version.
func Version(db *sql.DB) (int64, error) {
	version, err := goose.GetDBVersion(db)
	if err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return version, nil
}

// LatestVersion returns the highest version number of the embedded migrations.
func LatestVersion() (int64, error) {
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return 0, fmt.Errorf("read embedded migrations: %w", err)
	}

	var latest int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		prefix, _, ok := strings.Cut(entry.Name(), "_")
		if !ok {
			continue
		}
		version, err := strconv.ParseInt(prefix, 10, 64)
		if err != nil {
			continue
		}
		if version > latest {
			latest = version
		}
	}
	return latest, nil
}

func isCorruptionError(err error) bool {
	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"file is not a database",
		"not a database",
		"malformed",
		"corrupt",
		"unsupported file format",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}
