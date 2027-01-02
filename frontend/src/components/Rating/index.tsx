import { useId } from "react";
import { useLanguage } from "../../i18n/useLanguage";
import { Star, type StarFill } from "../Star";
import styles from "./Rating.module.css";

export interface RatingProps {
  value: number | null;
  className?: string;
  /**
   * Compact (default): one star + the numeric value, as on cards and rows.
   * Non-compact: five stars (with a half star from 0.4), for the inspector.
   */
  compact?: boolean;
  /** Icon size for the non-compact five-star display. Default 18. */
  size?: number;
}

export function Rating({ value, className, compact = true, size = 18 }: RatingProps) {
  const { locale } = useLanguage();
  const gradientId = useId();
  if (value == null) return null;

  const text = new Intl.NumberFormat(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(value);

  if (compact) {
    return (
      <span className={[styles.rating, className].filter(Boolean).join(" ")}>
        <Star fill="full" size={14} />
        {text}
      </span>
    );
  }

  const full = Math.floor(value);
  const hasHalf = value - full >= 0.4;

  const stars = Array.from({ length: 5 }, (_, idx) => {
    const i = idx + 1;
    const fill: StarFill = i <= full ? "full" : i === full + 1 && hasHalf ? "half" : "empty";
    return <Star key={i} fill={fill} size={size} gradientId={gradientId} />;
  });

  return (
    <span
      className={[styles.stars, className].filter(Boolean).join(" ")}
      role="img"
      aria-label={text}
    >
      {stars}
    </span>
  );
}
