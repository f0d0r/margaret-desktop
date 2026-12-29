// SPDX-License-Identifier: AGPL-3.0-or-later

import { baseLocale, isLocale, type Locale } from "../paraglide/runtime";

/** localStorage key used when the Wails config service is unavailable (browser preview). */
export const LOCALE_FALLBACK_STORAGE_KEY = "margaret.locale";

/** Language names are always shown in their own language. */
export const LANGUAGE_NAMES: Record<Locale, string> = {
  en: "English",
  hu: "Magyar",
  de: "Deutsch",
};

export const AVAILABLE_LOCALES = Object.keys(LANGUAGE_NAMES) as Locale[];

export function getBrowserLanguages(): readonly string[] {
  if (typeof navigator === "undefined") return [];
  return navigator.languages?.length ? navigator.languages : [navigator.language];
}

/**
 * Resolves the initial UI locale: stored preference -> supported browser
 * language -> English fallback.
 */
export function resolveLocale(
  stored: string | null | undefined,
  preferredLanguages: readonly string[] = getBrowserLanguages(),
): Locale {
  if (stored && isLocale(stored)) {
    return stored;
  }

  for (const tag of preferredLanguages) {
    const language = String(tag).toLowerCase().split("-")[0];
    if (isLocale(language)) {
      return language;
    }
  }

  return baseLocale;
}
