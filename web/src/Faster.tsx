// Faster to an answer in the web UI (sb-ask(3), Streaming and On your phone; SB-6401 to
// SB-6405): the steps and the allowed sources while the answer is written, with Stop; a
// document the question names, first; suggestions as you type; and a shared link or text.
import { useEffect, useId, useRef, useState } from "react";
import { suggest } from "./api";
import type { Fetch, SourceCard, Step, TypedSuggestion } from "./api";
import { msg, t, tn } from "./i18n";

const stepText: Record<string, string> = {
  rewriting: msg("Working out what you're following up on"),
  searching: msg("Searching"),
  checking: msg("Checking what you can open"),
  reranking: msg("Putting the best passages first"),
  writing: msg("Writing the answer"),
  checking_cites: msg("Checking every cite"),
};

// StepsView shows how far an answer has got, the sources it may use, and Stop.
export function StepsView({ steps, onStop, onAbout }: { steps: Step[]; onStop?: () => void; onAbout?: (c: SourceCard) => void }) {
  const last = [...steps].reverse().find((s) => stepText[s.step]);
  const sources = [...steps].reverse().find((s) => s.step === "sources");
  const doc = steps.find((s) => s.step === "document")?.document;
  const searching = steps.find((s) => s.step === "searching");
  return (
    <div className="steps" role="status">
      <p className="notice">
        {last ? t(stepText[last.step] ?? "") : t("Writing the answer…")}
        {last?.step === "searching" && searching?.count ? ` · ${tn(searching.count, "{n} source", "{n} sources")}` : ""}
        {onStop && (
          <>
            {" "}
            <button type="button" onClick={onStop}>
              {t("Stop")}
            </button>
          </>
        )}
      </p>
      {doc && <DocumentCard card={doc} onAbout={onAbout} />}
      {sources && sources.sources && sources.sources.length > 0 && (
        <>
          <p>{tn(sources.count ?? sources.sources.length, "{n} passage you can open, while the answer is written:", "{n} passages you can open, while the answer is written:")}</p>
          <ul className="sources">
            {sources.sources.map((c) => (
              <li key={c.cite}>
                <strong>{c.title || c.cite}</strong>
                {c.owner && <span className="meta"> · {c.owner}</span>}
                {c.lines && <span className="meta"> · {c.lines}</span>}
                {onAbout && (
                  <>
                    {" "}
                    <button type="button" className="link" onClick={() => onAbout(c)}>
                      {t("Ask about it")}
                    </button>
                  </>
                )}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

// DocumentCard is the document a question names (SB-6404).
export function DocumentCard({ card, onAbout }: { card: SourceCard; onAbout?: (c: SourceCard) => void }) {
  return (
    <div className="document-card" aria-label={t("The document you named")}>
      <p>
        <strong>{card.title || card.cite}</strong>
        {card.owner && <span className="meta"> · {t("owner {owner}", { owner: card.owner })}</span>}
        {card.reviewed && <span className="meta"> · {card.reviewed}</span>}
        {card.space && <span className="meta"> · {card.space}</span>}
        {onAbout && (
          <>
            {" "}
            <button type="button" className="link" onClick={() => onAbout(card)}>
              {t("Ask about it")}
            </button>
          </>
        )}
      </p>
    </div>
  );
}

// Typeahead offers titles the person can open, and their own matching questions, as they
// type (SB-6403). Arrow keys move, Enter picks, Escape closes.
export function Typeahead({
  question,
  space,
  recent,
  suggested,
  fetcher,
  onQuestion,
  onDocument,
  disabled,
}: {
  disabled?: boolean; // while an answer is written, nothing is suggested
  question: string;
  space?: string;
  recent: string[];
  suggested: string[];
  fetcher?: Fetch;
  onQuestion: (q: string) => void;
  onDocument: (d: TypedSuggestion) => void;
}) {
  const [docs, setDocs] = useState<TypedSuggestion[]>([]);
  const [at, setAt] = useState(-1);
  const [closed, setClosed] = useState(false);
  const id = useId();
  const typed = question.trim();
  const last = useRef("");
  useEffect(() => {
    setClosed(false);
    setAt(-1);
    if (typed.length < 3 || disabled) {
      setDocs([]);
      return;
    }
    const ctl = new AbortController();
    const timer = window.setTimeout(() => {
      last.current = typed;
      suggest(typed, fetcher, space, ctl.signal).then(
        (xs) => last.current === typed && setDocs(xs),
        () => undefined,
      );
    }, 200);
    return () => {
      window.clearTimeout(timer);
      ctl.abort();
    };
  }, [typed, space, fetcher, disabled]);
  const low = typed.toLowerCase();
  const qs = typed.length < 3 ? [] : [...recent, ...suggested].filter((q, i, all) => q.toLowerCase().includes(low) && q !== typed && all.indexOf(q) === i).slice(0, 4);
  const items: ({ kind: "q"; q: string } | { kind: "d"; d: TypedSuggestion })[] = [
    ...qs.map((q) => ({ kind: "q" as const, q })),
    ...docs.slice(0, 8 - qs.length).map((d) => ({ kind: "d" as const, d })),
  ];
  if (closed || disabled || items.length === 0) return null;
  const pick = (i: number) => {
    const x = items[i];
    if (!x) return;
    setClosed(true);
    if (x.kind === "q") onQuestion(x.q);
    else onDocument(x.d);
  };
  return (
    <div
      className="typeahead"
      onKeyDown={(e) => {
        if (e.key === "ArrowDown") {
          e.preventDefault();
          setAt((a) => Math.min(items.length - 1, a + 1));
        } else if (e.key === "ArrowUp") {
          e.preventDefault();
          setAt((a) => Math.max(0, a - 1));
        } else if (e.key === "Enter" && at >= 0) {
          e.preventDefault();
          pick(at);
        } else if (e.key === "Escape") {
          setClosed(true);
        }
      }}
    >
      <ul id={id} role="listbox" aria-label={t("Suggestions")} tabIndex={0} aria-activedescendant={at >= 0 ? `${id}-${at}` : undefined}>
        {items.map((x, i) => (
          <li key={i} id={`${id}-${i}`} role="option" aria-selected={i === at} onMouseDown={(e) => e.preventDefault()} onClick={() => pick(i)}>
            {x.kind === "q" ? x.q : t("Ask about {title}", { title: x.d.title })}
          </li>
        ))}
      </ul>
    </div>
  );
}

// ShareOffer is a link or text shared to the app from another (SB-6405): ask about it, or
// keep it as a saved question. Nothing is asked or saved on its own.
export function ShareOffer({ shared, onAsk, onSave, onDismiss }: { shared: string; onAsk: () => void; onSave: () => void; onDismiss: () => void }) {
  return (
    <div className="notice" role="region" aria-label={t("Shared with the brain")}>
      <p>{t("Shared: {text}", { text: shared })}</p>
      <button type="button" onClick={onAsk}>
        {t("Ask about this")}
      </button>{" "}
      <button type="button" onClick={onSave}>
        {t("Save as a question")}
      </button>{" "}
      <button type="button" className="link" onClick={onDismiss}>
        {t("Dismiss")}
      </button>
    </div>
  );
}
