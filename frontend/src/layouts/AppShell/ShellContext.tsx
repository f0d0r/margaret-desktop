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
  /**
   * Whether the Library details panel is open. Owned by the shell (not
   * the Library screen) so the splitter state survives screen switches,
   * exactly like navOpen does.
   */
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
