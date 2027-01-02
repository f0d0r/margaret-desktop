import { useMemo } from "react";
import {
  createColumnHelper,
  rowSelectionFeature,
  tableFeatures,
  useTable,
  type RowSelectionState,
} from "@tanstack/react-table";
import type { Shelf } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/shelf/models";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Icon } from "../Icon";
import styles from "./ShelfTable.module.css";

const features = tableFeatures({ rowSelectionFeature });
const columnHelper = createColumnHelper<typeof features, Shelf>();

interface ShelfTableProps {
  shelves: Shelf[];
  selectedIds: Set<number>;
  onSelectionChange: (ids: Set<number>) => void;
}

export default function ShelfTable({
  shelves,
  selectedIds,
  onSelectionChange,
}: ShelfTableProps) {
  const { locale } = useLanguage();

  const columns = useMemo(
    () =>
      columnHelper.columns([
        columnHelper.display({
          id: "select",
          header: ({ table }) => {
            const selectableCount = table
              .getRowModel()
              .rows.filter((row) => !row.original.builtIn).length;
            return (
              <input
                type="checkbox"
                aria-label={m.shelfManageSelectAll()}
                checked={table.getIsAllRowsSelected()}
                ref={(element) => {
                  if (element) {
                    element.indeterminate =
                      table.getIsSomeRowsSelected() && !table.getIsAllRowsSelected();
                  }
                }}
                disabled={selectableCount === 0}
                onChange={table.getToggleAllRowsSelectedHandler()}
              />
            );
          },
          cell: ({ row }) => (
            <input
              type="checkbox"
              aria-label={
                row.original.builtIn
                  ? `${row.original.name} — ${m.shelfKindBuiltIn()}`
                  : row.original.name
              }
              checked={row.getIsSelected()}
              disabled={row.original.builtIn}
              onClick={(event) => event.stopPropagation()}
              onChange={row.getToggleSelectedHandler()}
            />
          ),
        }),
        columnHelper.accessor("name", {
          header: () => m.shelfManageColumnName(),
          cell: (info) => <span className={styles.shelfName}>{info.getValue()}</span>,
        }),
        columnHelper.accessor("kind", {
          header: () => m.shelfManageColumnType(),
          cell: ({ row }) => {
            const shelf = row.original;
            if (shelf.builtIn) {
              return (
                <span className={`${styles.badge} ${styles.badgeBuiltin}`}>
                  {m.shelfKindBuiltIn()}
                </span>
              );
            }
            const smart = shelf.kind === "smart";
            return (
              <span className={`${styles.badge} ${smart ? styles.badgeSmart : ""}`}>
                <Icon name={smart ? "Filter" : "Folder"} size={12} />
                {smart ? m.shelfKindSmart() : m.shelfKindManual()}
              </span>
            );
          },
        }),
        columnHelper.display({
          id: "details",
          header: () => m.shelfManageColumnDetails(),
          cell: ({ row }) => {
            const shelf = row.original;
            if (shelf.kind === "manual") {
              return m.shelfDetailsBooks({ count: shelf.bookCount });
            }
            return shelf.builtIn ? m.shelfDetailsBuiltIn() : m.shelfDetailsSmart();
          },
        }),
      ]),
    [locale],
  );

  const rowSelection = useMemo<RowSelectionState>(() => {
    const next: RowSelectionState = {};
    for (const shelf of shelves) {
      if (selectedIds.has(shelf.id)) {
        next[String(shelf.id)] = true;
      }
    }
    return next;
  }, [shelves, selectedIds]);

  const table = useTable({
    features,
    data: shelves,
    columns,
    getRowId: (row) => String(row.id),
    enableRowSelection: (row) => !row.original.builtIn,
    state: { rowSelection },
    onRowSelectionChange: (updater) => {
      const next = typeof updater === "function" ? updater(rowSelection) : updater;
      const ids = new Set<number>();
      for (const shelf of shelves) {
        if (!shelf.builtIn && next[String(shelf.id)]) {
          ids.add(shelf.id);
        }
      }
      onSelectionChange(ids);
    },
  });

  return (
    <div className={styles.wrap}>
      <table className={styles.table}>
        <thead>
          {table.getHeaderGroups().map((headerGroup) => (
            <tr key={headerGroup.id}>
              {headerGroup.headers.map((header, index) => (
                <th
                  key={header.id}
                  className={index === 0 ? styles.colCheck : undefined}
                >
                  {header.isPlaceholder ? null : <table.FlexRender header={header} />}
                </th>
              ))}
            </tr>
          ))}
        </thead>
        <tbody>
          {table.getRowModel().rows.map((row) => (
            <tr
              key={row.id}
              className={[
                styles.row,
                row.original.builtIn && styles.rowBuiltIn,
                row.getIsSelected() && styles.rowSelected,
              ]
                .filter(Boolean)
                .join(" ")}
              onClick={() => {
                if (!row.original.builtIn) row.toggleSelected();
              }}
            >
              {row.getAllCells().map((cell, index) => (
                <td key={cell.id} className={index === 0 ? styles.colCheck : undefined}>
                  <table.FlexRender cell={cell} />
                </td>
              ))}
            </tr>
          ))}
          {shelves.length === 0 && (
            <tr>
              <td colSpan={4} className={styles.empty}>
                {m.shelfManageNoShelves()}
              </td>
            </tr>
          )}
        </tbody>
      </table>
    </div>
  );
}
