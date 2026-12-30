// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useState } from "react";
import { StatusService, type Status } from "../bindings/github.com/f0d0r/margaret-desktop/services";
import { m } from "./paraglide/messages";
import { useLanguage } from "./i18n/useLanguage";
import Panel from "./components/panel";
import { TitleBar } from "./components/title-bar";
import styles from "./App.module.css";

type State =
  | { kind: "loading" }
  | { kind: "ready"; status: Status }
  | { kind: "error"; message: string };

function App() {
  useLanguage();
  const [state, setState] = useState<State>({ kind: "loading" });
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
                  <code>{state.status.dbPath}</code>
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

export default App;
