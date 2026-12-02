import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";
import { TeamPart, type BriefTeam } from "./Team";

// One orchestrator, every department (SB-7301 to SB-7306): the orchestrator's reply in the
// ask box (@chief), a plan with Run and Stop and its report, the operator's morning, and the
// control room on the console's agents page.

export interface TalkReply {
  kind: string;
  lines: string[];
  plan?: string;
}

export function ChiefReply({ reply, fetcher = fetch }: { reply: TalkReply; fetcher?: Fetch }) {
  return (
    <section aria-label={t("The orchestrator")} className="start">
      <h2>{t("The orchestrator")}</h2>
      <ul>
        {reply.lines.map((l, i) => (
          <li key={i}>{l}</li>
        ))}
      </ul>
      {reply.plan && <PlanView id={reply.plan} fetcher={fetcher} />}
    </section>
  );
}

interface ReportItem {
  n: number;
  space: string;
  head: string;
  state: string;
  result?: { text: string; cites: string[] };
  hidden?: number;
  note?: string;
}

interface Report {
  plan: { id: string; state: string; instruction: string; items: { n: number; space: string; objective: string; due: string }[] };
  items: ReportItem[];
  cost_usd: number;
}

export function PlanView({ id, fetcher = fetch }: { id: string; fetcher?: Fetch }) {
  const [r, setR] = useState<Report>();
  const [err, setErr] = useState<string>();
  const load = () => {
    call(fetcher, "GET", `/v1/orchestrator/plans/${encodeURIComponent(id)}`)
      .then((x) => setR(x as unknown as Report))
      .catch((e) => setErr(e instanceof Error ? e.message : String(e)));
  };
  useEffect(load, [id, fetcher]);
  if (err) return <p className="refused">{err}</p>;
  if (!r) return null;
  const act = (what: "run" | "stop") =>
    call(fetcher, "POST", `/v1/orchestrator/plans/${encodeURIComponent(id)}/${what}`)
      .then((x) => setR(x as unknown as Report))
      .catch((e) => setErr(e instanceof Error ? e.message : String(e)));
  return (
    <div>
      <ol>
        {r.plan.items.map((it) => {
          const rep = r.items.find((x) => x.n === it.n);
          return (
            <li key={it.n}>
              {it.space}: {it.objective} <span className="meta">· {rep?.state ?? r.plan.state} · {it.due}</span>
              {rep?.result && <p>{rep.result.text}</p>}
              {rep?.hidden ? <p className="refused">{tn(rep.hidden, "{space} finished; you can't open its {n} source.", "{space} finished; you can't open its {n} sources.", { space: it.space })}</p> : null}
            </li>
          );
        })}
      </ol>
      {r.plan.state === "planned" && (
        <button type="button" onClick={() => void act("run")}>
          {t("Run")}
        </button>
      )}
      {r.plan.state === "running" && (
        <button type="button" onClick={() => void act("stop")}>
          {t("Stop")}
        </button>
      )}
    </div>
  );
}

interface BriefLine {
  id: string;
  space: string;
  head: string;
  title?: string;
  age_days?: number;
  question?: { text: string };
  mine?: boolean;
}

interface Brief {
  done: BriefLine[];
  waiting: BriefLine[];
  blocked: BriefLine[];
  past_due: BriefLine[];
  hidden: number;
  team?: BriefTeam;
}

export function MorningBrief({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [b, setB] = useState<Brief>();
  const load = () => {
    call(fetcher, "GET", "/v1/orchestrator/brief")
      .then((x) => Array.isArray(x.done) && setB(x as unknown as Brief))
      .catch(() => undefined);
  };
  useEffect(load, [fetcher]);
  if (!b) return null;
  const goOn = (id: string) => call(fetcher, "POST", `/v1/me/work/${encodeURIComponent(id)}/answer`, { text: t("Go on") }).then(load).catch(() => undefined);
  return (
    <section aria-label={t("Your morning")} className="start">
      <h2>{t("Your morning")}</h2>
      <p>
        {t("{done} done, {waiting} waiting on a person, {blocked} blocked by a rule, {late} past due.", {
          done: b.done.length,
          waiting: b.waiting.length,
          blocked: b.blocked.length,
          late: b.past_due.length,
        })}
      </p>
      <ul>
        {b.waiting.map((l) => (
          <li key={l.id}>
            {l.space}: {l.title} <span className="meta">· {tn(l.age_days ?? 0, "{n} day", "{n} days")}</span>
            {l.question && <p>{l.question.text}</p>}
            {l.mine && l.question && (
              <button type="button" onClick={() => void goOn(l.id)}>
                {t("Go on")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {b.hidden > 0 && <p className="refused">{tn(b.hidden, "{n} item is not shown because you can't open its source.", "{n} items are not shown because you can't open their sources.")}</p>}
      {b.team && <TeamPart team={b.team} />}
    </section>
  );
}

interface Room {
  heads: { space: string; head: string; states: Record<string, number>; usd: number; paused?: boolean }[];
  waiting: { id: string; space: string; age_days: number }[];
  minutes_saved: { minutes: number; items: number; method: string };
}

export function ControlRoom({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [r, setR] = useState<Room>();
  const load = () => {
    call(fetcher, "GET", "/v1/admin/work")
      .then((x) => Array.isArray(x.heads) && setR(x as unknown as Room))
      .catch(() => undefined);
  };
  useEffect(load, [fetcher]);
  if (!r) return null;
  const pause = (space: string, head: string, paused?: boolean) =>
    call(fetcher, "POST", `/v1/spaces/${encodeURIComponent(space)}/agents/${encodeURIComponent(head)}/${paused ? "resume" : "pause"}`, { reason: t("From the control room") }).then(load).catch(() => undefined);
  return (
    <section aria-label={t("The control room")}>
      <h2>{t("The control room")}</h2>
      <ul>
        {r.heads.map((h) => (
          <li key={`${h.space}/${h.head}`}>
            {h.head} · {h.space}{" "}
            <span className="meta">
              · {Object.entries(h.states).map(([k, v]) => `${k} ${v}`).join(", ")} · ${h.usd.toFixed(2)}
            </span>{" "}
            <button type="button" onClick={() => void pause(h.space, h.head, h.paused)}>
              {h.paused ? t("Resume") : t("Pause")}
            </button>
          </li>
        ))}
      </ul>
      <p>{t("Minutes saved: {minutes} over {items} items.", { minutes: r.minutes_saved.minutes, items: r.minutes_saved.items })}</p>
      <p className="meta">{r.minutes_saved.method}</p>
    </section>
  );
}
