import { useId, useState } from "react";
import type { ReactNode } from "react";
import { Button } from "../Button";
import Dialog from "../Dialog";
import DialogBody from "../Dialog/DialogBody";
import DialogFooter from "../Dialog/DialogFooter";
import DialogHeader from "../Dialog/DialogHeader";
import ErrorMessage from "../ErrorMessage";
import type { IconName } from "../Icon";
import styles from "./ConfirmDialog.module.css";

interface ConfirmDialogProps {
  title: ReactNode;
  message: ReactNode;
  confirmLabel: string;
  cancelLabel: string;
  closeLabel?: string;
  confirmIcon?: IconName;
  tone?: "primary" | "danger";
  onClose: () => void;
  onConfirm: () => Promise<void> | void;
  formatError?: (error: unknown) => string;
}

function errorMessageOf(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message;
    if (typeof message === "string") return message;
  }
  return String(error);
}

export default function ConfirmDialog({
  title,
  message,
  confirmLabel,
  cancelLabel,
  closeLabel,
  confirmIcon,
  tone = "primary",
  onClose,
  onConfirm,
  formatError,
}: ConfirmDialogProps) {
  const titleId = useId();
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function handleConfirm() {
    if (submitting) return;
    setSubmitting(true);
    setError(null);
    try {
      await onConfirm();
    } catch (err) {
      setError(formatError ? formatError(err) : errorMessageOf(err));
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Dialog open onClose={onClose} labelledBy={titleId} className={styles.dialog}>
      <DialogHeader
        titleId={titleId}
        title={title}
        onClose={onClose}
        closeLabel={closeLabel ?? cancelLabel}
      />
      <DialogBody>
        <p className={styles.message}>{message}</p>
        <ErrorMessage message={error ?? undefined} />
      </DialogBody>
      <DialogFooter>
        <Button type="button" onClick={onClose} disabled={submitting}>
          {cancelLabel}
        </Button>
        <Button
          type="button"
          tone={tone}
          icon={confirmIcon}
          disabled={submitting}
          onClick={() => void handleConfirm()}
        >
          {confirmLabel}
        </Button>
      </DialogFooter>
    </Dialog>
  );
}
