import type { BookListItem } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/library/models";
import { BookCover } from "../BookCover";
import { Icon } from "../Icon";
import Panel from "../Panel";
import { Rating } from "../Rating";
import styles from "./BookListRow.module.css";

export interface BookListRowProps {
  book: BookListItem;
  selected?: boolean;
  onSelect?: () => void;
}

export function BookListRow({ book, selected = false, onSelect }: BookListRowProps) {
  return (
    <Panel
      as="article"
      className={[styles.row, selected ? styles.selected : ""].filter(Boolean).join(" ")}
      onClick={onSelect}
    >
      <div className={styles.thumb}>
        <BookCover coverUrl={book.coverUrl} bare />
      </div>
      <div className={styles.info}>
        <h3 className={styles.title}>{book.title}</h3>
      </div>
      <p className={styles.author}>{(book.authors ?? []).join(", ")}</p>
      <div className={styles.meta}>
        <Rating value={book.rating} />
        <Icon
          name={book.bookmarked ? "BookmarkSolid" : "Bookmark"}
          size={15}
          className={book.bookmarked ? styles.bookmarkActive : styles.bookmark}
        />
      </div>
    </Panel>
  );
}
