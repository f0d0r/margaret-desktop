// SPDX-License-Identifier: AGPL-3.0-or-later

import styles from "./AmbientBackdrop.module.css";

export function AmbientBackdrop() {
  return (
    <div className={styles.backdrop} aria-hidden="true">
      <div className={`${styles.ray} ${styles.ray1}`} />
      <div className={`${styles.ray} ${styles.ray2}`} />
      <div className={`${styles.ray} ${styles.ray3}`} />
      <div className={`${styles.orb} ${styles.orbWarm}`} />
      <div className={`${styles.orb} ${styles.orbAccent}`} />
      <div className={`${styles.orb} ${styles.orbDeep}`} />
      <div className={styles.grain} />
    </div>
  );
}
