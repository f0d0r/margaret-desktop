import { forwardRef, useId } from "react";
import type { InputHTMLAttributes, ReactNode } from "react";
import ErrorMessage from "../ErrorMessage";
import { Icon } from "../Icon";
import type { IconName } from "../Icon";
import styles from "./TextField.module.css";

export interface TextFieldProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "size"> {
  value: string;
  onChange: (value: string) => void;
  icon?: IconName;
  invalid?: boolean;
  error?: string;
  reserveErrorSpace?: boolean;
  size?: "md" | "sm";
  action?: ReactNode;
  className?: string;
}

export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { value, onChange, icon, invalid = false, error, reserveErrorSpace = false, size = "md", action, className, id, ...rest },
  ref,
) {
  const errorId = useId();
  const isInvalid = invalid || Boolean(error);
  const describedBy =
    [rest["aria-describedby"], error ? errorId : undefined].filter(Boolean).join(" ") || undefined;
  const rootClasses = [styles.root, size === "sm" && styles.sm, className]
    .filter(Boolean)
    .join(" ");
  const fieldClasses = [styles.field, isInvalid && styles.invalid].filter(Boolean).join(" ");

  return (
    <div className={rootClasses}>
      <div className={fieldClasses}>
        <label className={styles.inputArea} htmlFor={id}>
          {icon ? <Icon name={icon} className={styles.icon} /> : null}
          <input
            {...rest}
            ref={ref}
            id={id}
            className={styles.input}
            value={value}
            onChange={(event) => onChange(event.target.value)}
            aria-invalid={isInvalid || undefined}
            aria-describedby={describedBy}
          />
        </label>
        {action ? <div className={styles.action}>{action}</div> : null}
      </div>
      <ErrorMessage id={errorId} message={error} reserveSpace={reserveErrorSpace} />
    </div>
  );
});
