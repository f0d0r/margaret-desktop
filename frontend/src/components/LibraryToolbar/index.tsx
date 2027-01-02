import { useEffect, useState } from "react";
import { ShelfService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { Shelf } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/shelf/models";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import { ButtonGroup } from "../ButtonGroup";
import { Icon } from "../Icon";
import ManageShelvesDialog from "../ShelfDialog";
import ShelfFormDialog from "../ShelfDialog/ShelfFormDialog";
import type { ViewMode } from "../TitleBar";
import styles from "./LibraryToolbar.module.css";
import DropDownMenu from "../DropDownMenu";
import DropDownMenuItem from "../DropDownMenu/DropDownMenuItem";
import DropDownMenuSeparator from "../DropDownMenu/DropDownMenuSeparator";
import DropDownMenuLabel from "../DropDownMenu/DropDownMenuLabel";

export type BookSort = "recent" | "title" | "author" | "rating";

export interface LibraryToolbarProps {
  viewMode: ViewMode;
  onViewModeChange: (mode: ViewMode) => void;
  sort: BookSort;
  onSortChange: (sort: BookSort) => void;
  selectedShelfId: number;
  onShelfChange: (shelfId: number) => void;
}

export function LibraryToolbar({
  viewMode,
  onViewModeChange,
  sort,
  onSortChange,
  selectedShelfId,
  onShelfChange,
}: LibraryToolbarProps) {
  useLanguage();
  const [shelves, setShelves] = useState<Shelf[]>([]);
  const [shelvesReloadToken, setShelvesReloadToken] = useState(0);
  const [newShelfOpen, setNewShelfOpen] = useState(false);
  const [manageOpen, setManageOpen] = useState(false);

  const selectedShelf = shelves.find((shelf) => shelf.id === selectedShelfId);
  const shelfLabel = selectedShelfId === 0 ? m.shelfAllBooks() : selectedShelf?.name ?? m.shelfAllBooks();

  const sortOptions: { value: BookSort; label: string }[] = [
    { value: "recent", label: m.sortRecentlyAdded() },
    { value: "title", label: m.sortTitle() },
    { value: "author", label: m.sortAuthor() },
    { value: "rating", label: m.sortRating() },
  ];
  const sortLabel = sortOptions.find((option) => option.value === sort)?.label ?? m.sortRecentlyAdded();

  useEffect(() => {
    let cancelled = false;
    ShelfService.ListShelves()
      .then((items) => {
        if (!cancelled) setShelves(items ?? []);
      })
      .catch(() => {
        if (!cancelled) setShelves([]);
      });
    return () => {
      cancelled = true;
    };
  }, [shelvesReloadToken]);

  function handleShelfSaved(shelf: Shelf) {
    setNewShelfOpen(false);
    setShelvesReloadToken((token) => token + 1);
    onShelfChange(shelf.id);
  }

  return (
    <>
      <header className={styles.toolbar}>
      <DropDownMenu
        trigger={
          <>
            {selectedShelf && (
              <Icon
                name={selectedShelf.kind === "smart" ? "Filter" : "Folder"}
                size="1em"
                title={
                  selectedShelf.kind === "smart"
                    ? m.shelfKindSmart()
                    : m.shelfKindManual()
                }
                className={styles.shelfKindIcon}
              />
            )}
            <span>{shelfLabel}</span>
            <Icon name="ChevronDown" size={17} className={styles.chevron} />
          </>
        }
        triggerClassName={styles.shelf}
        menuLabel={m.shelfMenuLabel()}
        align="start"
        menuClassName={styles.shelfMenu}
      >
        {(close) => (
          <>
            <DropDownMenuItem
              role="menuitemradio"
              selected={selectedShelfId === 0}
              onClick={() => {
                onShelfChange(0);
                close();
              }}
            >
              {m.shelfAllBooks()}
            </DropDownMenuItem>
            <DropDownMenuSeparator />
            <DropDownMenuLabel>{m.shelfMenuLabel()}</DropDownMenuLabel>
            {shelves.map((shelf) => {
              const kindLabel =
                shelf.kind === "smart" ? m.shelfKindSmart() : m.shelfKindManual();
              return (
                <DropDownMenuItem
                  key={shelf.id}
                  icon={shelf.kind === "smart" ? "Filter" : "Folder"}
                  title={kindLabel}
                  aria-label={`${shelf.name} — ${kindLabel}`}
                  role="menuitemradio"
                  selected={selectedShelfId === shelf.id}
                  onClick={() => {
                    onShelfChange(shelf.id);
                    close();
                  }}
                >
                  {shelf.name}
                </DropDownMenuItem>
              );
            })}
            <DropDownMenuSeparator />
            <DropDownMenuItem
              icon="Plus"
              onClick={() => {
                close();
                setNewShelfOpen(true);
              }}
            >
              {m.shelfAddNew()}
            </DropDownMenuItem>
            <DropDownMenuItem
              icon="Settings"
              onClick={() => {
                close();
                setManageOpen(true);
              }}
            >
              {m.shelfManage()}
            </DropDownMenuItem>
          </>
        )}
      </DropDownMenu>

      <div className={styles.actions}>
        <button type="button" className={styles.addBooks}>
          <Icon name="Plus" size={15} className={styles.addIcon} />
          <span>{m.addBooks()}</span>
        </button>

        <DropDownMenu
          trigger={
            <>
              <span className={styles.sortPrefix}>{m.sortBy()}</span>
              <span className={styles.sortValue}>{sortLabel}</span>
              <Icon name="ChevronDown" size={14} className={styles.chevron} />
            </>
          }
          triggerClassName={styles.sort}
          menuLabel={m.sortBy()}
          align="end"
        >
          {(close) =>
            sortOptions.map((option) => {
              const selected = option.value === sort;
              return (
                <DropDownMenuItem
                  key={option.value}
                  role="menuitemradio"
                  selected={selected}
                  onClick={() => {
                    onSortChange(option.value);
                    close();
                  }}
                >
                  {option.label}
                </DropDownMenuItem>
              );
            })
          }
        </DropDownMenu>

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
      {newShelfOpen && (
        <ShelfFormDialog
          existingShelves={shelves}
          onClose={() => setNewShelfOpen(false)}
          onSaved={handleShelfSaved}
        />
      )}
      {manageOpen && (
        <ManageShelvesDialog
          shelves={shelves}
          selectedShelfId={selectedShelfId}
          onClose={() => setManageOpen(false)}
          onReloadShelves={() => setShelvesReloadToken((token) => token + 1)}
          onShelfChange={onShelfChange}
        />
      )}
    </>
  );
}
