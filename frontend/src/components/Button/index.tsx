import type { ButtonHTMLAttributes, ReactNode } from "react";
import { Icon } from "../Icon";
import type { IconName } from "../Icon";
import styles from "./Button.module.css";

type ButtonVariant = "default" | "nav" | "circle";
type ButtonTone = "default" | "primary" | "danger";
type ButtonSize = "sm" | "md";

type ButtonCommonProps = Omit<ButtonHTMLAttributes<HTMLButtonElement>, "children" | "aria-label"> & {
  icon?: IconName;
  badge?: string | number;
  variant?: ButtonVariant;
  pressed?: boolean;
  tone?: ButtonTone;
  size?: ButtonSize;
  className?: string;
};

export type ButtonProps = ButtonCommonProps &
  (
    | { icon: IconName; children?: never; "aria-label": string }
    | { icon?: IconName; children: ReactNode; "aria-label"?: string }
  );

export function Button({
  icon,
  badge,
  variant = "default",
  pressed,
  tone = "default",
  size = "md",
  className,
  children,
  type = "button",
  ...rest
}: ButtonProps) {
  const hasLabel = children !== undefined && children !== null && children !== false && children !== "";
  const hasBadge = badge !== undefined && badge !== null && badge !== "";

  if (import.meta.env.DEV && !hasLabel && !rest["aria-label"]) {
    console.warn("Button: icon-only buttons require an aria-label.");
  }

  const iconSize =
    variant === "nav" ? 18 : variant === "circle" ? (size === "sm" ? 15 : 16) : size === "sm" ? 14 : 16;
  const classes = [
    styles.button,
    styles[variant],
    styles[size],
    !hasLabel && variant !== "circle" && styles.iconOnly,
    pressed && styles.pressed,
    tone === "primary" && styles.primary,
    tone === "danger" && styles.danger,
    className,
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <button type={type} className={classes} aria-pressed={pressed} {...rest}>
      {icon ? <Icon name={icon} size={iconSize} className={styles.icon} /> : null}
      {hasLabel ? <span className={styles.label}>{children}</span> : null}
      {hasBadge ? <span className={styles.badge}>{badge}</span> : null}
    </button>
  );
}
