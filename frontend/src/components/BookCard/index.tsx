// SPDX-License-Identifier: AGPL-3.0-or-later

import type { BookListItem } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";
import { BookCover } from "../BookCover";
import { Icon } from "../Icon";
import { Rating } from "../Rating";
import styles from "./BookCard.module.css";

export interface BookCardProps {
  book: BookListItem;
}

export function BookCard({ book }: BookCardProps) {
  return (
    <article className={styles.card}>
      <BookCover coverUrl={book.coverUrl} />
      <div className={styles.info}>
        <h3 className={styles.title}>{book.title}</h3>
        <p className={styles.author}>{book.authors}</p>
        <div className={styles.footer}>
          <Rating value={book.rating} />
          <Icon
            name={book.bookmarked ? "BookmarkSolid" : "Bookmark"}
            size={15}
            className={book.bookmarked ? styles.bookmarkActive : styles.bookmark}
          />
        </div>
      </div>
    </article>
  );
}
