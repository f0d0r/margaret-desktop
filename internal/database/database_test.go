// SPDX-License-Identifier: AGPL-3.0-or-later

package database

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/db"
)

func TestOpenAppliesMigrationsAndQueriesWork(t *testing.T) {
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

	initializedAt, err := db.New(conn).GetMeta(context.Background(), "initialized_at")
	if err != nil {
		t.Fatalf("get meta: %v", err)
	}
	if initializedAt == "" {
		t.Fatal("initialized_at is empty")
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

func TestPathEnvOverride(t *testing.T) {
	t.Setenv("MARGARET_DB_PATH", "/tmp/custom.db")
	if got := Path(); got != "/tmp/custom.db" {
		t.Fatalf("Path() = %q, want /tmp/custom.db", got)
	}
}
