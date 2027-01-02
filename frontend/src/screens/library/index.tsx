import { useEffect, useRef, useState } from "react";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { BookCard } from "../../components/BookCard";
import { BookListRow } from "../../components/BookListRow";
import { Button } from "../../components/Button";
import { LibraryToolbar } from "../../components/LibraryToolbar";
import { BookInspector } from "../../components/BookInspector";
import { NoBookSelected } from "../../components/NoBookSelected";
import { ScreenLayout } from "../../layouts/ScreenLayout";
import { useShell } from "../../layouts/AppShell/ShellContext";
import { useBookDetails } from "./useBookDetails";
import { useBooks } from "./useBooks";
import styles from "./LibraryScreen.module.css";

export default function LibraryScreen() {
  useLanguage();
  const {
    viewMode,
    setViewMode,
    query,
    setQuery,
    detailsOpen,
    setDetailsOpen,
    shelfId,
    setShelfId,
    sort,
    setSort,
  } = useShell();
  const [selectedBookId, setSelectedBookId] = useState<number | null>(null);
  const { books, hasMore, isLoading, isLoadingMore, error, loadMore, reload } = useBooks(query, sort, shelfId);
  const { details, isLoading: detailsLoading, error: detailsError, reload: reloadDetails } =
    useBookDetails(selectedBookId);
  const scrollRef = useRef<HTMLDivElement>(null);
  const sentinelRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const sentinel = sentinelRef.current;
    const root = scrollRef.current;
    if (!sentinel || !root) return;
    const observer = new IntersectionObserver(
      (entries) => {
        if (entries[0].isIntersecting) loadMore();
      },
      { root, rootMargin: "600px" },
    );
    observer.observe(sentinel);
    return () => observer.disconnect();
  }, [loadMore]);

  return (
    <ScreenLayout
      main={
        <div className={styles.layout}>
          <LibraryToolbar
            viewMode={viewMode}
            onViewModeChange={setViewMode}
            sort={sort}
            onSortChange={setSort}
            selectedShelfId={shelfId}
            onShelfChange={setShelfId}
          />

      {isLoading && books.length === 0 ? (
        <p className={styles.status} role="status">
          {m.booksLoading()}
        </p>
      ) : error && books.length === 0 ? (
        <div className={styles.state} role="alert">
          <p className={styles.stateText}>{m.booksLoadError()}</p>
          <Button onClick={reload}>{m.booksRetry()}</Button>
        </div>
      ) : books.length === 0 && query.trim() !== "" ? (
        <div className={styles.state}>
          <h2 className={styles.stateTitle}>{m.booksNoMatchesTitle()}</h2>
          <Button onClick={() => setQuery("")}>{m.searchClear()}</Button>
        </div>
      ) : books.length === 0 ? (
        <div className={styles.state}>
          <h2 className={styles.stateTitle}>{m.booksEmptyTitle()}</h2>
          <p className={styles.stateText}>{m.booksEmptyHint()}</p>
        </div>
      ) : (
        <div ref={scrollRef} className={styles.scroll} aria-busy={isLoadingMore || undefined}>
          {viewMode === "grid" ? (
            <div className={styles.grid}>
              {books.map((book) => (
                <BookCard
                  key={book.id}
                  book={book}
                  selected={book.id === selectedBookId}
                  onSelect={() => {
                    setSelectedBookId(book.id);
                    setDetailsOpen(true);
                  }}
                />
              ))}
            </div>
          ) : (
            <div className={styles.list}>
              {books.map((book) => (
                <BookListRow
                  key={book.id}
                  book={book}
                  selected={book.id === selectedBookId}
                  onSelect={() => {
                    setSelectedBookId(book.id);
                    setDetailsOpen(true);
                  }}
                />
              ))}
            </div>
          )}
          {hasMore && <div ref={sentinelRef} className={styles.sentinel} aria-hidden="true" />}
          {isLoadingMore && (
            <p className={styles.status} role="status">
              {m.booksLoading()}
            </p>
          )}
          {error && (
            <div className={styles.errorStrip}>
              <span role="alert">{m.booksLoadError()}</span>
              <Button size="sm" onClick={loadMore}>
                {m.booksRetry()}
              </Button>
            </div>
          )}
        </div>
          )}
        </div>
      }
      right={{
        content:
          selectedBookId == null ? (
            <NoBookSelected />
          ) : detailsLoading ? (
            <div className={styles.state} role="status">
              <p className={styles.stateText}>{m.detailsLoading()}</p>
            </div>
          ) : detailsError || !details ? (
            <div className={styles.state} role="alert">
              <p className={styles.stateText}>{m.detailsLoadError()}</p>
              <Button onClick={reloadDetails}>{m.detailsRetry()}</Button>
            </div>
          ) : (
            <BookInspector details={details} />
          ),
        open: detailsOpen,
        onOpenChange: setDetailsOpen,
        ariaLabel: m.toggleDetailsPanel(),
      }}
    />
  );
}
