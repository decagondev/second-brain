import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";
import { RoleReadiness } from "./Team";

// Who does what (SB-6701 to SB-6704): a space's roles as a chart with Ask this role, the
// roles the person holds with the questions sent to them, and the space's procedures with
// Start.

interface Role {
  cite: string;
  name: string;
  title: string;
  space: string;
  holders: string[];
  unknown?: number;
  vacant?: boolean;
  responsibilities?: string[];
  under?: Role[];
  agent?: RoleAgent;
}

// A role's agent on the chart, marked as AI (SB-7506).
interface RoleAgent {
  name: string;
  mark: string;
  status: string;
  why?: string;
  owner?: string;
  does?: string;
  stands_in?: string;
  hirable?: boolean;
}

// statusText is an agent's status in the reader's language.
function statusText(status: string): string {
  switch (status) {
    case "working":
      return t("working");
    case "probation":
      return t("on probation");
    case "covering":
      return t("covering an empty seat");
    case "paused":
      return t("paused");
    case "retired":
      return t("retired");
    default:
      return t("not working");
  }
}

function RoleList({ roles, onAsk, onCover, onHire, fetcher }: { roles: Role[]; onAsk: (r: Role) => void; onCover: (r: Role) => void; onHire: (r: Role) => void; fetcher: Fetch }) {
  return (
    <ul>
      {roles.map((r) => (
        <li key={r.cite}>
          <strong>{r.title}</strong>{" "}
          <span className="meta">
            · {r.vacant ? t("vacant") : r.holders.join(", ")}
            {(r.unknown ?? 0) > 0 && ` · ${tn(r.unknown ?? 0, "{n} holder the directory doesn't know", "{n} holders the directory doesn't know")}`}
          </span>{" "}
          <button type="button" onClick={() => onAsk(r)} aria-label={t("Ask {role}", { role: r.title })}>
            {t("Ask this role")}
          </button>{" "}
          <RoleReadiness space={r.space} role={r.name} title={r.title} fetcher={fetcher} />
          {r.agent && (
            <p className="meta" aria-label={t("The agent for {role}", { role: r.title })}>
              <span className="mark">{r.agent.mark}</span> {r.agent.name} · {statusText(r.agent.status)}
              {r.agent.does && ` · ${r.agent.does}`}
              {r.agent.stands_in && ` · ${t("works as {person}", { person: r.agent.stands_in })}`}{" "}
              {r.vacant && r.agent.status !== "covering" && (
                <button type="button" onClick={() => onCover(r)} aria-label={t("Cover the seat of {role}", { role: r.title })}>
                  {t("Cover this seat")}
                </button>
              )}
              {r.agent.hirable && (
                <button type="button" onClick={() => onHire(r)} aria-label={t("Propose the hire of {agent} for {role}", { agent: r.agent.name, role: r.title })}>
                  {t("Propose the hire")}
                </button>
              )}
            </p>
          )}
          {r.responsibilities && r.responsibilities.length > 0 && (
            <ul aria-label={t("What {role} is responsible for", { role: r.title })}>
              {r.responsibilities.map((x) => (
                <li key={x}>{x}</li>
              ))}
            </ul>
          )}
          {r.under && r.under.length > 0 && <RoleList roles={r.under} onAsk={onAsk} onCover={onCover} onHire={onHire} fetcher={fetcher} />}
        </li>
      ))}
    </ul>
  );
}

// Roles: the accountability chart, and a question to a role (SB-6701, SB-6702).
export function RolesCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ roles: Role[]; hidden: number; vacant: number }>();
  const [asking, setAsking] = useState<Role>();
  const [text, setText] = useState("");
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `${base}/roles`)
      .then((x) => live && Array.isArray(x.roles) && setD({ roles: x.roles as Role[], hidden: Number(x.hidden ?? 0), vacant: Number(x.vacant ?? 0) }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  // SB-7505: the manager of a vacant role covers its seat for 30 days.
  async function cover(r: Role) {
    try {
      await call(fetcher, "PUT", `/v1/me/agents/${encodeURIComponent(r.space)}/${encodeURIComponent(r.name)}/cover`);
      setStatus(t("You cover {role} for 30 days; its agent asks you, and every act waits for your tap.", { role: r.title }));
    } catch {
      setStatus(t("Only the one holder of the role it reports to can cover this seat."));
    }
  }
  // SB-8101: a steward proposes an agent's hire from the chart; the decider decides it.
  async function hire(r: Role) {
    if (!r.agent) return;
    setStatus(await proposeHire(fetcher, base, r.name, r.agent.name, r.title));
  }
  async function send() {
    if (!asking) return;
    try {
      await call(fetcher, "POST", `${base}/roles/${encodeURIComponent(asking.name)}/questions`, { text: text.trim() });
      setText("");
      setStatus(t("Sent to {role}. Whoever holds it now will see it.", { role: asking.title }));
      setAsking(undefined);
    } catch {
      setStatus(t("The question couldn't be sent."));
    }
  }
  if (!d || (d.roles.length === 0 && d.hidden === 0)) return null;
  return (
    <section aria-label={t("Who does what")} className="start">
      <h2>{t("Who does what")}</h2>
      <RoleList roles={d.roles} onAsk={setAsking} onCover={(r) => void cover(r)} onHire={(r) => void hire(r)} fetcher={fetcher} />
      {d.vacant > 0 && <p className="meta overdue">{tn(d.vacant, "{n} role has no holder; its work goes to the stewards.", "{n} roles have no holder; their work goes to the stewards.")}</p>}
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} role is not shown because you can't open it.", "{n} roles are not shown because you can't open them.")}</p>}
      {asking && (
        <form
          onSubmit={(e) => {
            e.preventDefault();
            if (text.trim()) void send();
          }}
        >
          <label>
            {t("Your question for {role}", { role: asking.title })} <textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={4000} />
          </label>
          <button type="submit" disabled={!text.trim()}>
            {t("Send")}
          </button>
        </form>
      )}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

// proposeHire opens a hiring proposal for role with agent (SB-7504, SB-8101), and says how it went.
async function proposeHire(fetcher: Fetch, base: string, role: string, agent: string, title: string): Promise<string> {
  try {
    await call(fetcher, "POST", `${base}/roles/${encodeURIComponent(role)}/hire`, { agent });
    return t("The hire of {agent} for {role} is proposed; the space's decider decides it.", { agent, role: title });
  } catch {
    return t("Only a steward of the space can propose a hire, and not twice.");
  }
}

interface StaffingLine {
  role: string;
  procedures_passed: string[];
  minutes_declared: number;
  open_items: number;
  suggest?: string;
  suggest_why?: string;
}

// Where an agent would help next (SB-8007), for the space's stewards, each line with
// Propose the hire (SB-8101). Others get nothing back and see nothing.
export function StaffingCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [lines, setLines] = useState<StaffingLine[]>([]);
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `${base}/staffing`)
      .then((x) => live && setLines(Array.isArray(x.lines) ? (x.lines as StaffingLine[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  if (lines.length === 0) return null;
  return (
    <section aria-label={t("Where an agent would help next")} className="start">
      <h2>{t("Where an agent would help next")}</h2>
      <ul>
        {lines.map((l) => (
          <li key={l.role}>
            {l.role}{" "}
            <span className="meta">
              · {tn((l.procedures_passed ?? []).length, "{n} procedure passed its gate", "{n} procedures passed their gate")} · {tn(l.open_items ?? 0, "{n} open item", "{n} open items")}
            </span>{" "}
            {l.suggest && (
              <button type="button" onClick={() => void proposeHire(fetcher, base, l.role, l.suggest ?? "", l.role).then(setStatus)} aria-label={t("Propose the hire of {agent} for {role}", { agent: l.suggest, role: l.role })}>
                {t("Propose the hire")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface DutyDraft {
  id: string;
  title: string;
  text: string;
}

// Your duties to write down (SB-8107): the procedures drafted for your own roles'
// undocumented duties, which you edit and publish yourself; the gate still runs, and the
// space's stewards are told.
export function DutiesCard({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [duties, setDuties] = useState<(DutyDraft & { space: string })[]>([]);
  const [texts, setTexts] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<string>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", "/v1/me/roles")
      .then((x) => {
        if (!live || !Array.isArray(x.roles)) return;
        const out: (DutyDraft & { space: string })[] = [];
        for (const r of x.roles as { space: string; duties?: DutyDraft[] }[]) for (const d of r.duties ?? []) out.push({ ...d, space: r.space });
        setDuties(out);
      })
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [fetcher]);
  async function publish(d: DutyDraft & { space: string }) {
    const base = `/v1/spaces/${encodeURIComponent(d.space)}/questions/${encodeURIComponent(d.id)}`;
    const title = d.title.replace(/^Procedure for /, "");
    try {
      await call(fetcher, "POST", `${base}/reply`, { text: (texts[d.id] ?? d.text).trim(), cites: [] });
      const p = await call(fetcher, "POST", `${base}/note`, { title });
      await call(fetcher, "POST", `${base}/note`, { title, confirm: Number(p.narrower ?? 0) });
      setDuties(duties.filter((x) => x.id !== d.id));
      setStatus(t("Published. Its gate runs before any agent uses it, and the space's stewards are told."));
    } catch {
      setStatus(t("It couldn't be published."));
    }
  }
  if (duties.length === 0 && !status) return null;
  return (
    <section aria-label={t("Your duties to write down")} className="start">
      <h2>{t("Your duties to write down")}</h2>
      {duties.map((d) => (
        <form
          key={d.id}
          aria-label={d.title}
          onSubmit={(e) => {
            e.preventDefault();
            void publish(d);
          }}
        >
          <label>
            {d.title} <textarea value={texts[d.id] ?? d.text} onChange={(e) => setTexts({ ...texts, [d.id]: e.target.value })} maxLength={4000} />
          </label>
          <button type="submit">{t("Publish the procedure")}</button>
        </form>
      ))}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Capture {
  id: string;
  space: string;
  role: string;
  questions: { n: number; question: string }[];
}

// Before you leave a role (SB-8206): the questions only you can answer. What you confirm
// becomes a draft for the space's stewards, asked by you; declining sends nothing.
export function CaptureCard({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [caps, setCaps] = useState<Capture[]>([]);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<string>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", "/v1/me/capture")
      .then((x) => live && Array.isArray(x.captures) && setCaps(x.captures as Capture[]))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [fetcher]);
  async function send(c: Capture, decline: boolean) {
    const body = decline ? { decline: true } : { answers: c.questions.map((q) => ({ n: q.n, text: answers[`${c.id}/${q.n}`] ?? "" })).filter((a) => a.text.trim()) };
    try {
      const r = await call(fetcher, "POST", `/v1/me/capture/${encodeURIComponent(c.id)}`, body);
      setCaps(caps.filter((x) => x.id !== c.id));
      setStatus(decline ? t("Nothing was sent.") : tn(Number(r.drafted ?? 0), "{n} answer went to the stewards as a draft.", "{n} answers went to the stewards as drafts."));
    } catch {
      setStatus(t("Your answers couldn't be sent."));
    }
  }
  if (caps.length === 0 && !status) return null;
  return (
    <section aria-label={t("Before you leave a role")} className="start">
      <h2>{t("Before you leave a role")}</h2>
      {caps.map((c) => (
        <form
          key={c.id}
          aria-label={t("What only you know about {role} in {space}", { role: c.role, space: c.space })}
          onSubmit={(e) => {
            e.preventDefault();
            void send(c, false);
          }}
        >
          <p className="meta">{t("What only you know about {role} in {space}", { role: c.role, space: c.space })}</p>
          {c.questions.map((q) => (
            <label key={q.n}>
              {q.question} <textarea value={answers[`${c.id}/${q.n}`] ?? ""} onChange={(e) => setAnswers({ ...answers, [`${c.id}/${q.n}`]: e.target.value })} maxLength={4000} />
            </label>
          ))}
          <button type="submit">{t("Send my answers")}</button>{" "}
          <button type="button" onClick={() => void send(c, true)}>
            {t("No, thanks")}
          </button>
        </form>
      ))}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Procedure {
  doc: string;
  title: string;
  schedule?: string;
  steps: number;
}

// Procedures: the space's checklists, each with Start (SB-6703).
export function ProceduresCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [ps, setPs] = useState<Procedure[]>([]);
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `${base}/procedures`)
      .then((x) => live && setPs(Array.isArray(x.procedures) ? (x.procedures as Procedure[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  async function start(p: Procedure) {
    try {
      const r = await call(fetcher, "POST", `${base}/runs`, { doc: p.doc });
      setStatus(tn(Number((r.steps as unknown[])?.length ?? 0), "Started {title}: {n} step was given to its owner.", "Started {title}: {n} steps were given to their owners.", { title: p.title }));
    } catch {
      setStatus(t("The procedure couldn't be started."));
    }
  }
  if (ps.length === 0) return null;
  return (
    <section aria-label={t("Procedures")} className="start">
      <h2>{t("Procedures")}</h2>
      <ul>
        {ps.map((p) => (
          <li key={p.doc}>
            {p.title} <span className="meta">· {tn(p.steps, "{n} step", "{n} steps")}{p.schedule && ` · ${p.schedule}`}</span>{" "}
            <button type="button" onClick={() => void start(p)} aria-label={t("Start {title}", { title: p.title })}>
              {t("Start")}
            </button>
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}
