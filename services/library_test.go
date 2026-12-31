package services

import (
	"path/filepath"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
	"github.com/f0d0r/margaret-desktop/internal/library"
)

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
