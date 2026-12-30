// SPDX-License-Identifier: AGPL-3.0-or-later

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

// Production builds resolve the library from config.json or the welcome flow,
// not from a built-in dev path.
func defaultLibraryDir() (string, error) {
	return "", nil
}
