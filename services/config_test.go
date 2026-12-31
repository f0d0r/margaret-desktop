package services

import (
	"path/filepath"
	"testing"

	"github.com/f0d0r/margaret-desktop/internal/config"
)

func TestConfigServiceDefaultLibraryPath(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(config.LibraryDirEnv, dir)
	service := NewConfigService()

	got, err := service.DefaultLibraryPath()
	if err != nil {
		t.Fatalf("DefaultLibraryPath: %v", err)
	}
	if want := filepath.Clean(dir); got != want {
		t.Fatalf("DefaultLibraryPath = %q, want %q", got, want)
	}
}

func TestConfigServiceSetLocale(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())
	service := NewConfigService()

	if err := service.SetLocale("de"); err != nil {
		t.Fatalf("SetLocale: %v", err)
	}
	cfg, err := service.GetConfig()
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}
	if cfg.Locale != "de" {
		t.Fatalf("Locale = %q, want de", cfg.Locale)
	}
}

func TestConfigServiceRejectsUnsupportedLocale(t *testing.T) {
	t.Setenv(config.DirEnv, t.TempDir())
	service := NewConfigService()

	if err := service.SetLocale("fr"); err == nil {
		t.Fatal("SetLocale accepted unsupported locale")
	}
}
