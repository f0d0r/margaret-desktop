package library

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/database"
	"github.com/f0d0r/margaret-desktop/internal/db"
)

const databaseFilename = "margaret.db"

// Bootstrap error codes returned as the second value.
const (
	CodeConfigError     = "config_error"
	CodeDatabaseMissing = "database_missing"
	CodeCorruptDatabase = "corrupt_database"
	CodeNewerSchema     = "newer_schema"
	CodeOpenFailed      = "open_failed"
)

// ErrNoLibrary is returned by Session when no library is open.
var ErrNoLibrary = errors.New("no library is open")

type session struct {
	db      *sql.DB
	queries *db.Queries
	root    string
}

// Manager owns the current library database connection and resolves library
// paths from app config. At most one session can be open at a time; opening a
// new one requires Disconnect first.
type Manager struct {
	mu      sync.Mutex
	session *session
}

// NewManager creates a library manager without opening any database.
func NewManager() *Manager {
	return &Manager{}
}

// Bootstrap opens the previously saved library. It returns (true, "") if a
// library is already open, (false, "") when no library is configured yet, and
// (false, code) when a configured library cannot be opened.
func (m *Manager) Bootstrap() (bool, string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.session != nil {
		return true, ""
	}

	cfg, err := config.Load()
	if err != nil {
		log.Printf("library bootstrap: load config: %v", err)
		return false, CodeConfigError
	}
	if cfg.LibraryPath == "" {
		return false, ""
	}

	root, err := filepath.Abs(cfg.LibraryPath)
	if err != nil {
		log.Printf("library bootstrap: resolve library path: %s", err)
		return false, CodeOpenFailed
	}
	root = filepath.Clean(root)

	dbPath := filepath.Join(root, databaseFilename)
	if _, err := os.Stat(dbPath); err != nil {
		log.Printf("library bootstrap: open library database %s: %v", dbPath, err)
		if errors.Is(err, os.ErrNotExist) {
			return false, CodeDatabaseMissing
		}
		return false, CodeOpenFailed
	}

	conn, err := database.Open(dbPath)
	if err != nil {
		log.Printf("library bootstrap: open database: %v", err)
		switch {
		case errors.Is(err, database.ErrCorruptDatabase):
			return false, CodeCorruptDatabase
		case errors.Is(err, database.ErrNewerSchema):
			return false, CodeNewerSchema
		default:
			return false, CodeOpenFailed
		}
	}

	m.session = &session{db: conn, queries: db.New(conn), root: root}
	return true, ""
}

// OpenLibrary validates/creates the library directory, opens or creates the
// database inside it, persists the path in config and stores the session.
// If a session is already open it is left untouched and nil is returned.
func (m *Manager) OpenLibrary(rawPath string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.session != nil {
		return nil
	}

	path := strings.TrimSpace(rawPath)
	if path == "" {
		return errors.New("library path is empty")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve library path: %w", err)
	}
	abs = filepath.Clean(abs)

	info, err := os.Stat(abs)
	switch {
	case errors.Is(err, os.ErrNotExist):
		if err := os.MkdirAll(abs, 0o755); err != nil {
			return fmt.Errorf("create library directory: %w", err)
		}
	case err != nil:
		return fmt.Errorf("inspect library path: %w", err)
	case !info.IsDir():
		return fmt.Errorf("library path is not a directory: %s", abs)
	}

	if err := checkWritable(abs); err != nil {
		return err
	}

	dbPath := filepath.Join(abs, databaseFilename)
	conn, err := database.Open(dbPath)
	if err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("read config: %w", err)
	}
	cfg.LibraryPath = abs
	if err := config.Save(cfg); err != nil {
		_ = conn.Close()
		return fmt.Errorf("save config: %w", err)
	}

	m.session = &session{db: conn, queries: db.New(conn), root: abs}
	return nil
}

// Session returns the current database connection and query wrapper, or
// ErrNoLibrary when no library is open.
func (m *Manager) Session() (*sql.DB, *db.Queries, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil {
		return nil, nil, ErrNoLibrary
	}
	return m.session.db, m.session.queries, nil
}

// currentSession snapshots the active session for internal callers that also
// need fields beyond the DB handle (e.g. the library root path).
func (m *Manager) currentSession() (*session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil {
		return nil, ErrNoLibrary
	}
	return m.session, nil
}

// Disconnect closes the active database connection and clears the session.
// It is the only way to allow another library to be opened.
func (m *Manager) Disconnect() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.session == nil {
		return nil
	}
	err := m.session.db.Close()
	m.session = nil
	return err
}

func checkWritable(dir string) error {
	file, err := os.CreateTemp(dir, ".margaret-write-test-*")
	if err != nil {
		return fmt.Errorf("directory is not writable: %w", err)
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		_ = os.Remove(name)
		return fmt.Errorf("directory is not writable: %w", err)
	}
	if err := os.Remove(name); err != nil {
		return fmt.Errorf("directory is not writable: %w", err)
	}
	return nil
}
