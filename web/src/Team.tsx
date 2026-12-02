import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";

// The team on one page (SB-8401 to SB-8407): the stand-up to post, a request through the
// front door with its promised time, a space's promises kept, where work waits, a
// project's work, hires with their business case and a department's batch from its
// template, how ready a role is, and a handover a new holder asks the last holder for.
// Every number here is a count by role or department, never a person (LAW-44).

const enc = encodeURIComponent;
const when = (iso: string) => new Date(iso).toLocaleString([], { weekday: "short", hour: "2-digit", minute: "2-digit" });

// StandupPost posts the edited stand-up to the department's channel (SB-8401), through the
// messages tool; a stand-up with a confidential or restricted item can't be posted (LAW-32).
export function StandupPost({ dept, label, text, fetcher = fetch }: { dept: string; label?: string; text: string; fetcher?: Fetch }) {
  const [channel, setChannel] = useState("");
  const [status, setStatus] = useState<string>();
  if (label === "confidential" || label === "restricted")
    return <p className="refused">{t("It holds a confidential item, so it can't be posted to a channel.")}</p>;
  async function post() {
    try {
      await call(fetcher, "POST", `/v1/spaces/${enc(dept)}/messages`, { channel: channel.trim(), text, cites: [] });
      setStatus(t("Posted to {channel}.", { channel: channel.trim() }));
    } catch {
      setStatus(t("It couldn't be posted."));
    }
  }
  return (
    <form
      aria-label={t("Post the stand-up")}
      onSubmit={(e) => {
        e.preventDefault();
        if (channel.trim()) void post();
      }}
    >
      <label>
        {t("Channel")} <input value={channel} onChange={(e) => setChannel(e.target.value)} />
      </label>{" "}
      <button type="submit" disabled={!channel.trim()}>
        {t("Post the stand-up")}
      </button>
      {status && <p role="status">{status}</p>}
    </form>
  );
}

// HandoverAsk is the last holder's Agree or Decline for a new holder's handover (SB-8407).
export function HandoverAsk({ id, forEmail, role, fetcher = fetch, onDone }: { id: string; forEmail: string; role: string; fetcher?: Fetch; onDone?: () => void }) {
  const [status, setStatus] = useState<string>();
  async function answer(yes: boolean) {
    try {
      const r = await call(fetcher, "POST", `/v1/me/handover/${enc(id)}`, { yes });
      setStatus(
        yes
          ? t("Sent to {person}: {n} claims they can open.", { person: forEmail, n: Number(r.claims_sent ?? 0) })
          : t("Declined. Nothing was written or sent."),
      );
      onDone?.();
    } catch {
      setStatus(t("It couldn't be answered."));
    }
  }
  return (
    <div role="group" aria-label={t("Handover for {role}", { role })}>
      <button type="button" onClick={() => void answer(true)}>
        {t("Agree")}
      </button>{" "}
      <button type="button" onClick={() => void answer(false)}>
        {t("Decline")}
      </button>
      {status && <p role="status">{status}</p>}
    </div>
  );
}

interface DoorChoice {
  space: string;
  role: string;
  category: string;
}

// FrontDoor sends a request to the role that takes it (SB-7905) and says what it promises
// (SB-8302, SB-8401).
export function FrontDoor({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [text, setText] = useState("");
  const [choices, setChoices] = useState<DoorChoice[]>([]);
  const [status, setStatus] = useState<string[]>([]);
  async function send(pick?: DoorChoice) {
    try {
      const r = await call(fetcher, "POST", "/v1/requests", pick ? { text: text.trim(), space: pick.space, role: pick.role } : { text: text.trim() });
      const sent = r.sent as DoorChoice | undefined;
      if (sent) {
        const lines = [t("Sent to {role} in {space}.", { role: sent.role, space: sent.space })];
        const h = Number(r.promised_hours ?? 0);
        if (h > 0) lines.push(tn(h, "They promise an answer within {n} working hour.", "They promise an answer within {n} working hours."));
        setStatus(lines);
        setChoices([]);
        setText("");
      } else if (r.stewards) {
        setStatus([t("No role takes this, so it went to the stewards of {space}.", { space: String(r.stewards) })]);
        setText("");
      } else {
        setChoices((r.choices as DoorChoice[]) ?? []);
        setStatus([t("More than one role does this; choose one.")]);
      }
    } catch {
      setStatus([t("The request couldn't be sent.")]);
    }
  }
  return (
    <section aria-label={t("Make a request")} className="start">
      <h2>{t("Make a request")}</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (text.trim()) void send();
        }}
      >
        <label>
          {t("What do you need?")} <textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={4000} />
        </label>
        <button type="submit" disabled={!text.trim()}>
          {t("Send request")}
        </button>
      </form>
      {choices.length > 0 && (
        <ul>
          {choices.map((c) => (
            <li key={`${c.space}/${c.role}`}>
              <button type="button" onClick={() => void send(c)}>
                {t("{role} in {space}", { role: c.role, space: c.space })}
              </button>
            </li>
          ))}
        </ul>
      )}
      {status.map((s) => (
        <p role="status" key={s}>
          {s}
        </p>
      ))}
    </section>
  );
}

interface PromiseLine {
  role: string;
  promised: number;
  kept: number;
  missed: number;
  open: number;
}

// PromisesCard is a space's promises this month by role, for its stewards (SB-8302).
export function PromisesCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [lines, setLines] = useState<PromiseLine[]>([]);
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${enc(space)}/promises`)
      .then((x) => live && setLines(Array.isArray(x.lines) ? (x.lines as PromiseLine[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (lines.length === 0) return null;
  return (
    <section aria-label={t("Promises this month")} className="start">
      <h2>{t("Promises this month")}</h2>
      <ul>
        {lines.map((l) => (
          <li key={l.role}>
            {l.role}{" "}
            <span className="meta">
              · {t("{kept} of {promised} kept, {missed} missed, {open} open", { kept: l.kept, promised: l.promised, missed: l.missed, open: l.open })}
            </span>
          </li>
        ))}
      </ul>
    </section>
  );
}

interface FlowLine {
  space: string;
  role?: string;
  from?: string;
  items: number;
  median_hours: number;
  p90_hours: number;
  waiting_on_a_person: number;
  counts_only?: boolean;
}

interface FlowStep {
  space: string;
  step: number;
  text?: string;
  role?: string;
  runs: number;
  open: number;
  median_hours: number;
  p90_hours: number;
  counts_only?: boolean;
}

function FlowText({ l }: { l: FlowLine }) {
  return (
    <>
      {l.counts_only ? l.space : [l.space, l.role, l.from].filter(Boolean).join(" · ")}{" "}
      <span className="meta">
        · {t("median {m} h, 9 in 10 within {p} h", { m: l.median_hours, p: l.p90_hours })} · {tn(l.items, "{n} item", "{n} items")}
        {l.waiting_on_a_person > 0 && ` · ${tn(l.waiting_on_a_person, "{n} waits on a person", "{n} wait on a person")}`}
      </span>
    </>
  );
}

function StepText({ s }: { s: FlowStep }) {
  return (
    <>
      {s.counts_only ? t("{space}, step {n}", { space: s.space, n: s.step }) : t("{space}, step {n}: {text}", { space: s.space, n: s.step, text: s.text ?? "" })}{" "}
      <span className="meta">
        · {t("median {m} h, 9 in 10 within {p} h", { m: s.median_hours, p: s.p90_hours })} · {tn(s.runs, "{n} run", "{n} runs")}
        {s.open > 0 && ` · ${tn(s.open, "{n} open", "{n} open")}`}
      </span>
    </>
  );
}

// WhereWorkWaits is the flow for operators (SB-8303, SB-8406): by role and by procedure step,
// longest first; a space they aren't a member of is counts only (LAW-35).
export function WhereWorkWaits({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [d, setD] = useState<{ lines: FlowLine[]; steps: FlowStep[]; method: string }>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", "/v1/admin/flow")
      .then((x) => live && Array.isArray(x.lines) && setD({ lines: x.lines as FlowLine[], steps: (x.steps as FlowStep[]) ?? [], method: String(x.method ?? "") }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [fetcher]);
  if (!d) return null;
  return (
    <section aria-label={t("Where work waits")}>
      <h2>{t("Where work waits")}</h2>
      {d.lines.length === 0 && d.steps.length === 0 && <p>{t("Nothing waited in the last 30 days.")}</p>}
      <ul>
        {d.lines.slice(0, 10).map((l, i) => (
          <li key={i}>
            <FlowText l={l} />
          </li>
        ))}
      </ul>
      {d.steps.length > 0 && <h3>{t("By procedure step")}</h3>}
      <ul>
        {d.steps.slice(0, 10).map((s, i) => (
          <li key={i}>
            <StepText s={s} />
          </li>
        ))}
      </ul>
      <p className="meta">{d.method}</p>
    </section>
  );
}

export interface BriefTeam {
  standups: { space: string; done: number; waiting: number; late: number; held: number }[];
  promises: { space: string; role: string; near: number; missed: number }[];
  waits: FlowLine[];
  steps: FlowStep[];
  missing: { space: string; role: string; total: number }[];
}

// TeamPart is the operator's morning's Team part (SB-8403): counts only, by department and role.
export function TeamPart({ team }: { team: BriefTeam }) {
  const empty = team.standups.length + team.promises.length + team.waits.length + team.steps.length + team.missing.length === 0;
  if (empty) return null;
  return (
    <div role="group" aria-label={t("The team")}>
      <h3>{t("The team")}</h3>
      <ul>
        {team.standups.map((u) => (
          <li key={u.space}>
            {t("{space}: {done} done, {waiting} waiting on a person, {late} past a promise, {held} waiting for a tap", u)}
          </li>
        ))}
        {team.promises.map((p) => (
          <li key={`${p.space}/${p.role}`}>
            {t("{role} in {space}: {missed} promises missed, {near} near their time", p)}
          </li>
        ))}
        {team.waits.map((l, i) => (
          <li key={`w${i}`}>
            {t("Waits longest:")} <FlowText l={l} />
          </li>
        ))}
        {team.steps.map((s, i) => (
          <li key={`s${i}`}>
            {t("Waits longest:")} <StepText s={s} />
          </li>
        ))}
        {team.missing.map((m) => (
          <li key={`${m.space}/${m.role}`}>
            {tn(m.total, "{role} in {space}: nothing to go on {n} time this month", "{role} in {space}: nothing to go on {n} times this month", { role: m.role, space: m.space })}
          </li>
        ))}
      </ul>
    </div>
  );
}

interface ProjectItem {
  id: string;
  space: string;
  role: string;
  state: string;
  title?: string;
}

// ProjectWork is a project's work for its lead (SB-8306, SB-8401), as they can open it.
export function ProjectWork({ id, fetcher = fetch }: { id: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ items: ProjectItem[]; hidden: number; ended?: boolean }>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/projects/${enc(id)}/work`)
      .then((x) => live && setD({ items: (x.items as ProjectItem[]) ?? [], hidden: Number(x.hidden ?? 0), ended: Boolean(x.ended) }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [id, fetcher]);
  if (!d) return null;
  return (
    <div role="group" aria-label={t("The project's work")}>
      {d.ended && <p className="meta">{t("The project has ended, so it has no work.")}</p>}
      <ul>
        {d.items.map((w) => (
          <li key={w.id}>
            {w.title ?? w.id} <span className="meta">· {w.space} · {w.role} · {w.state}</span>
          </li>
        ))}
      </ul>
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} item you can't open is counted.", "{n} items you can't open are counted.")}</p>}
    </div>
  );
}

interface BusinessCase {
  items_a_month: number;
  forecast_cost_usd: number;
  forecast_minutes_saved: number;
  evidence: string[];
  actual_cost_usd?: number;
  actual_minutes_saved?: number;
  short_of_case?: boolean;
}

interface Hire {
  id: string;
  role: string;
  agent: string;
  state: string;
  checks: { name: string; ok: boolean; why?: string }[];
  case?: BusinessCase;
  batch?: string;
}

interface Template {
  template: string;
  hires: { role: string; agent: string }[];
  why: string[];
  unused: string[];
}

// CaseView is a hire's business case, and its actuals at probation's end (SB-8304, SB-8402).
function CaseView({ c }: { c: BusinessCase }) {
  return (
    <div className="meta">
      <p>
        {t("Forecast: ${usd} and {minutes} minutes saved a month, from {items} items a month.", {
          usd: c.forecast_cost_usd.toFixed(2),
          minutes: c.forecast_minutes_saved,
          items: c.items_a_month,
        })}
      </p>
      {c.actual_cost_usd !== undefined && (
        <p>{t("Actual: ${usd} and {minutes} minutes saved.", { usd: c.actual_cost_usd.toFixed(2), minutes: c.actual_minutes_saved ?? 0 })}</p>
      )}
      {c.short_of_case && <p className="overdue">{t("It saved under half the forecast.")}</p>}
      {c.evidence.length > 0 && (
        <ul aria-label={t("Evidence")}>
          {c.evidence.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

// HiresCard is a space's hirings with their business cases, decided one by one or as a
// batch (SB-8305, SB-8402), and a steward's batch started from the department template
// (SB-8405).
export function HiresCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [hires, setHires] = useState<Hire[]>([]);
  const [tpl, setTpl] = useState<Template>();
  const [picked, setPicked] = useState<Record<string, boolean>>({});
  const [status, setStatus] = useState<string[]>([]);
  const [n, setN] = useState(0);
  const base = `/v1/spaces/${enc(space)}`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `${base}/hires`)
      .then((x) => live && setHires(Array.isArray(x.hires) ? (x.hires as Hire[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher, n]);
  const reload = () => setN((x) => x + 1);
  const leftOut = (r: Record<string, unknown>) =>
    ((r.left_out as { role: string; why: string }[]) ?? []).map((l) => t("Left out {role}: {why}", { role: l.role, why: l.why }));
  async function decide(h: Hire, yes: boolean) {
    try {
      await call(fetcher, "POST", `${base}/hires/${enc(h.id)}/decide`, { yes });
      setStatus([yes ? t("{agent} is hired for {role}, on probation.", { agent: h.agent, role: h.role }) : t("{agent} isn't hired for {role}.", { agent: h.agent, role: h.role })]);
      reload();
    } catch {
      setStatus([t("Only the space's decider decides a hire, once its checklist passes.")]);
    }
  }
  async function decideBatch(batch: string) {
    try {
      const r = await call(fetcher, "POST", `${base}/hires/batch/${enc(batch)}/decide`);
      setStatus([tn(((r.hires as unknown[]) ?? []).length, "{n} hired, on probation.", "{n} hired, on probation."), ...leftOut(r)]);
      reload();
    } catch {
      setStatus([t("Only the space's decider decides a batch.")]);
    }
  }
  async function fromTemplate() {
    try {
      const r = (await call(fetcher, "GET", `${base}/hires/template`)) as unknown as Template;
      setTpl(r);
      setPicked(Object.fromEntries(r.hires.map((h) => [h.role, true])));
    } catch {
      setStatus([t("Only a steward of the space starts from its template.")]);
    }
  }
  async function proposeBatch() {
    if (!tpl) return;
    try {
      const r = await call(fetcher, "POST", `${base}/hires/batch`, { hires: tpl.hires.filter((h) => picked[h.role]) });
      setStatus([tn(((r.hires as unknown[]) ?? []).length, "{n} hire proposed together; the space's decider decides them once.", "{n} hires proposed together; the space's decider decides them once."), ...leftOut(r)]);
      setTpl(undefined);
      reload();
    } catch {
      setStatus([t("The batch couldn't be proposed.")]);
    }
  }
  const proposed = hires.filter((h) => h.state === "proposed");
  const batches = [...new Set(proposed.map((h) => h.batch).filter((b): b is string => !!b))];
  const ended = hires.filter((h) => h.case?.actual_cost_usd !== undefined);
  return (
    <section aria-label={t("Hiring")} className="start">
      <h2>{t("Hiring")}</h2>
      <ul>
        {proposed.map((h) => (
          <li key={h.id}>
            {t("{agent} for {role}", { agent: h.agent, role: h.role })}{" "}
            <span className="meta">· {h.checks.filter((c) => c.ok).length}/{h.checks.length} {t("checks pass")}</span>
            {h.case && <CaseView c={h.case} />}
            {!h.batch && (
              <>
                <button type="button" onClick={() => void decide(h, true)} aria-label={t("Hire {agent} for {role}", { agent: h.agent, role: h.role })}>
                  {t("Hire")}
                </button>{" "}
                <button type="button" onClick={() => void decide(h, false)} aria-label={t("Don't hire {agent} for {role}", { agent: h.agent, role: h.role })}>
                  {t("Don't hire")}
                </button>
              </>
            )}
          </li>
        ))}
      </ul>
      {batches.map((b) => (
        <button key={b} type="button" onClick={() => void decideBatch(b)}>
          {tn(proposed.filter((h) => h.batch === b).length, "Decide the batch of {n}", "Decide the batch of {n}")}
        </button>
      ))}
      {ended.length > 0 && <h3>{t("Against the forecast")}</h3>}
      <ul>
        {ended.map((h) => (
          <li key={h.id}>
            {t("{agent} for {role}", { agent: h.agent, role: h.role })}
            {h.case && <CaseView c={h.case} />}
          </li>
        ))}
      </ul>
      {!tpl && (
        <button type="button" onClick={() => void fromTemplate()}>
          {t("Start from the department template")}
        </button>
      )}
      {tpl && (
        <form
          aria-label={t("Staff from the {template} template", { template: tpl.template })}
          onSubmit={(e) => {
            e.preventDefault();
            void proposeBatch();
          }}
        >
          {tpl.hires.length === 0 && <p>{t("No role of this space matches the template's jobs.")}</p>}
          {tpl.hires.map((h, i) => (
            <label key={h.role}>
              <input type="checkbox" checked={!!picked[h.role]} onChange={(e) => setPicked({ ...picked, [h.role]: e.target.checked })} /> {t("{agent} for {role}", { agent: h.agent, role: h.role })}{" "}
              <span className="meta">· {tpl.why[i]}</span>
            </label>
          ))}
          {tpl.unused.length > 0 && <p className="meta">{t("No role matched: {jobs}", { jobs: tpl.unused.join(", ") })}</p>}
          <button type="submit" disabled={!tpl.hires.some((h) => picked[h.role])}>
            {t("Propose these together")}
          </button>
        </form>
      )}
      {status.map((s) => (
        <p role="status" key={s}>
          {s}
        </p>
      ))}
    </section>
  );
}

interface Readiness {
  duties: number;
  duties_covered: number;
  procedures: number;
  procedures_passed: number;
  stale_sources: number;
  missing_this_month: number;
  evidence: string[];
}

// RoleReadiness is how ready a role is, by code (SB-8207, SB-8406): the role's, never its holder's.
export function RoleReadiness({ space, role, title, fetcher = fetch }: { space: string; role: string; title: string; fetcher?: Fetch }) {
  const [r, setR] = useState<Readiness>();
  const [failed, setFailed] = useState(false);
  async function load() {
    try {
      setR((await call(fetcher, "GET", `/v1/spaces/${enc(space)}/roles/${enc(role)}/readiness`)) as unknown as Readiness);
    } catch {
      setFailed(true);
    }
  }
  if (failed) return null;
  if (!r)
    return (
      <button type="button" onClick={() => void load()} aria-label={t("How ready is {role}", { role: title })}>
        {t("How ready")}
      </button>
    );
  return (
    <div className="meta" role="group" aria-label={t("How ready {role} is", { role: title })}>
      <p>
        {t("{covered} of {duties} duties covered, {passed} of {procedures} procedures passed, {stale} stale sources, nothing to go on {missing} times this month", {
          covered: r.duties_covered,
          duties: r.duties,
          passed: r.procedures_passed,
          procedures: r.procedures,
          stale: r.stale_sources,
          missing: r.missing_this_month,
        })}
      </p>
      {r.evidence.length > 0 && (
        <ul>
          {r.evidence.map((e) => (
            <li key={e}>{e}</li>
          ))}
        </ul>
      )}
    </div>
  );
}

// AskHandover is a new holder's request for the last holder's handover brief (SB-8407).
export function AskHandover({ space, role, fetcher = fetch }: { space: string; role: string; fetcher?: Fetch }) {
  const [status, setStatus] = useState<string>();
  async function ask() {
    try {
      const r = await call(fetcher, "POST", `/v1/spaces/${enc(space)}/roles/${enc(role)}/handover`);
      setStatus(t("Asked {person}. If they agree, the brief comes to your queue.", { person: String(r.asked ?? "") }));
    } catch {
      setStatus(t("There's no last holder still here to ask, or you asked already."));
    }
  }
  return (
    <>
      <button type="button" onClick={() => void ask()} aria-label={t("Ask the last holder of {role} for a handover", { role })}>
        {t("Ask for a handover")}
      </button>
      {status && <p role="status">{status}</p>}
    </>
  );
}

export { when };
