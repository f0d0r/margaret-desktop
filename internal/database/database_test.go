package database

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestOpenAppliesMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "margaret.db")

	conn, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	defer func() { _ = conn.Close() }()

	version, err := Version(conn)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if version != 1 {
		t.Fatalf("version = %d, want 1", version)
	}

	latest, err := LatestVersion()
	if err != nil {
		t.Fatalf("latest version: %v", err)
	}
	if latest != version {
		t.Fatalf("LatestVersion() = %d, applied version = %d", latest, version)
	}

	var tableCount int
	if err := conn.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type = 'table' AND name IN (
			'authors', 'publishers', 'series', 'books', 'book_authors',
			'book_files', 'shelves', 'shelf_rules', 'shelf_books',
			'tags', 'book_tags', 'book_languages', 'book_identifiers'
		)`).Scan(&tableCount); err != nil {
		t.Fatalf("count tables: %v", err)
	}
	if tableCount != 13 {
		t.Fatalf("library tables = %d, want 13", tableCount)
	}
}

func TestOpenIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "margaret.db")

	first, err := Open(path)
	if err != nil {
		t.Fatalf("first open: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close first: %v", err)
	}

	second, err := Open(path)
	if err != nil {
		t.Fatalf("second open: %v", err)
	}
	defer func() { _ = second.Close() }()

	version, err := Version(second)
	if err != nil {
		t.Fatalf("version: %v", err)
	}
	if version != 1 {
		t.Fatalf("version = %d, want 1", version)
	}
}

func TestOpenCorruptDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "margaret.db")
	if err := os.WriteFile(path, []byte("this is not a sqlite database"), 0o600); err != nil {
		t.Fatal(err)
	}

	conn, err := Open(path)
	if conn != nil {
		_ = conn.Close()
	}
	if !errors.Is(err, ErrCorruptDatabase) {
		t.Fatalf("Open() error = %v, want ErrCorruptDatabase", err)
	}
}

func TestOpenRejectsNewerSchema(t *testing.T) {
	path := filepath.Join(t.TempDir(), "margaret.db")

	conn, err := Open(path)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := conn.Exec(`UPDATE goose_db_version SET version_id = 999`); err != nil {
		t.Fatalf("bump version: %v", err)
	}
	if err := conn.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	reopened, err := Open(path)
	if reopened != nil {
		_ = reopened.Close()
	}
	if !errors.Is(err, ErrNewerSchema) {
		t.Fatalf("Open() error = %v, want ErrNewerSchema", err)
	}
}
