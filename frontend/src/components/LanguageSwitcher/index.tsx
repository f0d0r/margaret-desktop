// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useId, useRef, useState } from "react";
import { m } from "../../paraglide/messages";
import { AVAILABLE_LOCALES, LANGUAGE_NAMES } from "../../i18n/locale";
import { useLanguage } from "../../i18n/useLanguage";
import { Icon } from "../Icon";
import styles from "./LanguageSwitcher.module.css";

export function LanguageSwitcher() {
  const { locale, setLocale } = useLanguage();
  const [open, setOpen] = useState(false);
  const wrapperRef = useRef<HTMLDivElement>(null);
  const triggerRef = useRef<HTMLButtonElement>(null);
  const menuId = useId();
  const label = m.languageLabel();

  useEffect(() => {
    if (!open) return;

    const onPointerDown = (event: PointerEvent) => {
      if (!wrapperRef.current?.contains(event.target as Node)) {
        setOpen(false);
      }
    };
    const onKeyDown = (event: globalThis.KeyboardEvent) => {
      if (event.key === "Escape") {
        setOpen(false);
        triggerRef.current?.focus();
      }
    };

    document.addEventListener("pointerdown", onPointerDown);
    document.addEventListener("keydown", onKeyDown);
    return () => {
      document.removeEventListener("pointerdown", onPointerDown);
      document.removeEventListener("keydown", onKeyDown);
    };
  }, [open]);

  return (
    <div className={styles.switcher} ref={wrapperRef}>
      <button
        ref={triggerRef}
        type="button"
        className={styles.trigger}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={menuId}
        aria-label={label}
        title={label}
        onClick={() => setOpen((current) => !current)}
      >
        <Icon name="Globe" size={14} className={styles.globe} />
        <span className={styles.current}>{LANGUAGE_NAMES[locale]}</span>
        <Icon
          name="ChevronDown"
          size={12}
          className={`${styles.chevron} ${open ? styles.chevronOpen : ""}`}
        />
      </button>

      <div
        id={menuId}
        className={styles.menu}
        role="menu"
        aria-label={label}
        hidden={!open}
      >
        {AVAILABLE_LOCALES.map((option) => {
          const selected = option === locale;
          return (
            <button
              key={option}
              type="button"
              role="menuitemradio"
              aria-checked={selected}
              data-locale={option}
              className={`${styles.option} ${selected ? styles.optionSelected : ""}`}
              onClick={() => {
                setLocale(option);
                setOpen(false);
                triggerRef.current?.focus();
              }}
            >
              {LANGUAGE_NAMES[option]}
            </button>
          );
        })}
      </div>
    </div>
  );
}
