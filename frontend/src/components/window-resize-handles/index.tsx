// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect } from "react";
import type { PointerEvent as ReactPointerEvent } from "react";
import { System } from "@wailsio/runtime";
import { WindowResizeService } from "../../../bindings/github.com/f0d0r/margaret-desktop";
import styles from "./WindowResizeHandles.module.css";

type ResizeDirection = "n" | "ne" | "e" | "se" | "s" | "sw" | "w" | "nw";

const DIRECTIONS: ResizeDirection[] = ["n", "ne", "e", "se", "s", "sw", "w", "nw"];

interface WailsRuntime {
  _wails?: {
    setResizable?: (value: boolean) => void;
  };
}

export function WindowResizeHandles() {
  // Wails v3.2 exposes window._wails.environment asynchronously, so
  // System.IsLinux() can still be false on the first render.
  const isLinux = System.IsLinux() || /Linux/.test(navigator.userAgent);

  useEffect(() => {
    if (!isLinux) {
      return;
    }

    const runtime = (window as typeof window & WailsRuntime)._wails;
    if (!runtime?.setResizable) {
      return;
    }

    const original = runtime.setResizable;
    // Wails v3.0.0 passes widget-relative coordinates to GTK4's
    // gdk_toplevel_begin_resize on X11, which makes frameless edge resizing
    // jump by the window position. Disable Wails' edge handling and start the
    // native resize through WindowResizeService instead; keep GTK resizable.
    runtime.setResizable = () => original.call(runtime, false);
    original.call(runtime, false);

    return () => {
      runtime.setResizable = original;
      original.call(runtime, true);
    };
  }, [isLinux]);

  if (!isLinux) {
    return null;
  }

  const handlePointerDown = (event: ReactPointerEvent<HTMLDivElement>, direction: ResizeDirection) => {
    if (event.button !== 0) {
      return;
    }
    event.preventDefault();
    event.stopPropagation();
    void WindowResizeService.BeginResize(direction).catch(console.error);
  };

  return (
    <div className={styles.overlay} aria-hidden="true">
      {DIRECTIONS.map((direction) => (
        <div
          key={direction}
          className={`${styles.handle} ${styles[direction]}`}
          onPointerDown={(event) => handlePointerDown(event, direction)}
        />
      ))}
    </div>
  );
}
