//go:build production

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

const appDirName = "margaret"

func defaultConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config dir: %w", err)
	}
	return filepath.Join(base, appDirName), nil
}

// defaultLibraryDir returns the suggested library location for production
// builds: <user home>/Margaret Library.
func defaultLibraryDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home dir: %w", err)
	}
	return filepath.Join(home, "Margaret Library"), nil
}
