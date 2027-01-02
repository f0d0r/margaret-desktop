import type { ButtonHTMLAttributes, ReactNode } from "react";
import { Icon } from "../Icon";
import type { IconName } from "../Icon";
import styles from "./DropDownMenu.module.css";

type MenuItemRole = "menuitem" | "menuitemradio" | "menuitemcheckbox";

interface DropDownMenuItemProps extends Omit<ButtonHTMLAttributes<HTMLButtonElement>, "role"> {
  icon?: IconName;
  selected?: boolean;
  role?: MenuItemRole;
  children: ReactNode;
}

export default function DropDownMenuItem({
  icon,
  selected = false,
  role = "menuitem",
  children,
  className,
  type = "button",
  ...rest
}: DropDownMenuItemProps) {
  const classes = [styles.item, selected && styles.selected, className].filter(Boolean).join(" ");
  const isCheckable = role === "menuitemradio" || role === "menuitemcheckbox";

  return (
    <button
      {...rest}
      type={type}
      role={role}
      aria-checked={isCheckable ? selected : undefined}
      className={classes}
    >
      {icon ? <Icon name={icon} size={14} className={styles.itemIcon} /> : null}
      <span>{children}</span>
    </button>
  );
}
