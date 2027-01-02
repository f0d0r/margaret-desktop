import { useId, useState } from "react";
import type { FormEvent } from "react";
import { ShelfService } from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import type { Shelf, ShelfDetails, ShelfRule } from "../../../bindings/github.com/f0d0r/margaret-desktop/internal/shelf/models";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Button } from "../Button";
import ComboBox from "../ComboBox";
import Dialog from "../Dialog";
import DialogBody from "../Dialog/DialogBody";
import DialogFooter from "../Dialog/DialogFooter";
import DialogHeader from "../Dialog/DialogHeader";
import ErrorMessage from "../ErrorMessage";
import { Icon } from "../Icon";
import { TextField } from "../TextField";
import styles from "./ShelfFormDialog.module.css";

type ShelfKind = "manual" | "smart";

interface RuleOption {
  value: string;
  label: string;
}

interface RuleOperator {
  id: string;
  label: string;
}

interface RuleFieldDef {
  id: string;
  label: string;
  operators: RuleOperator[];
  valueType: "text" | "select";
  options?: RuleOption[];
  defaultValue?: string;
}

interface ShelfFormDialogProps {
  existingShelves: Shelf[];
  shelf?: ShelfDetails | null;
  onClose: () => void;
  onSaved: (shelf: Shelf) => void;
}

function errorMessageOf(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message;
    if (typeof message === "string") return message;
  }
  return String(error);
}

export default function ShelfFormDialog({
  existingShelves,
  shelf = null,
  onClose,
  onSaved,
}: ShelfFormDialogProps) {
  useLanguage();
  const isEdit = Boolean(shelf);
  const titleId = useId();
  const nameId = useId();
  const kindId = useId();

  const [name, setName] = useState(shelf?.name ?? "");
  const [kind, setKind] = useState<ShelfKind>(shelf?.kind === "smart" ? "smart" : "manual");
  const [nameTouched, setNameTouched] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [serverNameError, setServerNameError] = useState<string | null>(null);
  const [ruleError, setRuleError] = useState<string | null>(null);
  const [formError, setFormError] = useState<string | null>(null);

  const fieldDefs: RuleFieldDef[] = [
    {
      id: "status",
      label: m.shelfFieldStatus(),
      operators: [
        { id: "is", label: m.shelfOpIs() },
        { id: "is-not", label: m.shelfOpIsNot() },
      ],
      valueType: "select",
      options: [
        { value: "not-started", label: m.shelfStatusNotStarted() },
        { value: "in-progress", label: m.shelfStatusInProgress() },
        { value: "finished", label: m.shelfStatusFinished() },
      ],
      defaultValue: "in-progress",
    },
    {
      id: "author",
      label: m.shelfFieldAuthor(),
      operators: [
        { id: "is", label: m.shelfOpIs() },
        { id: "is-not", label: m.shelfOpIsNot() },
        { id: "contains", label: m.shelfOpContains() },
      ],
      valueType: "text",
    },
    {
      id: "series",
      label: m.shelfFieldSeries(),
      operators: [
        { id: "is", label: m.shelfOpIs() },
        { id: "is-not", label: m.shelfOpIsNot() },
        { id: "contains", label: m.shelfOpContains() },
      ],
      valueType: "text",
    },
    {
      id: "format",
      label: m.shelfFieldFormat(),
      operators: [
        { id: "is", label: m.shelfOpIs() },
        { id: "is-not", label: m.shelfOpIsNot() },
      ],
      valueType: "text",
    },
    {
      id: "language",
      label: m.shelfFieldLanguage(),
      operators: [
        { id: "is", label: m.shelfOpIs() },
        { id: "is-not", label: m.shelfOpIsNot() },
      ],
      valueType: "text",
    },
    {
      id: "rating",
      label: m.shelfFieldRating(),
      operators: [{ id: "at-least", label: m.shelfOpAtLeast() }],
      valueType: "select",
      options: [
        { value: "3.5", label: m.shelfRating35() },
        { value: "4", label: m.shelfRating40() },
        { value: "4.5", label: m.shelfRating45() },
      ],
      defaultValue: "4",
    },
    {
      id: "added",
      label: m.shelfFieldAdded(),
      operators: [
        { id: "within", label: m.shelfOpWithin() },
        { id: "over", label: m.shelfOpOver() },
      ],
      valueType: "select",
      options: [
        { value: "7", label: m.shelfAdded7() },
        { value: "30", label: m.shelfAdded30() },
        { value: "90", label: m.shelfAdded90() },
        { value: "365", label: m.shelfAdded365() },
      ],
      defaultValue: "30",
    },
    {
      id: "title",
      label: m.shelfFieldTitle(),
      operators: [{ id: "contains", label: m.shelfOpContains() }],
      valueType: "text",
    },
  ];

  function getFieldDef(fieldId: string): RuleFieldDef {
    return fieldDefs.find((def) => def.id === fieldId) ?? fieldDefs[0];
  }

  function defaultRuleFor(def: RuleFieldDef): ShelfRule {
    return {
      field: def.id,
      operator: def.operators[0].id,
      value:
        def.valueType === "select"
          ? def.defaultValue ?? def.options?.[0]?.value ?? ""
          : "",
    };
  }

  const [rules, setRules] = useState<ShelfRule[]>(() => {
    if (shelf?.kind === "smart" && shelf.rules && shelf.rules.length > 0) {
      return shelf.rules.map((rule) => ({ ...rule }));
    }
    return [
      {
        field: "status",
        operator: "is",
        value: "in-progress",
      },
    ];
  });

  const trimmedName = name.trim();
  const duplicate = existingShelves.some(
    (existing) =>
      existing.id !== shelf?.id &&
      existing.name.trim().toLowerCase() === trimmedName.toLowerCase(),
  );
  const localNameError = !trimmedName
    ? nameTouched
      ? m.shelfNameRequired()
      : null
    : duplicate
      ? m.shelfNameDuplicate()
      : null;
  const nameError = serverNameError ?? localNameError;
  const nameValid = trimmedName.length > 0 && !duplicate && !serverNameError;

  const isSmart = kind === "smart";
  const rulesValid =
    !isSmart || (rules.length > 0 && rules.every((rule) => rule.value.trim().length > 0));
  const rulesError =
    ruleError ?? (isSmart && rules.length === 0 ? m.shelfRulesRequired() : null);
  const canSubmit = nameValid && rulesValid && !submitting;

  function handleNameChange(value: string) {
    setName(value);
    setServerNameError(null);
    setFormError(null);
  }

  function handleKindChange(nextKind: ShelfKind) {
    setKind(nextKind);
    setRuleError(null);
    setFormError(null);
  }

  function updateRule(index: number, nextRule: ShelfRule) {
    setRules((prev) => prev.map((rule, i) => (i === index ? nextRule : rule)));
    setRuleError(null);
    setFormError(null);
  }

  function handleRuleFieldChange(index: number, fieldId: string) {
    updateRule(index, defaultRuleFor(getFieldDef(fieldId)));
  }

  function handleRuleOperatorChange(index: number, operator: string) {
    const current = rules[index];
    if (!current) return;
    updateRule(index, { ...current, operator });
  }

  function handleRuleValueChange(index: number, value: string) {
    const current = rules[index];
    if (!current) return;
    updateRule(index, { ...current, value });
  }

  function addRule() {
    setRules((prev) => [...prev, defaultRuleFor(getFieldDef("format"))]);
    setRuleError(null);
    setFormError(null);
  }

  function removeRule(index: number) {
    setRules((prev) => prev.filter((_, i) => i !== index));
    setRuleError(null);
    setFormError(null);
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setNameTouched(true);
    if (!canSubmit) return;

    setSubmitting(true);
    setServerNameError(null);
    setRuleError(null);
    setFormError(null);

    try {
      const payloadRules = isSmart
        ? rules.map((rule) => ({ ...rule, value: rule.value.trim() }))
        : [];
      const saved = shelf
        ? await ShelfService.UpdateShelf({
            id: shelf.id,
            name: trimmedName,
            rules: payloadRules,
          })
        : await ShelfService.CreateShelf({
            name: trimmedName,
            kind,
            rules: payloadRules,
          });
      onSaved(saved);
    } catch (error) {
      const message = errorMessageOf(error).toLowerCase();
      if (message.includes("already exists")) {
        setServerNameError(m.shelfNameDuplicate());
      } else if (message.includes("name is required")) {
        setServerNameError(m.shelfNameRequired());
      } else if (message.includes("name is too long")) {
        setServerNameError(m.shelfNameTooLong());
      } else if (message.includes("built-in")) {
        setFormError(m.shelfBuiltInError());
      } else if (message.includes("requires at least one rule")) {
        setRuleError(m.shelfRulesRequired());
      } else if (message.includes("rule")) {
        setRuleError(m.shelfRuleInvalid());
      } else {
        setFormError(isEdit ? m.shelfUpdateError() : m.shelfCreateError());
      }
    } finally {
      setSubmitting(false);
    }
  }

  return (
    <Dialog open onClose={onClose} labelledBy={titleId} onSubmit={handleSubmit}>
      <DialogHeader
        titleId={titleId}
        title={isEdit ? m.shelfEditTitle() : m.shelfNewTitle()}
        onClose={onClose}
        closeLabel={m.close()}
      />

      <DialogBody>
        <div className={styles.field}>
          <label className={styles.label} htmlFor={nameId}>
            {m.shelfNameLabel()}
          </label>
          <TextField
            id={nameId}
            value={name}
            onChange={handleNameChange}
            placeholder={m.shelfNamePlaceholder()}
            autoComplete="off"
            maxLength={60}
            autoFocus
            aria-required="true"
            onBlur={() => setNameTouched(true)}
            invalid={Boolean(nameError)}
            error={nameError ?? undefined}
          />
        </div>

        <div className={styles.field}>
          <span id={kindId} className={styles.label}>
            {m.shelfTypeLabel()}
          </span>
          <div className={styles.typeOptions} role="radiogroup" aria-labelledby={kindId}>
            <label
              className={`${styles.typeOption} ${
                kind === "manual" ? styles.typeOptionSelected : ""
              } ${isEdit ? styles.typeOptionDisabled : ""}`}
            >
              <input
                type="radio"
                name={kindId}
                value="manual"
                checked={kind === "manual"}
                disabled={isEdit}
                onChange={() => handleKindChange("manual")}
                className={styles.typeRadio}
              />
              <Icon name="Folder" size={16} className={styles.typeIcon} />
              <span>{m.shelfTypeManual()}</span>
            </label>
            <label
              className={`${styles.typeOption} ${
                kind === "smart" ? styles.typeOptionSelected : ""
              } ${isEdit ? styles.typeOptionDisabled : ""}`}
            >
              <input
                type="radio"
                name={kindId}
                value="smart"
                checked={kind === "smart"}
                disabled={isEdit}
                onChange={() => handleKindChange("smart")}
                className={styles.typeRadio}
              />
              <Icon name="Filter" size={16} className={styles.typeIcon} />
              <span>{m.shelfTypeSmart()}</span>
            </label>
          </div>
          <p className={styles.help}>
            {isEdit
              ? m.shelfTypeLockedHelp()
              : isSmart
                ? m.shelfTypeSmartHelp()
                : m.shelfTypeManualHelp()}
          </p>
        </div>

        {isSmart && (
          <div className={styles.rules}>
            <div className={styles.rulesHeader}>
              <span className={styles.label}>{m.shelfRulesTitle()}</span>
              {rules.length > 1 && (
                <span className={styles.rulesJoiner}>{m.shelfRulesJoiner()}</span>
              )}
            </div>

            <div className={styles.rulesList}>
              {rules.map((rule, index) => {
                const def = getFieldDef(rule.field);
                return (
                  <div key={index} className={styles.ruleRow}>
                    <ComboBox
                      size="sm"
                      aria-label={m.shelfRuleFieldLabel()}
                      value={rule.field}
                      onChange={(value) => handleRuleFieldChange(index, value)}
                      options={fieldDefs.map((field) => ({
                        value: field.id,
                        label: field.label,
                      }))}
                    />

                    <ComboBox
                      size="sm"
                      aria-label={m.shelfRuleOperatorLabel()}
                      value={rule.operator}
                      onChange={(value) => handleRuleOperatorChange(index, value)}
                      options={def.operators.map((operator) => ({
                        value: operator.id,
                        label: operator.label,
                      }))}
                    />

                    {def.valueType === "select" ? (
                      <ComboBox
                        size="sm"
                        aria-label={m.shelfRuleValueLabel()}
                        value={rule.value}
                        onChange={(value) => handleRuleValueChange(index, value)}
                        options={def.options ?? []}
                      />
                    ) : (
                      <TextField
                        size="sm"
                        className={styles.ruleInput}
                        aria-label={m.shelfRuleValueLabel()}
                        placeholder={m.shelfRuleValuePlaceholder()}
                        value={rule.value}
                        onChange={(value) => handleRuleValueChange(index, value)}
                      />
                    )}

                    <Button
                      icon="Close"
                      size="sm"
                      className={styles.ruleRemove}
                      aria-label={m.shelfRemoveCondition()}
                      title={m.shelfRemoveCondition()}
                      onClick={() => removeRule(index)}
                    />
                  </div>
                );
              })}
            </div>

            <Button icon="Plus" size="sm" className={styles.ghostBtn} onClick={addRule}>
              {m.shelfAddCondition()}
            </Button>

            <ErrorMessage message={rulesError ?? undefined} />
          </div>
        )}

        <ErrorMessage message={formError ?? undefined} />
      </DialogBody>

      <DialogFooter>
        <Button type="button" onClick={onClose}>
          {m.shelfCancel()}
        </Button>
        <Button type="submit" tone="primary" disabled={!canSubmit}>
          {isEdit ? m.shelfSaveChanges() : m.shelfCreate()}
        </Button>
      </DialogFooter>
    </Dialog>
  );
}
