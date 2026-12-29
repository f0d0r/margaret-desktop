// SPDX-License-Identifier: AGPL-3.0-or-later

import React from "react";
import ReactDOM from "react-dom/client";
import App from "./App";
import { LanguageProvider } from "./i18n/LanguageProvider";
import { resolveLocale } from "./i18n/locale";
import { loadStoredLocale, persistLocale } from "./lib/config";
import "./styles/tokens.css";
import "./style.css";

async function bootstrap() {
  const storedLocale = await loadStoredLocale();
  const initialLocale = resolveLocale(storedLocale);

  ReactDOM.createRoot(document.getElementById("root") as HTMLElement).render(
    <React.StrictMode>
      <LanguageProvider
        initialLocale={initialLocale}
        onLocaleChange={(locale) => {
          void persistLocale(locale);
        }}
      >
        <App />
      </LanguageProvider>
    </React.StrictMode>,
  );
}

void bootstrap();
