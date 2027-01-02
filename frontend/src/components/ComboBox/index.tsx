import { forwardRef, useId } from "react";
import type { SelectHTMLAttributes } from "react";
import ErrorMessage from "../ErrorMessage";
import { Icon } from "../Icon";
import styles from "./ComboBox.module.css";

interface ComboBoxOption {
  value: string;
  label: string;
}

interface ComboBoxProps
  extends Omit<SelectHTMLAttributes<HTMLSelectElement>, "value" | "onChange" | "size"> {
  value: string;
  onChange: (value: string) => void;
  options: ComboBoxOption[];
  invalid?: boolean;
  error?: string;
  reserveErrorSpace?: boolean;
  size?: "md" | "sm";
  className?: string;
}

const ComboBox = forwardRef<HTMLSelectElement, ComboBoxProps>(function ComboBox(
  { value, onChange, options, invalid = false, error, reserveErrorSpace = false, size = "md", className, id, ...rest },
  ref,
) {
  const errorId = useId();
  const isInvalid = invalid || Boolean(error);
  const describedBy =
    [rest["aria-describedby"], error ? errorId : undefined].filter(Boolean).join(" ") || undefined;
  const rootClasses = [styles.root, size === "sm" && styles.sm, className].filter(Boolean).join(" ");
  const fieldClasses = [styles.field, isInvalid && styles.invalid].filter(Boolean).join(" ");

  return (
    <div className={rootClasses}>
      <div className={fieldClasses}>
        <select
          {...rest}
          ref={ref}
          id={id}
          className={styles.select}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={isInvalid || undefined}
          aria-describedby={describedBy}
        >
          {options.map((option) => (
            <option key={option.value} value={option.value}>
              {option.label}
            </option>
          ))}
        </select>
        <Icon name="ChevronDown" size={14} className={styles.chevron} />
      </div>
      <ErrorMessage id={errorId} message={error} reserveSpace={reserveErrorSpace} />
    </div>
  );
});

export default ComboBox;
