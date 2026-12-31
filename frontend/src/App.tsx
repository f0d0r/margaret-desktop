import { useState } from "react";
import MainScreen from "./screens/main";
import WelcomeScreen from "./screens/welcome";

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

function App() {
  const [startup, setStartup] = useState<StartupState>(parseStartupState);

  if (startup.kind === "ready") {
    return <MainScreen />;
  }
  return (
    <WelcomeScreen
      errorCode={startup.errorCode}
      onLibraryOpened={() => {
        window.history.replaceState(null, "", "?state=ready");
        setStartup({ kind: "ready" });
      }}
    />
  );
}

export default App;
