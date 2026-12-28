// SPDX-License-Identifier: AGPL-3.0-or-later

import { useState } from "react";
import { Button } from "../button";
import { ButtonGroup } from "../button-group";
import { SearchField } from "../search-field";
import styles from "./TitleBar.module.css";

export interface TitleBarProps {
  query: string;
  onQueryChange: (value: string) => void;
}

type ViewMode = "grid" | "list";

export function TitleBar({ query, onQueryChange }: TitleBarProps) {
  const [viewMode, setViewMode] = useState<ViewMode>("grid");
  const [detailsOpen, setDetailsOpen] = useState(true);

  return (
    <header className={styles.titleBar}>
      <div className={styles.left} aria-hidden="true" />

      <div className={styles.center}>
        <SearchField value={query} onChange={onQueryChange} />
      </div>

      <div className={styles.actions}>
        <ButtonGroup label="View mode" variant="segmented">
          <Button
            icon="Grid"
            aria-label="Grid view"
            title="Grid view"
            size="sm"
            pressed={viewMode === "grid"}
            onClick={() => setViewMode("grid")}
          />
          <Button
            icon="List"
            aria-label="List view"
            title="List view"
            size="sm"
            pressed={viewMode === "list"}
            onClick={() => setViewMode("list")}
          />
          <Button
            icon="PanelRight"
            aria-label="Toggle details panel"
            title="Toggle details panel"
            size="sm"
            pressed={detailsOpen}
            onClick={() => setDetailsOpen((open) => !open)}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
