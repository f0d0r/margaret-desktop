package services

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

func TestStatusServiceRequiresLibrary(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())
	service := NewStatusService(library.NewManager())

	if _, err := service.Status(); err == nil {
		t.Fatal("Status() succeeded without a library")
	}
}

func TestStatusServiceReportsOpenLibrary(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())
	manager := library.NewManager()
	libraryPath := filepath.Join(t.TempDir(), "library")
	if err := manager.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	t.Cleanup(func() { _ = manager.Disconnect() })

	service := NewStatusService(manager)
	status, err := service.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if status.App != "Margaret" {
		t.Fatalf("App = %q", status.App)
	}
	if status.SchemaVersion != 1 {
		t.Fatalf("SchemaVersion = %d, want 1", status.SchemaVersion)
	}
	if status.InitializedAt == "" {
		t.Fatal("InitializedAt is empty")
	}
	if _, err := os.Stat(filepath.Join(libraryPath, "margaret.db")); err != nil {
		t.Fatalf("db file missing: %v", err)
	}
}

func TestLibraryServiceDelegatesToManager(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())
	manager := library.NewManager()
	service := NewLibraryService(manager)

	libraryPath := filepath.Join(t.TempDir(), "library")
	if err := service.OpenLibrary(libraryPath); err != nil {
		t.Fatalf("OpenLibrary: %v", err)
	}
	t.Cleanup(func() { _ = manager.Disconnect() })

	if _, _, err := manager.Session(); err != nil {
		t.Fatalf("Session: %v", err)
	}
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	if cfg.LibraryPath != libraryPath {
		t.Fatalf("config LibraryPath = %q, want %q", cfg.LibraryPath, libraryPath)
	}
}
