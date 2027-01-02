import type { ReactNode } from "react";
import { Button } from "../Button";
import styles from "./Dialog.module.css";

export interface DialogHeaderProps {
  title: ReactNode;
  titleId?: string;
  onClose?: () => void;
  closeLabel?: string;
}

export default function DialogHeader({
  title,
  titleId,
  onClose,
  closeLabel,
}: DialogHeaderProps) {
  return (
    <header className={styles.header}>
      <h2 id={titleId} className={styles.title}>
        {title}
      </h2>
      {onClose ? (
        <Button
          variant="circle"
          size="sm"
          icon="Close"
          aria-label={closeLabel ?? "Close"}
          title={closeLabel}
          onClick={onClose}
        />
      ) : null}
    </header>
  );
}
