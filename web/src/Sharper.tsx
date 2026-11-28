// Sharper answers in the web UI (sb-ask(3), Finding the right passages and Test questions;
// SB-6301 to SB-6306): a steward keeps or discards the space's drafted test questions, and
// an answer names the quoted phrases no source the asker can open says.
import { useState } from "react";
import { decideTestQuestion, testQuestions } from "./api";
import type { Fetch, TestQuestion } from "./api";
import { t, tn } from "./i18n";

export function TestQuestions({ space, fetcher }: { space: string; fetcher?: Fetch }) {
  const [list, setList] = useState<TestQuestion[]>();
  const [error, setError] = useState("");
  const load = () =>
    void testQuestions(space, fetcher).then(
      (l) => {
        setList(l);
        setError("");
      },
      () => setError(t("That didn't work. Try again.")),
    );
  const decide = (id: string, keep: boolean) =>
    void decideTestQuestion(space, id, keep, fetcher).then(
      () => setList((l) => (l ?? []).map((q) => (q.id === id ? { ...q, pending: false } : q)).filter((q) => keep || q.id !== id)),
      () => setError(t("That didn't work. Try again.")),
    );
  if (!list)
    return (
      <>
        <button type="button" onClick={load}>
          {t("Show test questions")}
        </button>
        {error && <p role="alert">{error}</p>}
      </>
    );
  const pending = list.filter((q) => q.pending);
  return (
    <section aria-label={t("Test questions")}>
      <h3>{t("Test questions")}</h3>
      <p className="meta">
        {tn(pending.length, "{n} drafted question waits for you", "{n} drafted questions wait for you")} ·{" "}
        {tn(list.length - pending.length, "{n} kept", "{n} kept")}
      </p>
      <ul className="saved-list">
        {list.map((q) => (
          <li key={q.id}>
            {q.question} <span className="meta">· {q.expect}</span>
            {q.pending ? (
              <>
                {" "}
                <button type="button" onClick={() => decide(q.id, true)}>
                  {t("Keep")}
                </button>{" "}
                <button type="button" onClick={() => decide(q.id, false)}>
                  {t("Discard")}
                </button>
              </>
            ) : (
              <span className="meta"> · {t("kept")}</span>
            )}
          </li>
        ))}
      </ul>
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

export function NotFound({ phrases }: { phrases?: string[] }) {
  if (!phrases || phrases.length === 0) return null;
  return (
    <p className="notice" role="status">
      {t("No source you can open says: {phrases}", { phrases: phrases.map((p) => `“${p}”`).join(", ") })}
    </p>
  );
}
