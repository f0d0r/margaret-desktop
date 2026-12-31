import type { ReactNode } from "react";

export interface IconDefinition {
  /** SVG viewBox. Defaults to "0 0 24 24". */
  viewBox?: string;
  /** SVG stroke width for outline icons. Defaults to 1.8. */
  strokeWidth?: number;
  /** Filled icons use fill=currentColor and no stroke. */
  filled?: boolean;
  body: ReactNode;
}
