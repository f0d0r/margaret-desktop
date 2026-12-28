// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useState } from "react";
import type { MouseEvent } from "react";
import { Events, Window } from "@wailsio/runtime";
import { Button } from "../button";
import { ButtonGroup } from "../button-group";
import { SearchField } from "../search-field";
import styles from "./TitleBar.module.css";

export interface TitleBarProps {
  query: string;
  onQueryChange: (value: string) => void;
}

type ViewMode = "grid" | "list";

function BrandMark() {
  const angles = [0, 45, 90, 135, 180, 225, 270, 315];

  return (
    <svg className={styles.brandMark} viewBox="0 0 32 32" aria-hidden="true" focusable="false">
      <g transform="translate(16 16)">
        {angles.map((angle) => (
          <ellipse key={angle} rx="3" ry="8" cy="-6" fill="#fff" transform={`rotate(${angle})`} />
        ))}
        <circle r="5.2" fill="#f5b324" />
      </g>
    </svg>
  );
}

export function TitleBar({ query, onQueryChange }: TitleBarProps) {
  const [viewMode, setViewMode] = useState<ViewMode>("grid");
  const [detailsOpen, setDetailsOpen] = useState(true);
  const [maximised, setMaximised] = useState(false);

  useEffect(() => {
    let active = true;

    const syncMaximised = () => {
      Window.IsMaximised()
        .then((value) => {
          if (active) {
            setMaximised(value);
          }
        })
        .catch(() => {});
    };

    syncMaximised();
    const offMaximise = Events.On("common:WindowMaximise", () => setMaximised(true));
    const offUnmaximise = Events.On("common:WindowUnMaximise", () => setMaximised(false));
    const offRestore = Events.On("common:WindowRestore", syncMaximised);

    return () => {
      active = false;
      offMaximise();
      offUnmaximise();
      offRestore();
    };
  }, []);

  const toggleMaximise = async () => {
    try {
      await Window.ToggleMaximise();
      setMaximised(await Window.IsMaximised());
    } catch (error) {
      console.error(error);
    }
  };

  const handleDoubleClick = (event: MouseEvent<HTMLElement>) => {
    const target = event.target as HTMLElement;
    if (target.closest("input, button, a")) {
      return;
    }
    void toggleMaximise();
  };

  return (
    <header
      className={styles.titleBar}
      onDoubleClick={handleDoubleClick}
      data-maximised={maximised ? "true" : "false"}
    >
      <div className={styles.brand}>
        <BrandMark />
        <div className={styles.brandText}>
          <span className={styles.brandName}>Margaret</span>
          <span className={styles.brandSubtitle}>Your ebook library</span>
        </div>
      </div>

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

        <ButtonGroup label="Window controls" className={styles.windowGroup}>
          <Button
            icon="WindowMinimize"
            aria-label="Minimize"
            title="Minimize"
            onClick={() => void Window.Minimise().catch(console.error)}
          />
          <Button
            icon={maximised ? "WindowRestore" : "WindowMaximize"}
            aria-label={maximised ? "Restore" : "Maximize"}
            title={maximised ? "Restore" : "Maximize"}
            onClick={() => void toggleMaximise()}
          />
          <Button
            icon="WindowClose"
            aria-label="Close"
            title="Close"
            tone="danger"
            onClick={() => void Window.Close().catch(console.error)}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
