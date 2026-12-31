import { useEffect, useRef, useState, type FormEvent } from "react";
import {
  ConfigService,
  LibraryService,
} from "../../../bindings/github.com/f0d0r/margaret-desktop/services";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import { Icon } from "../../components/icon";
import { LanguageSwitcher } from "../../components/language-switcher";
import Panel from "../../components/panel";
import { PathPicker } from "../../components/path-picker";
import styles from "./WelcomeScreen.module.css";

interface WelcomeScreenProps {
  errorCode?: string;
  onLibraryOpened?: () => void;
}

type FieldErrorCode =
  | "openLibraryNotDirectory"
  | "openLibraryNotWritable"
  | "openLibraryCorrupt"
  | "openLibraryNewerSchema"
  | "openLibraryFailed";

type WarningKind = "Config" | "DatabaseMissing" | "Corrupt" | "NewerSchema" | "OpenFailed";

const WARNING_KINDS: Record<string, WarningKind> = {
  config_error: "Config",
  database_missing: "DatabaseMissing",
  corrupt_database: "Corrupt",
  newer_schema: "NewerSchema",
  open_failed: "OpenFailed",
};

function errorMessageOf(error: unknown): string {
  if (error instanceof Error) return error.message;
  if (typeof error === "string") return error;
  if (error && typeof error === "object" && "message" in error) {
    const message = (error as { message?: unknown }).message;
    if (typeof message === "string") return message;
  }
  return String(error);
}

function classifyOpenError(error: unknown): FieldErrorCode {
  const message = errorMessageOf(error).toLowerCase();
  if (message.includes("is not a directory")) {
    return "openLibraryNotDirectory";
  }
  if (message.includes("not writable")) {
    return "openLibraryNotWritable";
  }
  if (
    message.includes("corrupt") ||
    message.includes("not a sqlite database") ||
    message.includes("not a database") ||
    message.includes("malformed")
  ) {
    return "openLibraryCorrupt";
  }
  if (message.includes("newer than this version")) {
    return "openLibraryNewerSchema";
  }
  return "openLibraryFailed";
}

function fieldErrorMessage(code: FieldErrorCode): string {
  switch (code) {
    case "openLibraryNotDirectory":
      return m.openLibraryNotDirectory();
    case "openLibraryNotWritable":
      return m.openLibraryNotWritable();
    case "openLibraryCorrupt":
      return m.openLibraryCorrupt();
    case "openLibraryNewerSchema":
      return m.openLibraryNewerSchema();
    case "openLibraryFailed":
      return m.openLibraryFailed();
  }
}

function warningCopy(code: string): { title: string; hint: string } {
  const kind = WARNING_KINDS[code] ?? "OpenFailed";
  switch (kind) {
    case "Config":
      return { title: m.warningConfigTitle(), hint: m.warningConfigHint() };
    case "DatabaseMissing":
      return {
        title: m.warningDatabaseMissingTitle(),
        hint: m.warningDatabaseMissingHint(),
      };
    case "Corrupt":
      return { title: m.warningCorruptTitle(), hint: m.warningCorruptHint() };
    case "NewerSchema":
      return { title: m.warningNewerSchemaTitle(), hint: m.warningNewerSchemaHint() };
    case "OpenFailed":
      return { title: m.warningOpenFailedTitle(), hint: m.warningOpenFailedHint() };
  }
}

function FolderArt() {
  return (
    <svg
      className={styles.folderSvg}
      viewBox="0 0 180 156"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      <defs>
        <linearGradient id="welcome-f-back" x1="18" y1="30" x2="150" y2="128" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#8766df" />
          <stop offset="100%" stopColor="#5337a6" />
        </linearGradient>
        <linearGradient id="welcome-f-front" x1="20" y1="54" x2="156" y2="146" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="#b292ff" />
          <stop offset="32%" stopColor="#8c67ee" />
          <stop offset="100%" stopColor="#6945d4" />
        </linearGradient>
        <linearGradient id="welcome-f-sheen" x1="24" y1="50" x2="158" y2="90" gradientUnits="userSpaceOnUse">
          <stop offset="0%" stopColor="rgba(255,255,255,0.42)" />
          <stop offset="55%" stopColor="rgba(255,255,255,0.08)" />
          <stop offset="100%" stopColor="rgba(255,255,255,0)" />
        </linearGradient>
        <linearGradient id="welcome-b-violet-1" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#b69df8" />
          <stop offset="100%" stopColor="#6e4ec4" />
        </linearGradient>
        <linearGradient id="welcome-b-cream" x1="0" y1="0" x2="1" y2="0">
          <stop offset="0%" stopColor="#c9bfd8" />
          <stop offset="28%" stopColor="#f2ecdf" />
          <stop offset="76%" stopColor="#ddd3c0" />
          <stop offset="100%" stopColor="#8c7ea6" />
        </linearGradient>
        <linearGradient id="welcome-b-deep" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0%" stopColor="#886be2" />
          <stop offset="100%" stopColor="#4e3599" />
        </linearGradient>
        <filter id="welcome-f-drop" x="-16%" y="-14%" width="132%" height="140%">
          <feDropShadow dx="0" dy="10" stdDeviation="8" floodColor="#14082b" floodOpacity="0.48" />
        </filter>
        <filter id="welcome-b-shadow" x="-20%" y="-10%" width="140%" height="130%">
          <feDropShadow dx="0" dy="3" stdDeviation="3" floodColor="#221044" floodOpacity="0.35" />
        </filter>
      </defs>

      <ellipse cx="90" cy="144" rx="64" ry="8" fill="rgba(18, 9, 36, 0.42)" />

      <g filter="url(#welcome-f-drop)">
        <path
          d="M18 43C18 35.8203 23.8203 30 31 30H63.5C68.2 30 72.5 32.5 74.8 36.6L78.4 43H149C156.18 43 162 48.8203 162 56V122C162 129.18 156.18 135 149 135H31C23.8203 135 18 129.18 18 122V43Z"
          fill="url(#welcome-f-back)"
        />
        <path
          d="M18 43C18 35.8203 23.8203 30 31 30H63.5C68.2 30 72.5 32.5 74.8 36.6L78.4 43H149C156.18 43 162 48.8203 162 56"
          stroke="rgba(255,255,255,0.34)"
          strokeWidth="1.2"
          fill="none"
        />
      </g>

      <g filter="url(#welcome-b-shadow)">
        <g transform="translate(46 28) rotate(-8)">
          <rect x="0" y="0" width="22" height="58" rx="3" fill="url(#welcome-b-violet-1)" />
          <rect x="3" y="0" width="16" height="4" rx="1" fill="#f1e4b8" opacity="0.72" />
          <rect
            x="5"
            y="10"
            width="12"
            height="16"
            rx="1.5"
            fill="rgba(255,235,175,0.35)"
            stroke="rgba(255,235,175,0.65)"
            strokeWidth="0.9"
          />
        </g>

        <g transform="translate(65 14) rotate(-13)">
          <rect x="0" y="0" width="23" height="68" rx="3.2" fill="#7758d1" />
          <rect x="5" y="1.5" width="13.5" height="65" rx="1.8" fill="url(#welcome-b-cream)" />
          <line x1="7.5" y1="12" x2="16" y2="12" stroke="#9e87b8" strokeWidth="1.4" strokeLinecap="round" />
          <line x1="7.5" y1="17" x2="16" y2="17" stroke="#b59fd0" strokeWidth="1.1" strokeLinecap="round" />
          <rect x="8.5" y="25" width="6.5" height="12" rx="1" fill="#c7b5dd" opacity="0.7" />
        </g>

        <g transform="translate(106 16) rotate(9)">
          <rect x="0" y="0" width="22" height="66" rx="3" fill="url(#welcome-b-deep)" />
          <rect x="3" y="1.5" width="16" height="5" rx="1.2" fill="#a98cf7" opacity="0.75" />
          <line x1="5" y1="16" x2="17" y2="16" stroke="#f7d779" strokeWidth="1.4" strokeLinecap="round" />
          <line
            x1="6"
            y1="21"
            x2="16"
            y2="21"
            stroke="#f7d779"
            strokeWidth="1"
            strokeLinecap="round"
            opacity="0.8"
          />
          <circle cx="11" cy="33" r="3" fill="rgba(255,232,160,0.45)" />
        </g>

        <g transform="translate(128 24) rotate(14)">
          <rect x="0" y="0" width="20" height="58" rx="3" fill="url(#welcome-b-violet-1)" />
          <rect x="2.5" y="1.5" width="15" height="3.5" rx="1" fill="#ebe3ff" opacity="0.75" />
          <rect
            x="5"
            y="14"
            width="10"
            height="14"
            rx="1.5"
            fill="rgba(247,215,121,0.28)"
            stroke="rgba(247,215,121,0.62)"
            strokeWidth="0.9"
          />
        </g>

        <g transform="translate(88 26) rotate(2)">
          <rect x="0" y="0" width="16" height="50" rx="2.5" fill="#9a7bf0" />
          <line x1="3" y1="12" x2="13" y2="12" stroke="#ffe599" strokeWidth="1.2" strokeLinecap="round" />
        </g>
      </g>

      <path
        d="M18 61C18 54.3726 23.3726 49 30 49H150C156.627 49 162 54.3726 162 61V69H18V61Z"
        fill="rgba(34, 18, 72, 0.25)"
      />
      <path
        d="M18 63C18 55.8203 23.8203 50 31 50H149C156.18 50 162 55.8203 162 63V123C162 130.732 155.732 137 148 137H32C24.268 137 18 130.732 18 123V63Z"
        fill="url(#welcome-f-front)"
      />
      <path
        d="M19 63C19 56.3726 24.3726 51 31 51H149C155.627 51 161 56.3726 161 63V80C122 92 60 88 19 72V63Z"
        fill="url(#welcome-f-sheen)"
      />
      <path
        d="M18.6 63C18.6 56.1517 24.1517 50.6 31 50.6H149C155.848 50.6 161.4 56.1517 161.4 63V123C161.4 130.401 155.401 136.4 148 136.4H32C24.5986 136.4 18.6 130.401 18.6 123V63Z"
        stroke="rgba(255,255,255,0.28)"
        strokeWidth="1.2"
        fill="none"
      />
      <image
        href="/assets/flower.png"
        x="58"
        y="63"
        width="64"
        height="64"
        filter="url(#welcome-b-shadow)"
      />
    </svg>
  );
}

export default function WelcomeScreen({ errorCode, onLibraryOpened }: WelcomeScreenProps) {
  const { locale } = useLanguage();
  const isError = Boolean(errorCode);
  const [path, setPath] = useState("");
  const [pathLoaded, setPathLoaded] = useState(false);
  const [opening, setOpening] = useState(false);
  const [fieldError, setFieldError] = useState<FieldErrorCode | null>(null);
  const inputRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    inputRef.current?.focus();
  }, []);

  useEffect(() => {
    let cancelled = false;

    async function loadInitialPath() {
      let initial = "";
      try {
        const config = await ConfigService.GetConfig();
        initial = config.libraryPath ?? "";
      } catch {
        // Unreadable config: fall back to the suggested path.
      }
      if (!initial) {
        try {
          initial = await ConfigService.DefaultLibraryPath();
        } catch {
          // Preview or backend unavailable: leave the input empty.
        }
      }
      if (cancelled) return;
      if (initial) {
        setPath((current) => current || initial);
      }
      setPathLoaded(true);
    }

    void loadInitialPath();
    return () => {
      cancelled = true;
    };
  }, []);

  useEffect(() => {
    const previousTitle = document.title;
    document.title = isError ? m.errorPageTitle() : m.welcomePageTitle();
    return () => {
      document.title = previousTitle;
    };
  }, [isError, locale]);

  const warning = errorCode ? warningCopy(errorCode) : null;
  const isEmpty = path.trim() === "";
  const requiredError = pathLoaded && isEmpty ? m.pathRequired() : undefined;
  const errorText = fieldError ? fieldErrorMessage(fieldError) : null;
  const pickerError = requiredError ?? errorText ?? undefined;

  function handlePathChange(value: string) {
    setPath(value);
    if (fieldError) {
      setFieldError(null);
    }
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (opening) return;

    const value = path.trim();
    if (!value) {
      inputRef.current?.focus();
      return;
    }

    setFieldError(null);
    setOpening(true);
    try {
      await LibraryService.OpenLibrary(value);
      onLibraryOpened?.();
    } catch (error) {
      setFieldError(classifyOpenError(error));
      inputRef.current?.focus();
    } finally {
      setOpening(false);
    }
  }

  return (
    <div className={styles.stage}>
      <div className={styles.sceneFrame}>
        <img
          className={`${styles.layer} ${styles.bg}`}
          src="/assets/welcome-bg.png"
          alt=""
          aria-hidden="true"
          decoding="sync"
        />
        <div className={styles.vignette} aria-hidden="true" />

        <div className={styles.cardSlot}>
          <Panel as="main" className={styles.card} aria-labelledby="welcome-title">
            <div className={styles.cardCrest} aria-hidden="true">
              <span className={`${styles.crestLine} ${styles.crestLineLeft}`} />
              <span className={styles.crestFlowerWrap}>
                <img className={styles.crestFlower} src="/assets/flower.png" alt="" />
              </span>
              <span className={`${styles.crestLine} ${styles.crestLineRight}`} />
            </div>

            <form className={styles.form} onSubmit={handleSubmit} noValidate>
              <header className={styles.header}>
                <h1 id="welcome-title" className={styles.title}>
                  {isError ? m.errorTitle() : m.welcomeTitle()}
                </h1>
                <p className={styles.subtitle}>
                  {isError ? m.errorSubtitle() : m.welcomeSubtitle()}
                </p>
              </header>

              {warning && (
                <div className={styles.warning} role="alert">
                  <Icon name="Warning" className={styles.warningIcon} />
                  <div className={styles.warningText}>
                    <p className={styles.warningTitle}>{warning.title}</p>
                    <p className={styles.warningHint}>{warning.hint}</p>
                  </div>
                </div>
              )}

              <Panel as="section" className={styles.folderCard} aria-labelledby="folder-card-title">
                <div className={styles.folderArt} aria-hidden="true">
                  <FolderArt />
                </div>

                <div className={styles.folderContent}>
                  <h2 id="folder-card-title" className={styles.folderTitle}>
                    {isError ? m.errorFolderTitle() : m.libraryFolderTitle()}
                  </h2>
                  <p className={styles.folderDesc}>
                    {isError ? (
                      m.errorFolderDesc()
                    ) : (
                      <>
                        {m.libraryFolderDesc1()}
                        <br />
                        {m.libraryFolderDesc2()}
                      </>
                    )}
                  </p>

                  <PathPicker
                    ref={inputRef}
                    id="library-path"
                    mode="folder"
                    className={styles.pathField}
                    value={path}
                    onChange={handlePathChange}
                    placeholder={m.pathPlaceholder()}
                    autoComplete="off"
                    spellCheck={false}
                    aria-label={m.pathAria()}
                    error={pickerError}
                    reserveErrorSpace
                    disabled={opening}
                  />
                </div>
              </Panel>

              <footer className={styles.actions}>
                <button
                  type="submit"
                  className={`${styles.btn} ${styles.btnPrimary}`}
                  disabled={opening || !pathLoaded || isEmpty}
                  aria-busy={opening || undefined}
                >
                  <Icon name="ArrowRight" className={styles.btnIcon} />
                  <span>{opening ? m.openingLibrary() : m.continueAction()}</span>
                </button>
              </footer>
            </form>
          </Panel>
        </div>

        <img
          className={`${styles.layer} ${styles.skirtFg}`}
          src="/assets/welcome-skirt-fg.png"
          alt=""
          aria-hidden="true"
          decoding="sync"
        />
      </div>

      <header className={styles.brand}>
        <img className={styles.logo} src="/assets/margaret-logo.svg" alt="Margaret" />
      </header>

      <div className={styles.languageSlot}>
        <LanguageSwitcher />
      </div>
    </div>
  );
}
