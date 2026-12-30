// Package config stores app-level settings. Production builds keep them in
// the OS user config directory; dev builds keep them under the project's data/.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CurrentVersion is the schema version written to new config files.
const CurrentVersion = 1

// DirEnv overrides the default config directory (useful for tests and dev).
const DirEnv = "MARGARET_CONFIG_DIR"

// LibraryDirEnv overrides the dev/default library directory.
const LibraryDirEnv = "MARGARET_LIBRARY_DIR"

// Config is the app-level configuration stored outside any library folder.
// Locale is empty until the user explicitly picks a language; the frontend
// then falls back to the browser language and finally English.
type Config struct {
	Version     int    `json:"version"`
	Locale      string `json:"locale,omitempty"`
	LibraryPath string `json:"libraryPath,omitempty"`
}

var supportedLocales = map[string]struct{}{
	"en": {},
	"hu": {},
	"de": {},
}

// IsSupportedLocale reports whether locale is one of the UI locales.
func IsSupportedLocale(locale string) bool {
	_, ok := supportedLocales[locale]
	return ok
}

// Default returns the config used when no config file exists yet.
func Default() Config {
	return Config{Version: CurrentVersion}
}

// Dir returns the app config directory. MARGARET_CONFIG_DIR always wins;
// otherwise production builds use the OS user config dir and dev builds use
// <project>/data/config.
func Dir() (string, error) {
	if override := os.Getenv(DirEnv); override != "" {
		return filepath.Abs(override)
	}
	return defaultConfigDir()
}

// LibraryDir returns the library directory override. MARGARET_LIBRARY_DIR
// always wins; dev builds default to <project>/data/library. Production builds
// without an override return an empty string (the library comes from config).
func LibraryDir() (string, error) {
	if override := os.Getenv(LibraryDirEnv); override != "" {
		return filepath.Abs(override)
	}
	return defaultLibraryDir()
}

// Path returns the full path of config.json.
func Path() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads config.json. Missing or corrupt files are treated as a fresh
// config so the app can still start.
func Load() (Config, error) {
	path, err := Path()
	if err != nil {
		return Config{}, err
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if cfg.Version == 0 {
		cfg.Version = CurrentVersion
	}
	if cfg.Locale != "" && !IsSupportedLocale(cfg.Locale) {
		cfg.Locale = ""
	}
	return cfg, nil
}

// Save atomically writes config.json, creating the config directory if needed.
func Save(cfg Config) error {
	if cfg.Version == 0 {
		cfg.Version = CurrentVersion
	}
	if cfg.Locale != "" && !IsSupportedLocale(cfg.Locale) {
		return fmt.Errorf("unsupported locale %q", cfg.Locale)
	}

	path, err := Path()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp config: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()

	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write config: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod config: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close config: %w", err)
	}
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}
