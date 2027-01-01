import { useEffect, useRef, useState } from "react";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import { ButtonGroup } from "../ButtonGroup";
import { Icon } from "../Icon";
import type { ViewMode } from "../TitleBar";
import styles from "./LibraryToolbar.module.css";

export type BookSort = "recent" | "title" | "author" | "rating";

export interface LibraryToolbarProps {
  viewMode: ViewMode;
  onViewModeChange: (mode: ViewMode) => void;
  sort: BookSort;
  onSortChange: (sort: BookSort) => void;
}

export function LibraryToolbar({ viewMode, onViewModeChange, sort, onSortChange }: LibraryToolbarProps) {
  useLanguage();
  const [sortOpen, setSortOpen] = useState(false);
  const sortWrapRef = useRef<HTMLDivElement>(null);
  const sortTriggerRef = useRef<HTMLButtonElement>(null);

  const sortOptions: { value: BookSort; label: string }[] = [
    { value: "recent", label: m.sortRecentlyAdded() },
    { value: "title", label: m.sortTitle() },
    { value: "author", label: m.sortAuthor() },
    { value: "rating", label: m.sortRating() },
  ];
  const sortLabel = sortOptions.find((option) => option.value === sort)?.label ?? m.sortRecentlyAdded();

  useEffect(() => {
    if (!sortOpen) return;
    function onPointerDown(event: MouseEvent) {
      if (sortWrapRef.current && !sortWrapRef.current.contains(event.target as Node)) {
        setSortOpen(false);
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setSortOpen(false);
        sortTriggerRef.current?.focus();
      }
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [sortOpen]);

  return (
    <header className={styles.toolbar}>
      <button type="button" className={styles.shelf} aria-haspopup="menu" aria-expanded={false}>
        <span>{m.shelfAllBooks()}</span>
        <Icon name="ChevronDown" size={17} className={styles.chevron} />
      </button>

      <div className={styles.actions}>
        <button type="button" className={styles.addBooks}>
          <Icon name="Plus" size={15} className={styles.addIcon} />
          <span>{m.addBooks()}</span>
        </button>

        <div ref={sortWrapRef} className={styles.dropdownWrap}>
          <button
            ref={sortTriggerRef}
            type="button"
            className={styles.sort}
            aria-haspopup="menu"
            aria-expanded={sortOpen}
            onClick={() => setSortOpen((open) => !open)}
          >
            <span className={styles.sortPrefix}>{m.sortBy()}</span>
            <span className={styles.sortValue}>{sortLabel}</span>
            <Icon name="ChevronDown" size={14} className={styles.chevron} />
          </button>

          {sortOpen && (
            <div className={styles.popoverMenu} role="menu" aria-label={m.sortBy()}>
              {sortOptions.map((option) => {
                const selected = option.value === sort;
                return (
                  <button
                    key={option.value}
                    type="button"
                    role="menuitemradio"
                    aria-checked={selected}
                    className={`${styles.popoverItem} ${selected ? styles.isSelected : ""}`}
                    onClick={() => {
                      onSortChange(option.value);
                      setSortOpen(false);
                      sortTriggerRef.current?.focus();
                    }}
                  >
                    {option.label}
                  </button>
                );
              })}
            </div>
          )}
        </div>

        <ButtonGroup label={m.viewModeLabel()} variant="segmented">
          <Button
            icon="Grid"
            size="sm"
            pressed={viewMode === "grid"}
            aria-label={m.gridView()}
            title={m.gridView()}
            onClick={() => onViewModeChange("grid")}
          />
          <Button
            icon="List"
            size="sm"
            pressed={viewMode === "list"}
            aria-label={m.listView()}
            title={m.listView()}
            onClick={() => onViewModeChange("list")}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
