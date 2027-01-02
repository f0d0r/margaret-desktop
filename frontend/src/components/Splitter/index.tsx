import { Separator } from "react-resizable-panels";
import { Icon } from "../Icon";
import styles from "./Splitter.module.css";

export type SplitterEdge = "left" | "right" | "top" | "bottom";

export interface SplitterProps {
  /** Which edge of the layout the panel sits on (drives pill orientation). */
  edge: SplitterEdge;
  /** Whether the adjacent panel is currently open (drives pill/chevron). */
  open: boolean;
  /** Toggle the panel (pill click / double-click / Enter). */
  onToggle: () => void;
  /** Accessible label for the separator. */
  ariaLabel?: string;
  /** Optional title shown on hover. */
  title?: string;
}

/**
 * Visual pill handle for the react-resizable-panels Separator. All drag,
 * keyboard and collapse behaviour comes from the library; this component
 * only renders the centred pill track. Double-clicking the separator
 * line toggles via the panel's imperative API in the host layout, and a
 * pill click toggles through onToggle.
 */
export function Splitter({ edge, open, onToggle, ariaLabel, title }: SplitterProps) {
  const vertical = edge === "left" || edge === "right";

  return (
    <Separator
      className={styles.handle}
      data-edge={edge}
      data-closed={String(!open)}
      aria-label={ariaLabel}
      title={title}
      onClick={(event) => {
        // Pill click toggles; clicks on the line itself only start a drag.
        const target = event.currentTarget;
        const pill = target.querySelector<HTMLElement>("[data-splitter-pill]");
        if (!pill) return;
        const rect = pill.getBoundingClientRect();
        if (
          event.clientX >= rect.left &&
          event.clientX <= rect.right &&
          event.clientY >= rect.top &&
          event.clientY <= rect.bottom
        ) {
          onToggle();
        }
      }}
    >
      <span data-splitter-pill className={styles.pill} aria-hidden="true">
        <Icon name="ChevronRight" className={styles.chevron} />
        <span className={styles.grip}>
          <i />
          <i />
          <i />
        </span>
      </span>
      <span className={styles.srOnly}>{vertical ? "" : ""}</span>
    </Separator>
  );
}
