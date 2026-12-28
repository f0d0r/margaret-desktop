// SPDX-License-Identifier: AGPL-3.0-or-later

import { useEffect, useState } from "react";
import { StatusService, type Status } from "../bindings/github.com/f0d0r/margaret-desktop";
import Panel from "./components/panel";
import { TitleBar } from "./components/title-bar";
import { WindowResizeHandles } from "./components/window-resize-handles";
import styles from "./App.module.css";

type State =
  | { kind: "loading" }
  | { kind: "ready"; status: Status }
  | { kind: "error"; message: string };

function App() {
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
      <WindowResizeHandles />
      <TitleBar query={query} onQueryChange={setQuery} />

      <main className={styles.content}>
        <Panel as="section" className="card">
          <p className="eyebrow">Desktop starter</p>
          <h1>Margaret</h1>
          <p className="lead">Wails, React and SQLite are wired up.</p>

          {state.kind === "loading" && <p className="state">Checking services…</p>}

          {state.kind === "error" && (
            <p className="state state-error" role="alert">
              {state.message}
            </p>
          )}

          {state.kind === "ready" && (
            <dl className="status">
              <div className="row">
                <dt>Wails + React</dt>
                <dd>
                  <span className="ok">OK</span>
                </dd>
              </div>
              <div className="row">
                <dt>SQLite database</dt>
                <dd>
                  <code>{state.status.dbPath}</code>
                  <span className="ok">OK</span>
                </dd>
              </div>
              <div className="row">
                <dt>Schema migrations</dt>
                <dd>
                  <span>version {state.status.schemaVersion}</span>
                  <span className="ok">OK</span>
                </dd>
              </div>
              <div className="row">
                <dt>Database initialized</dt>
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
