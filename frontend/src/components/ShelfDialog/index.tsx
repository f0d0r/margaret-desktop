import { useEffect, useId, useState } from "react";
import { ShelfService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type {
  Shelf,
  ShelfDetails,
} from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/shelf/models";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import ConfirmDialog from "../ConfirmDialog";
import Dialog from "../Dialog";
import DialogBody from "../Dialog/DialogBody";
import DialogFooter from "../Dialog/DialogFooter";
import DialogHeader from "../Dialog/DialogHeader";
import ErrorMessage from "../ErrorMessage";
import ShelfFormDialog from "./ShelfFormDialog";
import ShelfTable from "../ShelfTable";
import styles from "./ManageShelvesDialog.module.css";

interface ManageShelvesDialogProps {
  shelves: Shelf[];
  selectedShelfId: number;
  onClose: () => void;
  onReloadShelves: () => void;
  onShelfChange: (shelfId: number) => void;
}

interface ShelfDialogState {
  mode: "create" | "edit";
  shelf?: ShelfDetails;
}

export default function ManageShelvesDialog({
  shelves,
  selectedShelfId,
  onClose,
  onReloadShelves,
  onShelfChange,
}: ManageShelvesDialogProps) {
  useLanguage();
  const titleId = useId();
  const [selectedIds, setSelectedIds] = useState<Set<number>>(new Set());
  const [dialogState, setDialogState] = useState<ShelfDialogState | null>(null);
  const [deleteTargets, setDeleteTargets] = useState<Shelf[] | null>(null);
  const [loadingEdit, setLoadingEdit] = useState(false);
  const [actionError, setActionError] = useState<string | null>(null);

  useEffect(() => {
    setSelectedIds((prev) => {
      const next = new Set<number>();
      for (const id of prev) {
        if (shelves.some((shelf) => shelf.id === id && !shelf.builtIn)) {
          next.add(id);
        }
      }
      return next;
    });
  }, [shelves]);

  function openCreate() {
    setActionError(null);
    setDialogState({ mode: "create" });
  }

  async function openEdit() {
    if (selectedIds.size !== 1) return;
    const id = [...selectedIds][0];
    setActionError(null);
    setLoadingEdit(true);
    try {
      const details = await ShelfService.GetShelf(id);
      setDialogState({ mode: "edit", shelf: details });
    } catch {
      setActionError(m.shelfLoadError());
    } finally {
      setLoadingEdit(false);
    }
  }

  function openDelete() {
    const targets = shelves.filter(
      (shelf) => selectedIds.has(shelf.id) && !shelf.builtIn,
    );
    if (targets.length > 0) {
      setDeleteTargets(targets);
    }
  }

  function handleSaved(saved: Shelf) {
    setDialogState(null);
    setSelectedIds(new Set([saved.id]));
    onReloadShelves();
  }

  async function handleConfirmDelete() {
    if (!deleteTargets) return;
    const ids = deleteTargets.map((shelf) => shelf.id);
    await ShelfService.DeleteShelves(ids);
    setDeleteTargets(null);
    setSelectedIds(new Set());
    onReloadShelves();
    if (ids.includes(selectedShelfId)) {
      onShelfChange(0);
    }
  }

  function formatDeleteError(error: unknown): string {
    const message =
      error instanceof Error ? error.message.toLowerCase() : String(error).toLowerCase();
    return message.includes("built-in")
      ? m.shelfBuiltInError()
      : m.shelfDeleteError();
  }

  const selectedCount = selectedIds.size;

  return (
    <>
      <Dialog open onClose={onClose} labelledBy={titleId} className={styles.dialog}>
        <DialogHeader
          titleId={titleId}
          title={m.shelfManage()}
          onClose={onClose}
          closeLabel={m.close()}
        />
        <DialogBody>
          <div className={styles.toolbar}>
            <div className={styles.actions}>
              <Button
                icon="Plus"
                className={`${styles.toolButton} ${styles.addButton}`}
                onClick={openCreate}
              >
                {m.shelfManageAdd()}
              </Button>
              <Button
                icon="Edit"
                className={styles.toolButton}
                disabled={selectedCount !== 1 || loadingEdit}
                onClick={() => void openEdit()}
              >
                {m.shelfManageEdit()}
              </Button>
              <Button
                icon="Trash"
                className={`${styles.toolButton} ${styles.toolButtonDanger}`}
                disabled={selectedCount === 0}
                onClick={openDelete}
              >
                {m.shelfManageDelete()}
              </Button>
            </div>
            {selectedCount > 0 && (
              <span className={styles.selectionCount}>
                {m.shelfManageSelected({ count: selectedCount })}
              </span>
            )}
          </div>

          <ErrorMessage message={actionError ?? undefined} />

          <ShelfTable
            shelves={shelves}
            selectedIds={selectedIds}
            onSelectionChange={setSelectedIds}
          />

          <p className={styles.note}>{m.shelfManageNote()}</p>
        </DialogBody>
        <DialogFooter>
          <Button type="button" onClick={onClose}>
            {m.close()}
          </Button>
        </DialogFooter>
      </Dialog>

      {dialogState && (
        <ShelfFormDialog
          existingShelves={shelves}
          shelf={dialogState.shelf ?? null}
          onClose={() => setDialogState(null)}
          onSaved={handleSaved}
        />
      )}

      {deleteTargets && (
        <ConfirmDialog
          title={
            deleteTargets.length === 1
              ? m.shelfDeleteTitle()
              : m.shelfDeleteTitlePlural({ count: deleteTargets.length })
          }
          message={
            deleteTargets.length === 1
              ? m.shelfDeleteMessage({ name: deleteTargets[0].name })
              : m.shelfDeleteMessagePlural({ count: deleteTargets.length })
          }
          confirmLabel={m.shelfManageDelete()}
          cancelLabel={m.shelfCancel()}
          closeLabel={m.close()}
          confirmIcon="Trash"
          tone="danger"
          onClose={() => setDeleteTargets(null)}
          onConfirm={handleConfirmDelete}
          formatError={formatDeleteError}
        />
      )}
    </>
  );
}
