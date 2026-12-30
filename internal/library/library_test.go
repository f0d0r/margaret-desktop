package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/database"
)

func setupIsolatedConfig(t *testing.T) string {
	t.Helper()
	configDir := t.TempDir()
	t.Setenv(config.DirEnv, configDir)
	return configDir
}

func TestBootstrapWithoutConfigReturnsNotOpen(t *testing.T) {
	setupIsolatedConfig(t)

	open, code := NewManager().Bootstrap()
	if code != "" {
		t.Fatalf("Bootstrap code = %q, want empty", code)
	}
	if open {
		t.Fatal("Bootstrap returned true without config")
	}
}

func TestBootstrapWithMissingDatabaseReturnsError(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := filepath.Join(t.TempDir(), "missing-library")
	if err := config.Save(config.Config{Version: config.CurrentVersion, LibraryPath: libraryPath}); err != nil {
		t.Fatal(err)
	}

	open, code := NewManager().Bootstrap()
	if code != CodeDatabaseMissing {
		t.Fatalf("Bootstrap code = %q, want %q", code, CodeDatabaseMissing)
	}
	if open {
		t.Fatal("Bootstrap returned true with missing library database")
	}
	if _, statErr := os.Stat(filepath.Join(libraryPath, databaseFilename)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("Bootstrap created database file: %v", statErr)
	}
}

func TestBootstrapReportsCorruptSavedLibrary(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(libraryPath, databaseFilename), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := config.Save(config.Config{Version: config.CurrentVersion, LibraryPath: libraryPath}); err != nil {
		t.Fatal(err)
	}

	open, code := NewManager().Bootstrap()
	if open {
		t.Fatal("Bootstrap returned true for corrupt database")
	}
	if code != CodeCorruptDatabase {
		t.Fatalf("Bootstrap code = %q, want %q", code, CodeCorruptDatabase)
	}
}

func TestOpenLibraryCreatesDatabaseAndPersistsConfig(t *testing.T) {
	setupIsolatedConfig(t)
	if err := config.Save(config.Config{Version: config.CurrentVersion, Locale: "de"}); err != nil {
		t.Fatal(err)
	}
	libraryPath := filepath.Join(t.TempDir(), "books")

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}

	wantDB := filepath.Join(libraryPath, databaseFilename)
	if _, err := os.Stat(wantDB); err != nil {
		t.Fatalf("database file not created: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if cfg.LibraryPath != libraryPath {
		t.Fatalf("config LibraryPath = %q, want %q", cfg.LibraryPath, libraryPath)
	}
	if cfg.Locale != "de" {
		t.Fatalf("config Locale = %q, want de", cfg.Locale)
	}

	conn, queries, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	initializedAt, err := queries.GetMeta(context.Background(), "initialized_at")
	if err != nil {
		t.Fatalf("GetMeta: %v", err)
	}
	if initializedAt == "" {
		t.Fatal("initialized_at is empty")
	}
	if version, err := database.Version(conn); err != nil || version != 1 {
		t.Fatalf("database version = %d, err = %v, want 1", version, err)
	}
	if err := manager.Disconnect(); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}

	reopened := NewManager()
	open, code := reopened.Bootstrap()
	if code != "" {
		t.Fatalf("Bootstrap reopened code: %q", code)
	}
	if !open {
		t.Fatal("Bootstrap reopened returned false")
	}
	if err := reopened.Disconnect(); err != nil {
		t.Fatalf("reopened Disconnect: %v", err)
	}
}

func TestOpenLibraryValidation(t *testing.T) {
	setupIsolatedConfig(t)

	manager := NewManager()
	if err := manager.OpenLibrary("   "); err == nil {
		t.Fatal("OpenLibrary accepted empty path")
	}

	filePath := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(filePath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.OpenLibrary(filePath); err == nil {
		t.Fatal("OpenLibrary accepted file path")
	}
}

func TestOpenLibraryRejectsReadOnlyDirectory(t *testing.T) {
	setupIsolatedConfig(t)
	if os.Geteuid() == 0 {
		t.Skip("root can write to read-only directories")
	}
	libraryPath := t.TempDir()
	if err := os.Chmod(libraryPath, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(libraryPath, 0o755) })

	if err := NewManager().OpenLibrary(libraryPath); err == nil {
		t.Fatal("OpenLibrary accepted read-only directory")
	}
}

func TestOpenLibraryCorruptDatabase(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := t.TempDir()
	if err := os.WriteFile(filepath.Join(libraryPath, databaseFilename), []byte("garbage"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := NewManager().OpenLibrary(libraryPath)
	if !errors.Is(err, database.ErrCorruptDatabase) {
		t.Fatalf("OpenLibrary error = %v, want ErrCorruptDatabase", err)
	}
}

func TestOpenLibraryNewerSchema(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := t.TempDir()

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("initial OpenLibrary: %v", err)
	}
	latest, err := database.LatestVersion()
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := manager.Session()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE goose_db_version SET version_id = ?`, latest+1); err != nil {
		t.Fatal(err)
	}
	_ = manager.Disconnect()

	err = NewManager().OpenLibrary(libraryPath)
	if !errors.Is(err, database.ErrNewerSchema) {
		t.Fatalf("OpenLibrary error = %v, want ErrNewerSchema", err)
	}
}

func TestBootstrapReportsNewerSchema(t *testing.T) {
	setupIsolatedConfig(t)
	libraryPath := t.TempDir()

	manager := NewManager()
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("initial OpenLibrary: %v", err)
	}
	latest, err := database.LatestVersion()
	if err != nil {
		t.Fatal(err)
	}
	conn, _, err := manager.Session()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(`UPDATE goose_db_version SET version_id = ?`, latest+1); err != nil {
		t.Fatal(err)
	}
	_ = manager.Disconnect()

	open, code := NewManager().Bootstrap()
	if open {
		t.Fatal("Bootstrap returned true for newer schema")
	}
	if code != CodeNewerSchema {
		t.Fatalf("Bootstrap code = %q, want %q", code, CodeNewerSchema)
	}
}

func TestOpenLibraryDoesNotReconnectWhileOpen(t *testing.T) {
	setupIsolatedConfig(t)
	first := filepath.Join(t.TempDir(), "first")
	second := filepath.Join(t.TempDir(), "second")

	manager := NewManager()
	if err := manager.OpenLibrary(first); err != nil {
		t.Fatalf("OpenLibrary first: %v", err)
	}
	firstConn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session: %v", err)
	}
	if err := manager.OpenLibrary(second); err != nil {
		t.Fatalf("OpenLibrary second: %v", err)
	}
	secondConn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session after second OpenLibrary: %v", err)
	}
	if secondConn != firstConn {
		t.Fatal("OpenLibrary replaced the active connection")
	}

	if _, err := os.Stat(filepath.Join(second, databaseFilename)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("second library was opened while a session was active: %v", err)
	}

	if err := manager.Disconnect(); err != nil {
		t.Fatalf("Disconnect: %v", err)
	}
	if _, _, err := manager.Session(); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("Session after Disconnect = %v, want ErrNoLibrary", err)
	}

	if err := manager.OpenLibrary(second); err != nil {
		t.Fatalf("OpenLibrary after Disconnect: %v", err)
	}
	reopenedConn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session after reopen: %v", err)
	}
	if reopenedConn == firstConn {
		t.Fatal("Session still returns the disconnected connection")
	}
	if _, err := os.Stat(filepath.Join(second, databaseFilename)); err != nil {
		t.Fatalf("second library was not opened after Disconnect: %v", err)
	}
	t.Cleanup(func() { _ = manager.Disconnect() })
}

func TestBootstrapKeepsExistingSession(t *testing.T) {
	setupIsolatedConfig(t)
	first := filepath.Join(t.TempDir(), "first")
	manager := NewManager()
	if err := manager.OpenLibrary(first); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	t.Cleanup(func() { _ = manager.Disconnect() })
	beforeConn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session before Bootstrap: %v", err)
	}

	open, code := manager.Bootstrap()
	if !open || code != "" {
		t.Fatalf("Bootstrap = (%v, %q), want (true, empty)", open, code)
	}
	afterConn, _, err := manager.Session()
	if err != nil {
		t.Fatalf("Session after Bootstrap: %v", err)
	}
	if afterConn != beforeConn {
		t.Fatal("Bootstrap replaced the open connection")
	}
}
