import { useEffect, useState } from "react";
import styles from "./BookCover.module.css";

export interface BookCoverProps {
  coverUrl: string | null;
  className?: string;
  /**
   * Bare mode (list view thumbnails): no frame, background or inset
   * margin — the image fills the box edge to edge.
   */
  bare?: boolean;
}

export function BookCover({ coverUrl, className, bare = false }: BookCoverProps) {
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    setFailed(false);
  }, [coverUrl]);

  const src = coverUrl && !failed ? coverUrl : "/assets/no-cover.png";
  const classes = [bare ? styles.bare : styles.frame, className].filter(Boolean).join(" ");

  return (
    <div className={classes}>
      {!bare && (
        <img className={styles.bg} src={src} alt="" aria-hidden="true" loading="lazy" decoding="async" />
      )}
      <img
        className={bare ? styles.imgBare : styles.img}
        src={src}
        alt=""
        loading="lazy"
        decoding="async"
        onError={() => setFailed(true)}
      />
    </div>
  );
}
