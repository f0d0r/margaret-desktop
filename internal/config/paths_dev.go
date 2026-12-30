// SPDX-License-Identifier: AGPL-3.0-or-later

//go:build !production

package config

import (
	"os"
	"path/filepath"
	"strings"
)

// In development builds config and library data live inside the project's
// data/ directory so they never mix with a production install. A gitignored
// .env.dev file (and .env.dev.local) in the project root can override them.
func defaultConfigDir() (string, error) {
	return devConfigDir(projectRoot()), nil
}

func defaultLibraryDir() (string, error) {
	return devLibraryDir(projectRoot()), nil
}

func devConfigDir(root string) string {
	if value := devEnvValue(root, DirEnv); value != "" {
		return resolveFromRoot(root, value)
	}
	return filepath.Join(root, "data", "config")
}

func devLibraryDir(root string) string {
	if value := devEnvValue(root, LibraryDirEnv); value != "" {
		return resolveFromRoot(root, value)
	}
	return filepath.Join(root, "data", "library")
}

func devEnvValue(root, key string) string {
	values := map[string]string{}
	for _, name := range []string{".env.dev", ".env.dev.local"} {
		for k, v := range parseEnvFile(filepath.Join(root, name)) {
			values[k] = v
		}
	}
	return values[key]
}

func parseEnvFile(path string) map[string]string {
	result := map[string]string{}
	data, err := os.ReadFile(path)
	if err != nil {
		return result
	}
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') ||
				(value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		result[key] = value
	}
	return result
}

func resolveFromRoot(root, value string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return filepath.Clean(filepath.Join(root, value))
}
