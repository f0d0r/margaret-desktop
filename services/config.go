// SPDX-License-Identifier: AGPL-3.0-or-later

package services

import (
	"fmt"

	"github.com/f0d0r/margaret-desktop/internal/config"
)

// ConfigService exposes app-level configuration to the frontend.
type ConfigService struct{}

// NewConfigService creates a ConfigService.
func NewConfigService() *ConfigService {
	return &ConfigService{}
}

// GetConfig returns the current app config (defaults when none exists).
func (s *ConfigService) GetConfig() (config.Config, error) {
	return config.Load()
}

// SetLocale persists the selected UI locale.
func (s *ConfigService) SetLocale(locale string) error {
	if !config.IsSupportedLocale(locale) {
		return fmt.Errorf("unsupported locale: %q", locale)
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	cfg.Locale = locale
	return config.Save(cfg)
}
