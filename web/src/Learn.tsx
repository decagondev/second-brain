import { useEffect, useId, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";
import { openHelp } from "./Help";

// Learning Second Brain in minutes (sb-ask(3), Getting started; W93): the first-run guide,
// the getting-started checklist, the starter questions and what's new. Every step is ticked
// by what the person did, read back from the cell, never by a click on Next.

export type Step = "ask" | "check" | "keep";

interface Guide {
  show: boolean;
  next?: Step;
  done: string[];
}
interface Item {
  id: string;
  title: string;
  done: boolean;
  manual: string;
}
interface Checklist {
  role: string;
  items: Item[];
  done: number;
  hidden: boolean;
}
interface News {
  latest: string;
  lines: { entry: string; audience: string; text: string; manual: string }[];
}
export interface Onboarding {
  guide: Guide;
  checklist: Checklist;
  news: News;
}

function isOnboarding(v: unknown): v is Onboarding {
  const o = v as Onboarding | null;
  return !!o && typeof o.guide?.show === "boolean" && Array.isArray(o.checklist?.items) && Array.isArray(o.news?.lines);
}

async function put(fetcher: Fetch, body: Record<string, unknown>): Promise<Onboarding> {
  const v = await call(fetcher, "PUT", "/v1/me/onboarding", body);
  if (!isOnboarding(v)) throw new Error(t("Your getting-started state can't be saved now."));
  return v;
}

// markDone records a step done by doing it, such as opening a source from an answer
// ("check"). A failure changes nothing the person sees: the next read derives it again.
export function markDone(fetcher: Fetch, step: string): void {
  void call(fetcher, "PUT", "/v1/me/onboarding", { done: step }).catch(() => undefined);
}

// useOnboarding reads the person's guide, checklist and news once, and again on refresh.
export function useOnboarding(fetcher: Fetch, refresh: number) {
  const [state, setState] = useState<Onboarding>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", "/v1/me/onboarding").then(
      (v) => live && isOnboarding(v) && setState(v),
      () => undefined, // no guide is better than a broken one
    );
    return () => {
      live = false;
    };
  }, [fetcher, refresh]);
  return [state, setState] as const;
}

const steps: { id: Step; name: string; how: string; target: string }[] = [
  { id: "ask", name: msg("Ask"), how: msg("Type a question in the ask box below and press Ask."), target: "ask" },
  { id: "check", name: msg("Check"), how: msg("Open one of the answer's sources to see where it came from."), target: "conversation" },
  { id: "keep", name: msg("Keep"), how: msg("Save an answer you want to find again, from Save under it."), target: "conversation" },
];

// FirstRunGuide is the three-step guide on first sign-in (SB-9401): Ask, Check, Keep. Show
// me moves focus to the real element; Skip ends the guide for good (Help can restart it).
export function FirstRunGuide({ fetcher, state, onState, onShow }: { fetcher: Fetch; state?: Onboarding; onState: (o: Onboarding) => void; onShow: (target: string) => void }) {
  const [error, setError] = useState<string>();
  const [closed, setClosed] = useState(false); // Esc closes it for this visit; Skip ends it
  const head = useId();
  if (!state?.guide.show || closed) return null;
  const done = new Set(state.guide.done);
  const current = steps.find((s) => s.id === state.guide.next) ?? steps.find((s) => !done.has(s.id));
  if (!current) return null;
  return (
    <section className="guide card" aria-labelledby={head} onKeyDown={(e) => e.key === "Escape" && setClosed(true)}>
      <h2 id={head}>{t("Getting started in three steps")}</h2>
      <ol className="guide-steps">
        {steps.map((s) => (
          <li key={s.id} aria-current={s.id === current.id ? "step" : undefined} className={done.has(s.id) ? "done" : s.id === current.id ? "current" : undefined}>
            <strong>{t(s.name)}</strong>
            {done.has(s.id) ? <span className="meta"> {t("Done")}</span> : s.id === current.id ? <span>{" "}{t(s.how)}</span> : null}
          </li>
        ))}
      </ol>
      <button type="button" onClick={() => onShow(current.target)}>
        {t("Show me")}
      </button>{" "}
      <button
        type="button"
        className="link"
        onClick={() =>
          put(fetcher, { skip: true }).then(onState, (e: Error) => setError(e.message))
        }
      >
        {t("Skip the guide")}
      </button>
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

// The checklist's items in the person's language; an item this release doesn't know keeps
// the cell's own title.
const itemNames: Record<string, string> = {
  ask: msg("Ask a question"),
  source: msg("Open a source from an answer"),
  save: msg("Save an answer"),
  notifications: msg("Choose your notifications"),
  chat: msg("Ask from your chat app"),
  "ai-tool": msg("Connect an AI tool"),
  review: msg("Open your review queue"),
  "start-here": msg("Set your start-here list"),
  suggested: msg("Add three suggested questions"),
  reply: msg("Answer a question waiting for you"),
};

// GettingStarted is the checklist on the Answer tab (SB-9402): three to six items by role,
// each ticked from the person's own records, until it is done or hidden.
export function GettingStarted({ fetcher, state, onState }: { fetcher: Fetch; state?: Onboarding; onState: (o: Onboarding) => void }) {
  const [error, setError] = useState<string>();
  const head = useId();
  const c = state?.checklist;
  if (!c || c.hidden || c.items.length === 0 || c.done === c.items.length) return null;
  return (
    <section className="getting-started card" aria-labelledby={head}>
      <h2 id={head}>{c.role === "steward" ? t("Getting started as a steward") : t("Getting started")}</h2>
      <p className="meta">{t("{done} of {all} done", { done: c.done, all: c.items.length })}</p>
      <ul className="checklist">
        {c.items.map((x) => (
          <li key={x.id} className={x.done ? "done" : undefined}>
            <span aria-hidden="true">{x.done ? "✓" : "○"}</span>{" "}
            <span>{itemNames[x.id] ? t(itemNames[x.id]!) : x.title}</span>
            {x.done ? <span className="visually-hidden"> {t("Done")}</span> : null}{" "}
            <button type="button" className="link" onClick={() => openHelp(x.manual)}>
              {t("How")}
            </button>
          </li>
        ))}
      </ul>
      <button type="button" className="link" onClick={() => put(fetcher, { hide_checklist: true }).then(onState, (e: Error) => setError(e.message))}>
        {t("Hide this list")}
      </button>
      {error && <p role="alert">{error}</p>}
    </section>
  );
}

interface SpaceStarters {
  space: string;
  starters: { question: string; from: string }[];
}

// WhatCanIAsk is the gallery of starter questions (SB-9403): each one is offered only when
// the cell found a passage the person can open for it, so Try it asks as them. A steward,
// from their space's screen, hides a starter that no longer fits.
export function WhatCanIAsk({ fetcher, onTry, space, steward }: { fetcher: Fetch; onTry?: (q: string, space: string) => void; space?: string; steward?: boolean }) {
  const [spaces, setSpaces] = useState<SpaceStarters[]>();
  const [status, setStatus] = useState<string>();
  const head = useId();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", "/v1/me/starters").then(
      (v) => live && Array.isArray(v.spaces) && setSpaces(v.spaces as SpaceStarters[]),
      () => live && setSpaces([]),
    );
    return () => {
      live = false;
    };
  }, [fetcher]);
  const shown = (spaces ?? []).filter((s) => (!space || s.space === space) && s.starters.length > 0);
  if (!spaces) return null;
  async function hide(sp: string, q: string) {
    try {
      await call(fetcher, "PUT", `/v1/spaces/${encodeURIComponent(sp)}/starters/hidden`, { question: q, hide: true });
      setSpaces((all) => all?.map((s) => (s.space === sp ? { ...s, starters: s.starters.filter((x) => x.question !== q) } : s)));
      setStatus(t("Hidden. People in {space} no longer see it.", { space: sp }));
    } catch (e) {
      setStatus((e as Error).message);
    }
  }
  return (
    <section className="starters card" aria-labelledby={head}>
      <h2 id={head}>{t("What can I ask?")}</h2>
      {shown.length === 0 ? (
        <p>{t("No starter questions yet: each one appears once a document you can open answers it.")}</p>
      ) : (
        shown.map((s) => (
          <div key={s.space} role="group" aria-label={s.space}>
            <h3>{s.space.charAt(0).toUpperCase() + s.space.slice(1)}</h3>
            <ul>
              {s.starters.map((x) => (
                <li key={x.question}>
                  <span>{x.question}</span>{" "}
                  {onTry && (
                    <button type="button" className="link" onClick={() => onTry(x.question, s.space)} aria-label={t("Try it: {question}", { question: x.question })}>
                      {t("Try it")}
                    </button>
                  )}
                  {steward && (
                    <button type="button" className="link" onClick={() => void hide(s.space, x.question)} aria-label={t("Hide: {question}", { question: x.question })}>
                      {t("Hide")}
                    </button>
                  )}
                </li>
              ))}
            </ul>
          </div>
        ))
      )}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

// WhatsNew shows a person the release's new lines for their roles, once (SB-9407).
export function WhatsNew({ fetcher, state, onState }: { fetcher: Fetch; state?: Onboarding; onState: (o: Onboarding) => void }) {
  const head = useId();
  const n = state?.news;
  if (!n || n.lines.length === 0 || !n.latest) return null;
  return (
    <section className="whats-new card" aria-labelledby={head}>
      <h2 id={head}>{t("What's new")}</h2>
      <ul>
        {n.lines.map((l) => (
          <li key={l.entry + l.text}>
            {l.text}{" "}
            {l.manual && (
              <button type="button" className="link" onClick={() => openHelp(l.manual)}>
                {t("More")}
              </button>
            )}
          </li>
        ))}
      </ul>
      <button type="button" onClick={() => void put(fetcher, { news_seen: n.latest }).then(onState, () => undefined)}>
        {tn(n.lines.length, "Got it", "Got them")}
      </button>
    </section>
  );
}
