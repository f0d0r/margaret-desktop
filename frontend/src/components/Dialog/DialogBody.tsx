import type { ReactNode } from "react";
import styles from "./Dialog.module.css";

export interface DialogBodyProps {
  children: ReactNode;
  className?: string;
}

export default function DialogBody({ children, className }: DialogBodyProps) {
  const classes = [styles.body, className].filter(Boolean).join(" ");
  return <div className={classes}>{children}</div>;
}
