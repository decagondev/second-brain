import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";
import { AskHandover } from "./Team";

// Agents that follow the book (SB-7203 to SB-7206): a space's Work board on its home, and the
// caller's heads with the work waiting on them, answered or accepted here.

const columns: [keyof Board, string][] = [
  ["queued", msg("Queued")],
  ["working", msg("Working")],
  ["waiting", msg("Waiting on a person")],
  ["done", msg("Done this week")],
];

interface Item {
  id: string;
  space: string;
  head: string;
  from: string;
  title?: string;
  state: string;
  outcome?: string;
  question?: { text: string; why: string };
  result?: { text: string; cites: string[] };
}

interface Board {
  queued: Item[];
  working: Item[];
  waiting: Item[];
  done: Item[];
  hidden: number;
}

export function WorkCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [b, setB] = useState<Board>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/work`)
      .then((x) => live && Array.isArray(x.queued) && setB(x as unknown as Board))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!b) return null;
  const n = b.queued.length + b.working.length + b.waiting.length + b.done.length;
  if (n === 0 && b.hidden === 0) return null;
  return (
    <section aria-label={t("Work")} className="start">
      <h2>{t("Work")}</h2>
      {columns.map(([k, label]) => {
        const items = b[k] as Item[];
        return items.length === 0 ? null : (
          <div key={k}>
            <h3>{t(label)}</h3>
            <ul>
              {items.map((it) => (
                <li key={it.id}>
                  {it.title} <span className="meta">· {it.head} · {it.from}{it.outcome ? ` · ${it.outcome}` : ""}</span>
                </li>
              ))}
            </ul>
          </div>
        );
      })}
      {b.hidden > 0 && <p className="refused">{tn(b.hidden, "{n} item is not shown because you can't open its source.", "{n} items are not shown because you can't open their sources.")}</p>}
    </section>
  );
}

interface Act {
  id: string;
  head: string;
  tool: string;
  state: string;
  payload_sha256: string;
  receipt?: string;
  why?: string;
  undo_until?: string;
}

const actStates: Record<string, string> = {
  proposed: msg("waiting for your tap"),
  held: msg("held"),
  ran: msg("ran"),
  did_not_run: msg("did not run"),
  stopped: msg("stopped"),
  undone: msg("undone"),
};

interface MyAgent {
  space: string;
  role: string;
  agent: string;
  working: boolean;
  single: boolean;
  delegate?: string;
}

interface DelegatedAct {
  id: string;
  tool: string;
  head: string;
  space: string;
  payload_sha256: string;
}

export function MyAgents({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [roles, setRoles] = useState<MyAgent[]>([]);
  const [items, setItems] = useState<Item[]>([]);
  const [answers, setAnswers] = useState<Record<string, string>>({});
  const [acts, setActs] = useState<Act[]>([]);
  const [delegated, setDelegated] = useState<DelegatedAct[]>([]);
  const [naming, setNaming] = useState<Record<string, string>>({});
  const [choices, setChoices] = useState<Record<string, string[]>>({});
  const [status, setStatus] = useState<string>();
  const load = () => {
    call(fetcher, "GET", "/v1/me/acts/delegated")
      .then((x) => Array.isArray(x.acts) && setDelegated(x.acts as DelegatedAct[]))
      .catch(() => undefined);
    call(fetcher, "GET", "/v1/me/acts")
      .then((x) => Array.isArray(x.acts) && setActs(x.acts as Act[]))
      .catch(() => undefined);
    call(fetcher, "GET", "/v1/me/agents")
      .then((x) => {
        if (!Array.isArray(x.roles)) return;
        const rs = x.roles as MyAgent[];
        setRoles(rs);
        // SB-8407: who may be the delegate, for each role whose agent works as them.
        for (const r of rs.filter((r) => r.working)) {
          call(fetcher, "GET", `/v1/me/agents/${encodeURIComponent(r.space)}/${encodeURIComponent(r.role)}/delegates`)
            .then((d) => Array.isArray(d.people) && setChoices((c) => ({ ...c, [`${r.space}/${r.role}`]: d.people as string[] })))
            .catch(() => undefined);
        }
      })
      .catch(() => undefined);
    call(fetcher, "GET", "/v1/me/work")
      .then((x) => Array.isArray(x.items) && setItems(x.items as Item[]))
      .catch(() => undefined);
  };
  useEffect(load, [fetcher]);
  if (roles.length === 0 && items.length === 0 && acts.length === 0 && delegated.length === 0) return null;
  const act = (method: string, path: string, body?: unknown) => call(fetcher, method, path, body).then(load).catch(() => undefined);
  // SB-8101: name or clear who taps for you while you're away (SB-8004); the cell refuses
  // anyone who can't open what you can in the role's space.
  const delegate = (r: MyAgent, email: string) =>
    call(fetcher, "PUT", `/v1/me/agents/${encodeURIComponent(r.space)}/${encodeURIComponent(r.role)}/delegate`, { email })
      .then(() => {
        setStatus(email ? t("{person} taps for you while you're away.", { person: email }) : t("No one taps for you while you're away; your agent only drafts."));
        load();
      })
      .catch(() => setStatus(t("That person can't open what you can in this space, so they can't be your delegate.")));
  return (
    <section aria-label={t("Your agents")} className="start">
      <h2>{t("Your agents")}</h2>
      <ul>
        {roles.map((r) => (
          <li key={`${r.space}/${r.role}`}>
            {t("{agent} for {role} in {space}", { agent: r.agent, role: r.role, space: r.space })}{" "}
            {!r.single ? (
              <span className="meta">{t("The role has another holder, so its head can't run.")}</span>
            ) : (
              <button type="button" onClick={() => act(r.working ? "DELETE" : "PUT", `/v1/me/agents/${encodeURIComponent(r.space)}/${encodeURIComponent(r.role)}`)}>
                {r.working ? t("Stop it working as me") : t("Let the agent work as me")}
              </button>
            )}{" "}
            <AskHandover space={r.space} role={r.role} fetcher={fetcher} />
            {(r.working || r.delegate) && (
              <form
                aria-label={t("Your delegate for {role}", { role: r.role })}
                onSubmit={(e) => {
                  e.preventDefault();
                  void delegate(r, (naming[`${r.space}/${r.role}`] ?? r.delegate ?? "").trim());
                }}
              >
                <label>
                  {t("Who taps for you while you're away")}{" "}
                  {choices[`${r.space}/${r.role}`] ? (
                    <select value={naming[`${r.space}/${r.role}`] ?? r.delegate ?? ""} onChange={(e) => setNaming({ ...naming, [`${r.space}/${r.role}`]: e.target.value })}>
                      <option value="">{t("Choose someone")}</option>
                      {choices[`${r.space}/${r.role}`]!.map((p) => (
                        <option key={p} value={p}>
                          {p}
                        </option>
                      ))}
                    </select>
                  ) : (
                    <input type="email" value={naming[`${r.space}/${r.role}`] ?? r.delegate ?? ""} onChange={(e) => setNaming({ ...naming, [`${r.space}/${r.role}`]: e.target.value })} />
                  )}
                </label>{" "}
                <button type="submit">{t("Name the delegate")}</button>
                {r.delegate && (
                  <button type="button" onClick={() => void delegate(r, "")}>
                    {t("Clear the delegate")}
                  </button>
                )}
              </form>
            )}
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
      {delegated.length > 0 && <h3>{t("Waiting on you as a delegate")}</h3>}
      <ul>
        {delegated.map((a) => (
          <li key={a.id}>
            {a.tool} <span className="meta">· {a.head} · {a.space}</span>{" "}
            <button type="button" onClick={() => act("POST", `/v1/me/acts/${encodeURIComponent(a.id)}/do`, { payload_sha256: a.payload_sha256 })} aria-label={t("Do {tool} for its holder", { tool: a.tool })}>
              {t("Do it")}
            </button>
          </li>
        ))}
      </ul>
      {acts.length > 0 && <h3>{t("Its acts")}</h3>}
      <ul>
        {acts.map((a) => (
          <li key={a.id}>
            {a.tool} <span className="meta">· {a.head} · {t(actStates[a.state] ?? a.state)}{a.receipt ? ` · ${a.receipt}` : ""}</span>
            {a.why && <p className="meta">{a.why}</p>}
            {a.state === "proposed" && (
              <button type="button" onClick={() => act("POST", `/v1/me/acts/${encodeURIComponent(a.id)}/do`, { payload_sha256: a.payload_sha256 })}>
                {t("Do it")}
              </button>
            )}
            {(a.state === "held" || a.state === "proposed") && (
              <button type="button" onClick={() => act("POST", `/v1/me/acts/${encodeURIComponent(a.id)}/stop`)}>
                {t("Stop")}
              </button>
            )}
            {a.state === "ran" && a.undo_until && (
              <button type="button" onClick={() => act("POST", `/v1/me/acts/${encodeURIComponent(a.id)}/undo`)}>
                {t("Undo")}
              </button>
            )}
          </li>
        ))}
      </ul>
      {items.length > 0 && <h3>{t("Waiting on you")}</h3>}
      <ul>
        {items.map((it) => (
          <li key={it.id}>
            {it.title} <span className="meta">· {it.head}</span>
            {it.question && <p>{it.question.text}</p>}
            {it.result && <p className="meta">{it.result.text}</p>}
            {it.question ? (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  void act("POST", `/v1/me/work/${encodeURIComponent(it.id)}/answer`, { text: answers[it.id] ?? "" });
                }}
              >
                <label>
                  {t("Your answer")} <input value={answers[it.id] ?? ""} onChange={(e) => setAnswers({ ...answers, [it.id]: e.target.value })} />
                </label>
                <button type="submit">{t("Answer")}</button>
              </form>
            ) : (
              <button type="button" onClick={() => act("POST", `/v1/me/work/${encodeURIComponent(it.id)}/accept`, {})}>
                {t("Accept")}
              </button>
            )}{" "}
            <button type="button" onClick={() => act("POST", `/v1/me/work/${encodeURIComponent(it.id)}/discard`)}>
              {t("Discard")}
            </button>
          </li>
        ))}
      </ul>
    </section>
  );
}
