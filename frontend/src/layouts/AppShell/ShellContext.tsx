// SPDX-License-Identifier: AGPL-3.0-or-later

import { createContext, useContext } from "react";
import type { PrimaryNavScreen } from "../../components/PrimaryNav";
import type { ViewMode } from "../../components/TitleBar";

export interface ShellState {
  screen: PrimaryNavScreen;
  navigate: (screen: PrimaryNavScreen) => void;
  query: string;
  setQuery: (query: string) => void;
  viewMode: ViewMode;
  setViewMode: (mode: ViewMode) => void;
  navOpen: boolean;
  setNavOpen: (open: boolean) => void;
  detailsOpen: boolean;
  setDetailsOpen: (open: boolean) => void;
}

export const ShellContext = createContext<ShellState | null>(null);

export function useShell(): ShellState {
  const state = useContext(ShellContext);
  if (!state) {
    throw new Error("useShell must be used within a ShellContext.Provider");
  }
  return state;
}
