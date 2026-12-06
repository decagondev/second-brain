import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t } from "./i18n";

// Is it me or the system? (sb-ask(3); SB-9605): the /status page says in plain words whether
// asking, search, each chat app and each of the person's sources work for everyone. It holds
// no host, version, error text or count, and only the sources of the person's own spaces.

interface Line {
  name: string;
  state: "working" | "slow" | "down" | "unknown";
  words: string;
}
interface StatusView {
  at: string;
  asking: Line;
  search: Line;
  chat?: Line[];
  sources?: Line[];
  notice?: string | { text?: string };
}

const states: Record<string, string> = {
  working: msg("Working"),
  slow: msg("Slow"),
  down: msg("Down"),
  unknown: msg("Not known yet"),
};
const marks: Record<string, string> = { working: "✓", slow: "!", down: "✗", unknown: "?" };

function Row({ line }: { line: Line }) {
  return (
    <li className={`status-${line.state}`}>
      <span aria-hidden="true">{marks[line.state] ?? "?"}</span> <strong>{line.name}</strong>: {t(states[line.state] ?? states.unknown!)}
      {line.words && <span className="meta"> {line.words}</span>}
    </li>
  );
}

export function StatusPage({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [v, setV] = useState<StatusView>();
  const [error, setError] = useState<string>();
  useEffect(() => {
    call(fetcher, "GET", "/v1/status").then(
      (x) => setV(x as unknown as StatusView),
      (e: Error) => setError(e.message),
    );
  }, [fetcher]);
  const notice = typeof v?.notice === "string" ? v.notice : v?.notice?.text;
  const all = v ? [v.asking, v.search, ...(v.chat ?? []), ...(v.sources ?? [])].filter(Boolean) : [];
  const down = all.filter((l) => l.state === "down" || l.state === "slow");
  return (
    <main>
      <h1>{t("Is it me or the system?")}</h1>
      {error && (
        <div className="error" role="alert">
          <p>{error}</p>
          <p>{t("If this page can't load either, Second Brain may be down for everyone. Tell your administrator.")}</p>
        </div>
      )}
      {v && (
        <>
          <p role="status">
            <strong>{down.length === 0 ? t("Everything works for everyone.") : t("Something is wrong for everyone, not just you.")}</strong>
          </p>
          {notice && (
            <section aria-label={t("Notice")} className="notice">
              <p>{notice}</p>
            </section>
          )}
          <section aria-label={t("Asking and search")}>
            <h2>{t("Asking and search")}</h2>
            <ul className="checklist">
              <Row line={v.asking} />
              <Row line={v.search} />
            </ul>
          </section>
          {v.chat && v.chat.length > 0 && (
            <section aria-label={t("Chat apps")}>
              <h2>{t("Chat apps")}</h2>
              <ul className="checklist">
                {v.chat.map((l) => <Row key={l.name} line={l} />)}
              </ul>
            </section>
          )}
          {v.sources && v.sources.length > 0 && (
            <section aria-label={t("Your sources")}>
              <h2>{t("Your sources")}</h2>
              <ul className="checklist">
                {v.sources.map((l) => <Row key={l.name} line={l} />)}
              </ul>
            </section>
          )}
          <p className="meta">{t("Checked {at}.", { at: new Date(v.at).toLocaleString() })}</p>
        </>
      )}
      <p>
        <a href="/">{t("Back to Second Brain")}</a>
      </p>
    </main>
  );
}
