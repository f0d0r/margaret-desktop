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

        <ButtonGroup label="Window controls" className={styles.windowGroup}>
          <Button
            icon="WindowMinimize"
            aria-label="Minimize"
            title="Minimize"
            size="sm"
            onClick={() => void Window.Minimise().catch(console.error)}
          />
          <Button
            icon={maximised ? "WindowRestore" : "WindowMaximize"}
            aria-label={maximised ? "Restore" : "Maximize"}
            title={maximised ? "Restore" : "Maximize"}
            size="sm"
            onClick={() => void toggleMaximise()}
          />
          <Button
            icon="WindowClose"
            aria-label="Close"
            title="Close"
            tone="danger"
            size="sm"
            onClick={() => void Window.Close().catch(console.error)}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
