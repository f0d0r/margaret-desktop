// SPDX-License-Identifier: AGPL-3.0-or-later

import { useState } from "react";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../button";
import { ButtonGroup } from "../button-group";
import { LanguageSwitcher } from "../language-switcher";
import { SearchField } from "../search-field";
import styles from "./TitleBar.module.css";

export interface TitleBarProps {
  query: string;
  onQueryChange: (value: string) => void;
}

type ViewMode = "grid" | "list";

export function TitleBar({ query, onQueryChange }: TitleBarProps) {
  useLanguage();
  const [viewMode, setViewMode] = useState<ViewMode>("grid");
  const [detailsOpen, setDetailsOpen] = useState(true);

  return (
    <header className={styles.titleBar}>
      <div className={styles.left} aria-hidden="true" />

      <div className={styles.center}>
        <SearchField value={query} onChange={onQueryChange} />
      </div>

      <div className={styles.actions}>
        <LanguageSwitcher />
        <ButtonGroup label={m.viewModeLabel()} variant="segmented">
          <Button
            icon="Grid"
            aria-label={m.gridView()}
            title={m.gridView()}
            size="sm"
            pressed={viewMode === "grid"}
            onClick={() => setViewMode("grid")}
          />
          <Button
            icon="List"
            aria-label={m.listView()}
            title={m.listView()}
            size="sm"
            pressed={viewMode === "list"}
            onClick={() => setViewMode("list")}
          />
          <Button
            icon="PanelRight"
            aria-label={m.toggleDetailsPanel()}
            title={m.toggleDetailsPanel()}
            size="sm"
            pressed={detailsOpen}
            onClick={() => setDetailsOpen((open) => !open)}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
