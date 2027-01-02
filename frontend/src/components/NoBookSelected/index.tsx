import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import styles from "./NoBookSelected.module.css";

/**
 * Empty state for the right-hand details panel when no book is selected:
 * the open-book-with-daisy artwork, a title and a short hint.
 */
export function NoBookSelected() {
  useLanguage();

  return (
    <div className={styles.placeholder}>
      <img
        className={styles.art}
        src="/assets/no-book-selected.png"
        alt=""
        aria-hidden="true"
        draggable={false}
      />
      <h2 className={styles.title}>{m.booksNoSelectionTitle()}</h2>
      <p className={styles.hint}>{m.booksNoSelectionHint()}</p>
    </div>
  );
}
