import { forwardRef, useId } from "react";
import type { InputHTMLAttributes, ReactNode } from "react";
import { Icon } from "../icon";
import type { IconName } from "../icon";
import styles from "./TextField.module.css";

export interface TextFieldProps
  extends Omit<InputHTMLAttributes<HTMLInputElement>, "value" | "onChange" | "size"> {
  value: string;
  onChange: (value: string) => void;
  icon?: IconName;
  invalid?: boolean;
  error?: string;
  reserveErrorSpace?: boolean;
  action?: ReactNode;
  className?: string;
}

export const TextField = forwardRef<HTMLInputElement, TextFieldProps>(function TextField(
  { value, onChange, icon, invalid = false, error, reserveErrorSpace = false, action, className, id, ...rest },
  ref,
) {
  const errorId = useId();
  const isInvalid = invalid || Boolean(error);
  const describedBy =
    [rest["aria-describedby"], error ? errorId : undefined].filter(Boolean).join(" ") || undefined;
  const rootClasses = [styles.root, className].filter(Boolean).join(" ");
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
      {error ? (
        <p id={errorId} className={styles.error} role="alert">
          {error}
        </p>
      ) : reserveErrorSpace ? (
        <p className={styles.error} aria-hidden="true" />
      ) : null}
    </div>
  );
});
