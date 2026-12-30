// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !production

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDevDefaultsPointIntoProjectData(t *testing.T) {
	root := t.TempDir()

	if got, want := devConfigDir(root), filepath.Join(root, "data", "config"); got != want {
		t.Fatalf("devConfigDir() = %q, want %q", got, want)
	}
	if got, want := devLibraryDir(root), filepath.Join(root, "data", "library"); got != want {
		t.Fatalf("devLibraryDir() = %q, want %q", got, want)
	}
}

func TestDevEnvFileOverridesDefaults(t *testing.T) {
	root := t.TempDir()
	envFile := `
# comment
MARGARET_CONFIG_DIR=custom/config
export MARGARET_LIBRARY_DIR="custom/library"
`
	if err := os.WriteFile(filepath.Join(root, ".env.dev"), []byte(envFile), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, want := devConfigDir(root), filepath.Join(root, "custom", "config"); got != want {
		t.Fatalf("devConfigDir() = %q, want %q", got, want)
	}
	if got, want := devLibraryDir(root), filepath.Join(root, "custom", "library"); got != want {
		t.Fatalf("devLibraryDir() = %q, want %q", got, want)
	}
}

func TestDevEnvLocalOverridesEnvFile(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".env.dev"), []byte("MARGARET_LIBRARY_DIR=one\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".env.dev.local"), []byte("MARGARET_LIBRARY_DIR=two\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got, want := devLibraryDir(root), filepath.Join(root, "two"); got != want {
		t.Fatalf("devLibraryDir() = %q, want %q", got, want)
	}
}

func TestDevEnvAbsolutePath(t *testing.T) {
	root := t.TempDir()
	abs, err := filepath.Abs(filepath.Join(t.TempDir(), "lib"))
	if err != nil {
		t.Fatal(err)
	}
	content := "MARGARET_LIBRARY_DIR=" + abs + "\n"
	if err := os.WriteFile(filepath.Join(root, ".env.dev"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := devLibraryDir(root); got != abs {
		t.Fatalf("devLibraryDir() = %q, want %q", got, abs)
	}
}

func TestLibraryDirEnvOverride(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(LibraryDirEnv, dir)

	got, err := LibraryDir()
	if err != nil {
		t.Fatalf("LibraryDir: %v", err)
	}
	if got != dir {
		t.Fatalf("LibraryDir() = %q, want %q", got, dir)
	}
}

func TestFindGoModRoot(t *testing.T) {
	root := t.TempDir()
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/test\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if got := findGoModRoot(nested); got != root {
		t.Fatalf("findGoModRoot() = %q, want %q", got, root)
	}
}
