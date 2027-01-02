const STAR_PATH =
  "M12 2.6l2.86 5.8 6.4.93-4.63 4.51 1.09 6.37L12 17.2l-5.72 3.01 1.09-6.37-4.63-4.51 6.4-.93L12 2.6z";

export type StarFill = "full" | "half" | "empty";

export interface StarProps {
  fill: StarFill;
  size?: number;
  /** Required for the half fill: the id of the gradient painted by the caller. */
  gradientId?: string;
  className?: string;
}

/**
 * One rating star. "half" is Star-specific (not an Icon fill mode): it is
 * painted with a left/right gradient whose id must be supplied by the caller.
 */
export function Star({ fill, size = 18, gradientId, className }: StarProps) {
  if (fill === "half" && gradientId) {
    return (
      <svg
        className={className}
        viewBox="0 0 24 24"
        width={size}
        height={size}
        aria-hidden="true"
      >
        <defs>
          <linearGradient id={gradientId} x1="0%" y1="0%" x2="100%" y2="0%">
            <stop offset="50%" stopColor="var(--star-color)" />
            <stop offset="50%" stopColor="var(--star-empty)" />
          </linearGradient>
        </defs>
        <path d={STAR_PATH} fill={`url(#${gradientId})`} />
      </svg>
    );
  }

  return (
    <svg
      className={className}
      viewBox="0 0 24 24"
      width={size}
      height={size}
      aria-hidden="true"
    >
      <path d={STAR_PATH} fill={fill === "full" ? "var(--star-color)" : "var(--star-empty)"} />
    </svg>
  );
}
