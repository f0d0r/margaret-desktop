// SPDX-License-Identifier: AGPL-3.0-or-later

import type { ReactNode } from "react";
import { AmbientBackdrop } from "../../components/AmbientBackdrop";
import { PrimaryNav } from "../../components/PrimaryNav";
import { StatusBar } from "../../components/StatusBar";
import { TitleBar } from "../../components/TitleBar";
import { useShell } from "./ShellContext";
import styles from "./AppShell.module.css";

export interface AppShellProps {
  children: ReactNode;
  className?: string;
}

export function AppShell({ children, className }: AppShellProps) {
  const { screen, navigate, query, setQuery, viewMode, setViewMode, navOpen, setNavOpen, detailsOpen, setDetailsOpen } =
    useShell();

  const classes = [styles.shell, className].filter(Boolean).join(" ");

  return (
    <>
      <AmbientBackdrop />
      <div className={classes} data-nav={navOpen ? "open" : "closed"}>
        <TitleBar
          query={query}
          onQueryChange={setQuery}
          viewMode={viewMode}
          onViewModeChange={setViewMode}
          detailsOpen={detailsOpen}
          onDetailsOpenChange={setDetailsOpen}
          navOpen={navOpen}
          onNavOpenChange={setNavOpen}
          screen={screen}
          onNavigate={navigate}
        />

        <div className={styles.workspace}>
          <PrimaryNav screen={screen} onNavigate={navigate} />
          <div className={styles.content}>{children}</div>
        </div>

        <StatusBar />
      </div>
    </>
  );
}
