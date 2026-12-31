// SPDX-License-Identifier: AGPL-3.0-or-later

import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import type { IconName } from "../Icon";
import styles from "./PrimaryNav.module.css";

export type PrimaryNavScreen = "library" | "series" | "authors" | "publishers";

export interface PrimaryNavProps {
  screen: PrimaryNavScreen;
  onNavigate: (screen: PrimaryNavScreen) => void;
  libraryCount?: number;
  className?: string;
}

export function PrimaryNav({ screen, onNavigate, libraryCount, className }: PrimaryNavProps) {
  const { locale } = useLanguage();

  const items: { id: PrimaryNavScreen; label: string; icon: IconName; badge?: string }[] = [
    { id: "library", label: m.navLibrary(), icon: "BookOpen", badge: libraryCount === undefined ? undefined : new Intl.NumberFormat(locale).format(libraryCount) },
    { id: "series", label: m.navSeries(), icon: "Series" },
    { id: "authors", label: m.navAuthors(), icon: "User" },
    { id: "publishers", label: m.navPublishers(), icon: "Globe" },
  ];

  const classes = [styles.primaryNav, className].filter(Boolean).join(" ");

  return (
    <nav className={classes} aria-label={m.primaryNavLabel()}>
      <div className={styles.art} aria-hidden="true">
        <img className={styles.artImg} src="/assets/margaret-sidebar.png" alt="" decoding="sync" />
        <div className={styles.artVignette} />
      </div>
      <div className={styles.inner}>
        <div className={styles.brand}>
          <img className={styles.logo} src="/assets/margaret-logo.svg" alt="Margaret" />
        </div>

        <ul className={styles.navList}>
          {items.map((item) => (
            <li key={item.id}>
              <Button
                variant="nav"
                icon={item.icon}
                badge={item.badge}
                pressed={screen === item.id}
                aria-current={screen === item.id ? "page" : undefined}
                onClick={() => onNavigate(item.id)}
              >
                {item.label}
              </Button>
            </li>
          ))}
        </ul>
      </div>
    </nav>
  );
}
