import type { HTMLAttributes, ReactNode } from "react";
import styles from "./Panel.module.css";

export type PanelProps = {
  as?: "div" | "section" | "article" | "aside" | "main";
  className?: string;
  children?: ReactNode;
} & HTMLAttributes<HTMLElement>;

export default function Panel({ as: Component = "div", className, children, ...rest }: PanelProps) {
  const classes = [styles.panel, className].filter(Boolean).join(" ");

  return (
    <Component className={classes} {...rest}>
      {children}
    </Component>
  );
}
