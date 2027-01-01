import { useLanguage } from "../../i18n/useLanguage";
import { Icon } from "../Icon";
import styles from "./Rating.module.css";

export interface RatingProps {
  value: number | null;
  className?: string;
}

export function Rating({ value, className }: RatingProps) {
  const { locale } = useLanguage();
  if (value == null) return null;

  const text = new Intl.NumberFormat(locale, {
    minimumFractionDigits: 1,
    maximumFractionDigits: 1,
  }).format(value);

  const classes = [styles.rating, className].filter(Boolean).join(" ");

  return (
    <span className={classes}>
      <Icon name="Star" size={14} />
      {text}
    </span>
  );
}
