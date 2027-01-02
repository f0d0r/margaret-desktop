import type { BookListItem } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";
import { BookCover } from "../BookCover";
import { Icon } from "../Icon";
import { Rating } from "../Rating";
import styles from "./BookCard.module.css";

export interface BookCardProps {
  book: BookListItem;
  selected?: boolean;
  onSelect?: () => void;
}

export function BookCard({ book, selected = false, onSelect }: BookCardProps) {
  const classes = [styles.card, selected ? styles.selected : ""].filter(Boolean).join(" ");

  return (
    <article
      className={classes}
      onClick={onSelect}
      data-selected={selected || undefined}
    >
      <BookCover coverUrl={book.coverUrl} className={styles.frame} />
      <div className={styles.info}>
        <h3 className={styles.title}>{book.title}</h3>
        <p className={styles.author}>{(book.authors ?? []).join(", ")}</p>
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
