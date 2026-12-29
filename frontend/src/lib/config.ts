// SPDX-License-Identifier: AGPL-3.0-or-later

import { ConfigService } from "../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { Locale } from "../paraglide/runtime";
import { LOCALE_FALLBACK_STORAGE_KEY } from "../i18n/locale";

function readFallbackLocale(): string | null {
  try {
    return window.localStorage.getItem(LOCALE_FALLBACK_STORAGE_KEY);
  } catch {
    return null;
  }
}

/**
 * Reads the stored locale from the app config. Falls back to localStorage when
 * the Wails runtime is unavailable (e.g. plain browser preview).
 */
export async function loadStoredLocale(): Promise<string | null> {
  try {
    const config = await ConfigService.GetConfig();
    return config.locale || null;
  } catch {
    return readFallbackLocale();
  }
}

/** Persists the chosen locale to the app config (localStorage fallback in preview). */
export async function persistLocale(locale: Locale): Promise<void> {
  try {
    await ConfigService.SetLocale(locale);
    try {
      window.localStorage.removeItem(LOCALE_FALLBACK_STORAGE_KEY);
    } catch {
      // Ignore storage errors
    }
  } catch {
    try {
      window.localStorage.setItem(LOCALE_FALLBACK_STORAGE_KEY, locale);
    } catch {
      // Ignore storage errors
    }
  }
}
