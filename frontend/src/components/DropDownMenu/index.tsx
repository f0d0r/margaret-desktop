import { useEffect, useId, useRef, useState } from "react";
import type { ReactNode } from "react";
import styles from "./DropDownMenu.module.css";

interface DropDownMenuProps {
  trigger: ReactNode;
  triggerClassName?: string;
  menuLabel?: string;
  align?: "start" | "end";
  menuClassName?: string;
  children: ReactNode | ((close: () => void) => ReactNode);
}

export default function DropDownMenu({
  trigger,
  triggerClassName,
  menuLabel,
  align = "end",
  menuClassName,
  children,
}: DropDownMenuProps) {
  const [open, setOpen] = useState(false);
  const wrapRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();

  function close() {
    setOpen(false);
    triggerRef.current?.focus();
  }

  useEffect(() => {
    if (!open) return;
    function onPointerDown(event: MouseEvent) {
      if (wrapRef.current && !wrapRef.current.contains(event.target as Node)) {
        setOpen(false);
      }
    }
    function onKeyDown(event: KeyboardEvent) {
      if (event.key === "Escape") {
        setOpen(false);
        triggerRef.current?.focus();
      }
    }
    document.addEventListener("mousedown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("mousedown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  const menuClasses = [
    styles.menu,
    align === "start" ? styles.menuStart : styles.menuEnd,
    menuClassName,
  ]
    .filter(Boolean)
    .join(" ");

  return (
    <div ref={wrapRef} className={styles.wrap}>
      <button
        ref={triggerRef}
        type="button"
        className={triggerClassName}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        onClick={() => setOpen((isOpen) => !isOpen)}
      >
        {trigger}
      </button>
      {open && (
        <div id={menuId} className={menuClasses} role="menu" aria-label={menuLabel}>
          {typeof children === "function" ? children(close) : children}
        </div>
      )}
    </div>
  );
}
