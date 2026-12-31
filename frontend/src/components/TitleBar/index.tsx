// SPDX-License-Identifier: AGPL-3.0-or-later

import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import { ButtonGroup } from "../ButtonGroup";
import { LanguageSwitcher } from "../LanguageSwitcher";
import { SearchField } from "../SearchField";
import type { PrimaryNavScreen } from "../PrimaryNav";
import styles from "./TitleBar.module.css";

export type ViewMode = "grid" | "list";

export interface TitleBarProps {
  query: string;
  onQueryChange: (value: string) => void;
  viewMode: ViewMode;
  onViewModeChange: (mode: ViewMode) => void;
  detailsOpen: boolean;
  onDetailsOpenChange: (open: boolean) => void;
  navOpen: boolean;
  onNavOpenChange: (open: boolean) => void;
  screen: PrimaryNavScreen;
  onNavigate: (screen: PrimaryNavScreen) => void;
}

export function TitleBar({
  query,
  onQueryChange,
  viewMode,
  onViewModeChange,
  detailsOpen,
  onDetailsOpenChange,
  navOpen,
  onNavOpenChange,
  screen,
  onNavigate,
}: TitleBarProps) {
  useLanguage();

  return (
    <header className={styles.titleBar}>
      <div className={styles.left}>
        <Button
          icon="PanelLeft"
          aria-label={m.togglePrimaryNav()}
          title={m.togglePrimaryNav()}
          size="sm"
          pressed={navOpen}
          onClick={() => onNavOpenChange(!navOpen)}
        />
        <ButtonGroup label={m.primaryNavLabel()} variant="segmented">
          <Button
            icon="BookOpen"
            size="sm"
            pressed={screen === "library"}
            aria-label={m.navLibrary()}
            title={m.navLibrary()}
            onClick={() => onNavigate("library")}
          />
          <Button
            icon="Series"
            size="sm"
            pressed={screen === "series"}
            aria-label={m.navSeries()}
            title={m.navSeries()}
            onClick={() => onNavigate("series")}
          />
          <Button
            icon="User"
            size="sm"
            pressed={screen === "authors"}
            aria-label={m.navAuthors()}
            title={m.navAuthors()}
            onClick={() => onNavigate("authors")}
          />
          <Button
            icon="Globe"
            size="sm"
            pressed={screen === "publishers"}
            aria-label={m.navPublishers()}
            title={m.navPublishers()}
            onClick={() => onNavigate("publishers")}
          />
        </ButtonGroup>
      </div>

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
            onClick={() => onViewModeChange("grid")}
          />
          <Button
            icon="List"
            aria-label={m.listView()}
            title={m.listView()}
            size="sm"
            pressed={viewMode === "list"}
            onClick={() => onViewModeChange("list")}
          />
          <Button
            icon="PanelRight"
            aria-label={m.toggleDetailsPanel()}
            title={m.toggleDetailsPanel()}
            size="sm"
            pressed={detailsOpen}
            onClick={() => onDetailsOpenChange(!detailsOpen)}
          />
        </ButtonGroup>
      </div>
    </header>
  );
}
