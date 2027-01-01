// SPDX-License-Identifier: AGPL-3.0-or-later

import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import { ButtonGroup } from "../ButtonGroup";
import { Icon } from "../Icon";
import type { ViewMode } from "../TitleBar";
import styles from "./LibraryToolbar.module.css";

export interface LibraryToolbarProps {
  viewMode: ViewMode;
  onViewModeChange: (mode: ViewMode) => void;
}

export function LibraryToolbar({ viewMode, onViewModeChange }: LibraryToolbarProps) {
  useLanguage();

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

        <button type="button" className={styles.sort} aria-haspopup="menu" aria-expanded={false}>
          <span className={styles.sortPrefix}>{m.sortBy()}</span>
          <span className={styles.sortValue}>{m.sortRecentlyAdded()}</span>
          <Icon name="ChevronDown" size={14} className={styles.chevron} />
        </button>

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
