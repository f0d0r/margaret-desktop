import { forwardRef, useImperativeHandle, useRef, useState } from "react";
import { DialogService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Icon } from "../icon";
import { TextField } from "../text-field";
import type { TextFieldProps } from "../text-field";
import styles from "./PathPicker.module.css";

export type PathPickerMode = "file" | "folder";

export interface PathPickerFilter {
  name: string;
  extensions: string[];
}

export interface PathPickerProps extends Omit<TextFieldProps, "icon" | "action"> {
  mode?: PathPickerMode;
  filters?: PathPickerFilter[];
  dialogTitle?: string;
  buttonLabel?: string;
}

export const PathPicker = forwardRef<HTMLInputElement, PathPickerProps>(function PathPicker(
  {
    mode = "file",
    filters,
    dialogTitle,
    buttonLabel,
    disabled,
    onChange,
    ...textFieldProps
  },
  forwardedRef,
) {
  useLanguage();
  const inputRef = useRef<HTMLInputElement>(null);
  const [picking, setPicking] = useState(false);

  useImperativeHandle(forwardedRef, () => inputRef.current as HTMLInputElement, [forwardedRef]);

  const fieldIcon = mode === "folder" ? "FolderSolid" : "File";
  const resolvedDialogTitle =
    dialogTitle ?? (mode === "folder" ? m.pickFolderTitle() : m.pickFileTitle());

  async function handlePick() {
    if (disabled || picking) return;

    setPicking(true);
    try {
      const paths = await DialogService.PickPaths({
        mode,
        multiple: false,
        title: resolvedDialogTitle,
        filters: mode === "file" ? filters : undefined,
      });
      const picked = paths?.[0];
      if (picked) {
        onChange(picked);
        inputRef.current?.focus();
      }
    } catch {
      // Dialog cancelled or unavailable: keep the current value.
    } finally {
      setPicking(false);
    }
  }

  return (
    <TextField
      {...textFieldProps}
      ref={inputRef}
      icon={fieldIcon}
      disabled={disabled}
      onChange={onChange}
      action={
        <button
          type="button"
          className={styles.button}
          onClick={handlePick}
          disabled={disabled || picking}
        >
          <Icon name="FolderSolid" className={styles.buttonIcon} />
          <span>{buttonLabel ?? m.browse()}</span>
        </button>
      }
    />
  );
});
