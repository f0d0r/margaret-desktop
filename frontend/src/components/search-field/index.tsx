// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useRef } from "react";
import type { KeyboardEvent } from "react";
import { Icon } from "../icon";
import type { IconName } from "../icon";
import styles from "./SearchField.module.css";

export interface SearchFieldProps {
  value: string;
  onChange: (value: string) => void;
  placeholder?: string;
  shortcutLabel?: string;
  ariaLabel?: string;
  icon?: IconName;
  className?: string;
}

export function SearchField({
  value,
  onChange,
  placeholder = "Search your library...",
  shortcutLabel = "Ctrl + K",
  ariaLabel = "Search your library",
  icon = "Search",
  className,
}: SearchFieldProps) {
  const inputRef = useRef<HTMLInputElement>(null);
  const classes = [styles.searchField, className].filter(Boolean).join(" ");

  useEffect(() => {
    const handleShortcut = (event: globalThis.KeyboardEvent) => {
      if (!(event.ctrlKey || event.metaKey) || event.altKey) {
        return;
      }
      if (event.key.toLowerCase() !== "k") {
        return;
      }

      event.preventDefault();
      const input = inputRef.current;
      if (!input) {
        return;
      }
      input.focus();
      input.select();
    };

    window.addEventListener("keydown", handleShortcut);
    return () => window.removeEventListener("keydown", handleShortcut);
  }, []);

  const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
    if (event.key !== "Escape") {
      return;
    }

    event.preventDefault();
    if (value) {
      onChange("");
    } else {
      event.currentTarget.blur();
    }
  };

  const handleClear = () => {
    onChange("");
    inputRef.current?.focus();
  };

  return (
    <div className={classes}>
      <Icon name={icon} size={16} className={styles.searchIcon} />
      <input
        ref={inputRef}
        type="search"
        className={styles.searchInput}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        onKeyDown={handleKeyDown}
        placeholder={placeholder}
        aria-label={ariaLabel}
        autoComplete="off"
        spellCheck={false}
      />
      {value ? (
        <button
          type="button"
          className={styles.clearButton}
          onClick={handleClear}
          aria-label="Clear search"
          title="Clear search"
        >
          <Icon name="Close" size={14} />
        </button>
      ) : (
        <kbd className={styles.kbdChip} aria-hidden="true">
          {shortcutLabel}
        </kbd>
      )}
    </div>
  );
}
