import { useState, type ComponentType } from "react";
import type { PrimaryNavScreen } from "../../components/PrimaryNav";
import type { BookSort } from "../../components/LibraryToolbar";
import type { ViewMode } from "../../components/TitleBar";
import { AppShell } from "../../layouts/AppShell";
import { ShellContext } from "../../layouts/AppShell/ShellContext";
import AuthorsScreen from "../authors";
import LibraryScreen from "../library";
import PublishersScreen from "../publishers";
import SeriesScreen from "../series";

const SCREENS: Record<PrimaryNavScreen, ComponentType> = {
  library: LibraryScreen,
  series: SeriesScreen,
  authors: AuthorsScreen,
  publishers: PublishersScreen,
};

export default function MainScreen() {
  const [screen, setScreen] = useState<PrimaryNavScreen>("library");
  const [query, setQuery] = useState("");
  const [viewMode, setViewMode] = useState<ViewMode>("grid");
  const [navOpen, setNavOpen] = useState(true);
  const [detailsOpen, setDetailsOpen] = useState(true);
  const [shelfId, setShelfId] = useState(0);
  const [sort, setSort] = useState<BookSort>("recent");

  const Center = SCREENS[screen];

  return (
    <ShellContext.Provider
      value={{
        screen,
        navigate: setScreen,
        query,
        setQuery,
        viewMode,
        setViewMode,
        navOpen,
        setNavOpen,
        detailsOpen,
        setDetailsOpen,
        shelfId,
        setShelfId,
        sort,
        setSort,
      }}
    >
      <AppShell>
        <Center />
      </AppShell>
    </ShellContext.Provider>
  );
}
