import { useEffect, useState } from "react";
import { StatusService, type Status } from "../bindings/github.com/f0d0r/margaret-desktop/services";
import { m } from "./paraglide/messages";
import { useLanguage } from "./i18n/useLanguage";
import Panel from "./components/panel";
import { TitleBar } from "./components/title-bar";
import styles from "./App.module.css";

type StatusState =
  | { kind: "loading" }
  | { kind: "ready"; status: Status }
  | { kind: "error"; message: string };

type StartupState = { kind: "ready" } | { kind: "welcome"; errorCode?: string };

function parseStartupState(): StartupState {
  const params = new URLSearchParams(window.location.search);
  const state = params.get("state");
  if (state === "ready") {
    return { kind: "ready" };
  }
  if (state === "error") {
    return { kind: "welcome", errorCode: params.get("code") ?? "unknown" };
  }
  return { kind: "welcome" };
}

function startupErrorMessage(code: string): string {
  switch (code) {
    case "config_error":
      return m.startupErrorConfig();
    case "database_missing":
      return m.startupErrorDatabaseMissing();
    case "corrupt_database":
      return m.startupErrorCorruptDatabase();
    case "newer_schema":
      return m.startupErrorNewerSchema();
    case "open_failed":
      return m.startupErrorOpenFailed();
    default:
      return m.startupErrorUnknown();
  }
}

function WelcomePlaceholder({ errorCode }: { errorCode?: string }) {
  useLanguage();
  return (
    <div className={styles.app}>
      <TitleBar query="" onQueryChange={() => undefined} />
      <main className={styles.content}>
        <Panel as="section" className="card">
          <p className="eyebrow">Margaret</p>
          <h1>{m.welcomeTitle()}</h1>
          <p className="lead">{m.welcomeSubtitle()}</p>
          {errorCode && (
            <p className="state state-error" role="alert">
              {m.startupErrorTitle()} {startupErrorMessage(errorCode)}
            </p>
          )}
        </Panel>
      </main>
    </div>
  );
}

function MainView() {
  useLanguage();
  const [state, setState] = useState<StatusState>({ kind: "loading" });
  const [query, setQuery] = useState("");

  useEffect(() => {
    let cancelled = false;

    StatusService.Status()
      .then((status) => {
        if (!cancelled) {
          setState({ kind: "ready", status });
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) {
          setState({
            kind: "error",
            message: error instanceof Error ? error.message : String(error),
          });
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <div className={styles.app}>
      <TitleBar query={query} onQueryChange={setQuery} />

      <main className={styles.content}>
        <Panel as="section" className="card">
          <p className="eyebrow">{m.starterEyebrow()}</p>
          <h1>Margaret</h1>
          <p className="lead">{m.starterLead()}</p>

          {state.kind === "loading" && <p className="state">{m.checkingServices()}</p>}

          {state.kind === "error" && (
            <p className="state state-error" role="alert">
              {state.message}
            </p>
          )}

          {state.kind === "ready" && (
            <dl className="status">
              <div className="row">
                <dt>{m.statusWailsReact()}</dt>
                <dd>
                  <span className="ok">{m.statusOk()}</span>
                </dd>
              </div>
              <div className="row">
                <dt>{m.statusSqliteDatabase()}</dt>
                <dd>
                  <span className="ok">{m.statusOk()}</span>
                </dd>
              </div>
              <div className="row">
                <dt>{m.statusSchemaMigrations()}</dt>
                <dd>
                  <span>{m.statusVersion({ version: state.status.schemaVersion })}</span>
                  <span className="ok">{m.statusOk()}</span>
                </dd>
              </div>
              <div className="row">
                <dt>{m.statusDatabaseInitialized()}</dt>
                <dd>
                  <code>{state.status.initializedAt}</code>
                </dd>
              </div>
            </dl>
          )}
        </Panel>
      </main>
    </div>
  );
}

function App() {
  const [startup] = useState<StartupState>(parseStartupState);

  if (startup.kind === "welcome") {
    return <WelcomePlaceholder errorCode={startup.errorCode} />;
  }
  return <MainView />;
}

export default App;
