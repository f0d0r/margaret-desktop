// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useState } from "react";
import styles from "./BookCover.module.css";

export interface BookCoverProps {
  coverUrl: string | null;
  className?: string;
}

export function BookCover({ coverUrl, className }: BookCoverProps) {
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [coverUrl]);

  const src = coverUrl && !failed ? coverUrl : "/assets/no-cover.png";
  const classes = [styles.frame, className].filter(Boolean).join(" ");

  return (
    <div className={classes}>
      <img className={styles.bg} src={src} alt="" aria-hidden="true" loading="lazy" decoding="async" />
      <img
        className={styles.img}
        src={src}
        alt=""
        loading="lazy"
        decoding="async"
        onError={() => setFailed(true)}
      />
    </div>
  );
}
