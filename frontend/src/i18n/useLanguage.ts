// SPDX-License-Identifier: AGPL-3.0-or-later

import { useContext } from "react";
import { LanguageContext } from "./LanguageContext";

export function useLanguage() {
  return useContext(LanguageContext);
}
