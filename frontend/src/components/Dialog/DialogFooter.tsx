import type { ReactNode } from "react";
import styles from "./Dialog.module.css";

export interface DialogFooterProps {
  children: ReactNode;
  className?: string;
}

export default function DialogFooter({ children, className }: DialogFooterProps) {
  const classes = [styles.footer, className].filter(Boolean).join(" ");
  return <footer className={classes}>{children}</footer>;
}
