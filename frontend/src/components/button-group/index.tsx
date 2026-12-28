// SPDX-License-Identifier: AGPL-3.0-or-later

import type { ReactNode } from "react";
import styles from "./ButtonGroup.module.css";

export interface ButtonGroupProps {
  label: string;
  variant?: "segmented" | "plain";
  children: ReactNode;
  className?: string;
}

export function ButtonGroup({ label, variant = "plain", children, className }: ButtonGroupProps) {
  const classes = [styles.group, variant === "segmented" && styles.segmented, className]
    .filter(Boolean)
    .join(" ");

  return (
    <div role="group" aria-label={label} className={classes}>
      {children}
    </div>
  );
}
