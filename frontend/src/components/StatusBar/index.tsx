// SPDX-License-Identifier: AGPL-3.0-or-later

import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import styles from "./StatusBar.module.css";

export function StatusBar() {
  useLanguage();

  return (
    <footer className={styles.statusBar}>
      <span className={styles.dot} aria-hidden="true" />
      <span>{m.statusReady()}</span>
    </footer>
  );
}
