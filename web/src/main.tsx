import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { App } from "./App";
import { SharedConversation } from "./Conversations";
import { ApproverView } from "./Approver";
import { AdminConsole } from "./Admin";
import { StewardView } from "./Steward";
import { StatusPage } from "./Status";
import { Localised, applyTheme, initialTheme } from "./Language";
import { initialLang, setLang } from "./i18n";
import "./styles.css";

const root = document.getElementById("root");
const params = new URLSearchParams(window.location.search);
const action = params.get("action");
const admin = params.has("admin");
const steward = params.get("steward");
// A share link, /q/sh_… (sb-api(3), Links for people): the app opens on the shared question.
const share = /^\/q\/(sh_[0-9a-f]{32})$/.exec(window.location.pathname)?.[1];
// A shared conversation, /c/sh_… (SB-5804): each answer checked as the reader.
const sharedConversation = /^\/c\/(sh_[0-9a-f]{32})$/.exec(window.location.pathname)?.[1];
setLang(initialLang());
applyTheme(initialTheme()); // the person's light or dark, before the first paint of the app
// On your phone (SB-6405): the service worker keeps only the app's own files.
if ("serviceWorker" in navigator && window.location.protocol === "https:") {
  void navigator.serviceWorker.register("/sw.js").catch(() => undefined);
}
// Is it me or the system? (SB-9605): /status, for anyone signed in.
const status = window.location.pathname === "/status";
const shared = params.get("share_url") ?? params.get("share_text") ?? undefined; // the share target
if (root) {
  createRoot(root).render(
    <StrictMode>
      <Localised
        render={() =>
          status ? <StatusPage /> : sharedConversation ? <SharedConversation id={sharedConversation} /> : action ? <ApproverView id={action} /> : admin ? <AdminConsole /> : steward && steward !== "me" ? <StewardView space={steward} /> : <App share={share} tab={steward === "me" ? "questions" : (params.get("tab") ?? undefined)} q={params.get("q") ?? undefined} space={params.get("space") ?? undefined} pause={params.get("pause") ?? undefined} sharedLink={shared} plan={params.get("plan") ?? undefined} />
        }
      />
    </StrictMode>,
  );
}
