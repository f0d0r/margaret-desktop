import { useRef, type ReactNode } from "react";
import { Group, Panel, type PanelImperativeHandle } from "react-resizable-panels";
import { Splitter, type SplitterEdge } from "../../components/Splitter";
import styles from "./ScreenLayout.module.css";

export interface ScreenPanelProps {
  /** Panel content (e.g. BookInspector). */
  content: ReactNode;
  open: boolean;
  onOpenChange: (open: boolean) => void;
  /** Initial size in px. Default 314 (vertical) / 200 (horizontal). */
  initialSize?: number;
  /** Minimum size in px. Default 250. */
  min?: number;
  /** Maximum size in px. Default 460. */
  max?: number;
  /** Accessible label for the splitter separator. */
  ariaLabel?: string;
}

export interface ScreenLayoutProps {
  /** Centre content. */
  main: ReactNode;
  left?: ScreenPanelProps;
  right?: ScreenPanelProps;
  top?: ScreenPanelProps;
  bottom?: ScreenPanelProps;
}

const DEFAULT_MIN_MAIN = 650;

function groupWithSidePanel(
  side: ReactNode,
  sideFirst: boolean,
  main: ReactNode,
  sidePanel: ScreenPanelProps,
  axis: "horizontal" | "vertical",
  isLeftOrTop: boolean,
) {
  const panelRef = useRef<PanelImperativeHandle | null>(null);
  const lastOpenRef = useRef(sidePanel.open);

  // Sync imperative collapse/expand when the host toggles the panel
  // (pill click already handled by the library's own toggle on drag past
  // the threshold; this covers programmatic open/close from the screen).
  if (lastOpenRef.current !== sidePanel.open) {
    lastOpenRef.current = sidePanel.open;
    if (panelRef.current) {
      if (sidePanel.open) panelRef.current.expand();
      else panelRef.current.collapse();
    }
  }

  const handleToggle = () => {
    const ref = panelRef.current;
    if (!ref) return;
    if (ref.isCollapsed()) ref.expand();
    else ref.collapse();
  };

  const sideEl = (
    <Panel
      key="side"
      panelRef={panelRef}
      defaultSize={sidePanel.open ? (sidePanel.initialSize ?? (axis === "horizontal" ? 314 : 200)) : "0px"}
      minSize={sidePanel.min ?? 250}
      maxSize={sidePanel.max ?? (axis === "horizontal" ? 460 : 320)}
      // Keep the pixel size when the window shrinks; the main panel
      // absorbs the change (down to its 600px minimum) instead of the
      // side panels squeezing it proportionally.
      groupResizeBehavior="preserve-pixel-size"
      collapsible
      collapsedSize="0px"
      // 1px past the minimum collapses (the library's threshold is half the
      // min by default; pin it to 1px to match the agreed behaviour).
      collapsedThreshold="1px"
      onResize={(size) => {
        const open = !(size.inPixels === 0);
        if (open !== sidePanel.open) sidePanel.onOpenChange(open);
      }}
    >
      {side}
    </Panel>
  );

  const mainEl = (
    <Panel key="main" minSize={`${DEFAULT_MIN_MAIN}px`}>
      {main}
    </Panel>
  );

  const edge: SplitterEdge = isLeftOrTop
    ? axis === "horizontal"
      ? "left"
      : "top"
    : axis === "horizontal"
      ? "right"
      : "bottom";

  return (
    <Group orientation={axis} className={styles.group}>
      {sideFirst ? (
        <>
          {sideEl}
          <Splitter
            edge={edge}
            open={sidePanel.open}
            onToggle={handleToggle}
            ariaLabel={sidePanel.ariaLabel}
            title={sidePanel.ariaLabel}
          />
          {mainEl}
        </>
      ) : (
        <>
          {mainEl}
          <Splitter
            edge={edge}
            open={sidePanel.open}
            onToggle={handleToggle}
            ariaLabel={sidePanel.ariaLabel}
            title={sidePanel.ariaLabel}
          />
          {sideEl}
        </>
      )}
    </Group>
  );
}

/**
 * Configurable screen layout built on react-resizable-panels: main
 * content with optional edge panels on any side, each collapsible and
 * resizable via the shared Splitter. Panel sizes are owned by the
 * library (per-screen internal state, not persisted).
 */
export function ScreenLayout({ main, left, right, top, bottom }: ScreenLayoutProps) {
  let content: ReactNode = <div className={styles.mainPlain}>{main}</div>;

  if (top) {
    content = groupWithSidePanel(top.content, true, content, top, "vertical", true);
  }
  if (bottom) {
    content = groupWithSidePanel(bottom.content, false, content, bottom, "vertical", false);
  }
  if (left) {
    content = groupWithSidePanel(left.content, true, content, left, "horizontal", true);
  }
  if (right) {
    content = groupWithSidePanel(right.content, false, content, right, "horizontal", false);
  }

  return <div className={styles.layout}>{content}</div>;
}
