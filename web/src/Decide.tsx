import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";

const decisions: Record<string, string> = { agree: msg("agree"), decline: msg("decline"), "passed by consent": msg("passed by consent") };
const colours: Record<string, string> = { green: msg("green"), amber: msg("amber"), red: msg("red") };

// Decide and change (SB-7001 to SB-7007): who decides what and the space's proposals on its
// home, a person's part in proposals and decisions in their own questions, and the team
// health check.

interface RightsRow {
  kind: string;
  name: string;
  decides: string;
  consulted?: string[];
  informed?: string[];
  consent?: boolean;
  space: string;
  inherited?: boolean;
  holders: string[];
  vacant?: boolean;
}

interface Proposal {
  doc: string;
  title: string;
  decide_by: string;
  mode?: string;
  asked?: string[];
  inputs?: { email: string }[];
  decision?: { decision: string };
  part?: string;
  summary?: string;
  done?: boolean;
}

// Who decides what, and the space's proposals (SB-7001, SB-7002).
export function DecideCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [rows, setRows] = useState<RightsRow[]>([]);
  const [problems, setProblems] = useState<string[]>([]);
  const [proposals, setProposals] = useState<Proposal[]>([]);
  const base = `/v1/spaces/${encodeURIComponent(space)}`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `${base}/decision-rights`)
      .then((x) => {
        if (!live || !Array.isArray(x.rows)) return;
        setRows(x.rows as RightsRow[]);
        setProblems(Array.isArray(x.problems) ? (x.problems as string[]) : []);
      })
      .catch(() => undefined);
    call(fetcher, "GET", `${base}/open-proposals`)
      .then((x) => live && Array.isArray(x.proposals) && setProposals(x.proposals as Proposal[]))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  if (rows.length === 0 && proposals.length === 0) return null;
  return (
    <section aria-label={t("Who decides")} className="start">
      <h2>{t("Who decides")}</h2>
      {rows.length > 0 && (
        <table>
          <thead>
            <tr>
              <th scope="col">{t("Decision")}</th>
              <th scope="col">{t("Decides")}</th>
              <th scope="col">{t("Consulted")}</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={r.kind}>
                <th scope="row">
                  {r.name}
                  {r.inherited && <span className="meta"> · {t("from {space}", { space: r.space })}</span>}
                  {r.consent && <span className="meta"> · {t("may pass by consent")}</span>}
                </th>
                <td>
                  {r.decides} <span className="meta">· {r.vacant ? t("vacant") : r.holders.join(", ")}</span>
                </td>
                <td>{(r.consulted ?? []).join(", ")}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {problems.length > 0 && <p className="refused">{problems.join("; ")}</p>}
      {proposals.length > 0 && (
        <div>
          <h3>{t("Proposals")}</h3>
          <ul>
            {proposals.map((p) => (
              <li key={p.doc}>
                {p.title}{" "}
                <span className="meta">
                  · {p.decision ? t(decisions[p.decision.decision] ?? p.decision.decision) : t("decided by {day}", { day: p.decide_by })}
                  {p.mode === "consent" && ` · ${t("by consent")}`} · {tn(p.inputs?.length ?? 0, "{n} input", "{n} inputs")}
                </span>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  );
}

interface Mine {
  id: string;
  question: string;
  proposal?: Proposal;
}

// A person's part in proposals and decisions, in their own questions (SB-7002 to SB-7005).
export function MyProposalsCard({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [items, setItems] = useState<Mine[]>([]);
  const [text, setText] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<string>();
  async function load() {
    try {
      const q = await call(fetcher, "GET", "/v1/spaces/me/questions");
      setItems((Array.isArray(q.items) ? (q.items as Mine[]) : []).filter((x) => x.proposal?.part && !x.proposal.done));
    } catch {
      setItems([]);
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fetcher]);
  async function act(it: Mine, op: string, body: unknown, done: string) {
    try {
      await call(fetcher, "POST", `/v1/me/proposals/${encodeURIComponent(it.id)}/${op}`, body);
      setStatus(done);
      await load();
    } catch (e) {
      setStatus(e instanceof Error ? e.message : String(e));
    }
  }
  if (items.length === 0) return status ? <p role="status">{status}</p> : null;
  return (
    <section aria-label={t("Decisions waiting for you")} className="start">
      <h2>{t("Decisions waiting for you")}</h2>
      {items.map((it) => {
        const p = it.proposal!;
        const words = text[it.id] ?? "";
        const box = (
          <label>
            {t("Your words")}
            <textarea value={words} onChange={(e) => setText({ ...text, [it.id]: e.target.value })} />
          </label>
        );
        return (
          <div key={it.id}>
            <h3>{it.question}</h3>
            {p.summary && <pre className="meta">{p.summary}</pre>}
            {p.part === "input" && (
              <div>
                {box}
                <button type="button" onClick={() => void act(it, "input", { comment: words }, t("Your input is in."))} disabled={!words.trim()}>
                  {t("Give input")}
                </button>
                <button type="button" onClick={() => void act(it, "input", { none: true }, t("Your input is in."))}>
                  {t("No comment")}
                </button>
                {p.mode === "consent" && (
                  <button type="button" onClick={() => void act(it, "input", { objection: words }, t("Your objection goes to the author."))} disabled={!words.trim()}>
                    {t("Object, with a reason")}
                  </button>
                )}
              </div>
            )}
            {p.part === "answer" && (
              <div>
                {box}
                <button type="button" onClick={() => void act(it, "answer", { answer: words }, t("Your answer is recorded."))} disabled={!words.trim()}>
                  {t("Answer the objection")}
                </button>
                <button type="button" onClick={() => void act(it, "answer", { amend: true }, t("Amended: the window starts again."))}>
                  {t("I've amended the proposal")}
                </button>
              </div>
            )}
            {p.part === "decide" && (
              <div>
                {box}
                {(["agree", "decline", "rework"] as const).map((d) => (
                  <button key={d} type="button" onClick={() => void act(it, "decide", { decision: d, reason: words }, t("Decided. The stewards publish the decision."))}>
                    {t(d === "agree" ? "Agree" : d === "decline" ? "Decline" : "Send back to rework")}
                  </button>
                ))}
              </div>
            )}
            {p.part === "revisit" && (
              <div>
                {(["keep", "change", "retire"] as const).map((a) => (
                  <button key={a} type="button" onClick={() => void act(it, "revisit", { action: a }, t("Done."))}>
                    {t(a === "keep" ? "Keep it" : a === "change" ? "Change it" : "Retire it")}
                  </button>
                ))}
              </div>
            )}
            {p.part === "informed" && (
              <button type="button" onClick={() => void act(it, "got-it", undefined, t("Thanks. The decider can see you've seen it."))}>
                {t("Got it")}
              </button>
            )}
          </div>
        );
      })}
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Health {
  statements: string[];
  quarter: string;
  answered: boolean;
  rounds: { quarter: string; answers: number; counts?: number[][]; enough: boolean }[];
}

// The team health check: eight statements to rate, and only the team's totals (SB-7007).
export function HealthCheckCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<Health>();
  const [ratings, setRatings] = useState<string[]>([]);
  const [status, setStatus] = useState<string>();
  const url = `/v1/spaces/${encodeURIComponent(space)}/health-check`;
  async function load() {
    try {
      const x = await call(fetcher, "GET", url);
      if (Array.isArray(x.statements)) setD(x as unknown as Health);
    } catch {
      setD(undefined);
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [url, fetcher]);
  if (!d) return null;
  const last = d.rounds[d.rounds.length - 1];
  async function send() {
    try {
      await call(fetcher, "POST", url, { ratings });
      setStatus(t("Thanks. Only the team's totals are kept."));
      await load();
    } catch (e) {
      setStatus(e instanceof Error ? e.message : String(e));
    }
  }
  return (
    <section aria-label={t("Team health check")} className="start">
      <h2>{t("Team health check")}</h2>
      {!d.answered && (
        <div>
          {d.statements.map((s, i) => (
            <fieldset key={s}>
              <legend>{s}</legend>
              {(["green", "amber", "red"] as const).map((c) => (
                <label key={c}>
                  <input
                    type="radio"
                    name={`h${i}`}
                    checked={ratings[i] === c}
                    onChange={() => {
                      const next = [...ratings];
                      next[i] = c;
                      setRatings(next);
                    }}
                  />
                  {t(colours[c] ?? c)}
                </label>
              ))}
            </fieldset>
          ))}
          <button type="button" onClick={() => void send()} disabled={ratings.filter(Boolean).length !== d.statements.length}>
            {t("Send my answers")}
          </button>
        </div>
      )}
      {last &&
        (last.enough && last.counts ? (
          <table>
            <caption>{t("{quarter}: {n} answers", { quarter: last.quarter, n: last.answers })}</caption>
            <tbody>
              {d.statements.map((s, i) => (
                <tr key={s}>
                  <th scope="row">{s}</th>
                  <td>{t("{g} green, {a} amber, {r} red", { g: last.counts![i]![0]!, a: last.counts![i]![1]!, r: last.counts![i]![2]! })}</td>
                </tr>
              ))}
            </tbody>
          </table>
        ) : (
          <p className="meta">{t("Not enough answers yet: the totals show from 5.")}</p>
        ))}
      {status && <p role="status">{status}</p>}
    </section>
  );
}
