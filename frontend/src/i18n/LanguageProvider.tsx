// SPDX-License-Identifier: AGPL-3.0-or-later

import { useCallback, useEffect, useState } from "react";
import type { ReactNode } from "react";
import { setLocale as setRuntimeLocale, type Locale } from "../paraglide/runtime";
import { LanguageContext } from "./LanguageContext";

export interface LanguageProviderProps {
  children: ReactNode;
  initialLocale?: Locale;
  onLocaleChange?: (locale: Locale) => void;
}

export function LanguageProvider({
  children,
  initialLocale = "en",
  onLocaleChange,
}: LanguageProviderProps) {
  const [locale, setLocaleState] = useState<Locale>(() => {
    setRuntimeLocale(initialLocale, { reload: false });
    return initialLocale;
  });

  const setLocale = useCallback(
    (next: Locale) => {
      setRuntimeLocale(next, { reload: false });
      setLocaleState(next);
      onLocaleChange?.(next);
    },
    [onLocaleChange],
  );

  useEffect(() => {
    document.documentElement.lang = locale;
  }, [locale]);

  return (
    <LanguageContext.Provider value={{ locale, setLocale }}>
      {children}
    </LanguageContext.Provider>
  );
}
