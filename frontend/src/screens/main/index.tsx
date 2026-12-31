import { useState } from "react";
import { m } from "../../paraglide/messages";
import { useLanguage } from "../../i18n/useLanguage";
import Panel from "../../components/panel";
import { TitleBar } from "../../components/title-bar";
import styles from "./MainScreen.module.css";

export default function MainScreen() {
  useLanguage();
  const [query, setQuery] = useState("");

  return (
    <div className={styles.app}>
      <TitleBar query={query} onQueryChange={setQuery} />

      <main className={styles.content}>
        <Panel as="section" className="card">
          <p className="eyebrow">{m.starterEyebrow()}</p>
          <h1>Margaret</h1>
          <p className="lead">{m.starterLead()}</p>
        </Panel>
      </main>
    </div>
  );
}
