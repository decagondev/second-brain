import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";

// Run the week (SB-6603, SB-6605): a space's scorecard on its home, raising an issue, and
// the stewards' issues list, ranked and solved.

export interface MetricRow {
  cite: string;
  title: string;
  url?: string;
  space: string;
  owner: string;
  unit: string;
  target: number;
  points: { period: string; value: number }[];
  latest?: number;
  green?: boolean;
  red_twice?: boolean;
  formula?: string;
  drivers?: { name: string; from: number; to: number; share: number }[];
  drivers_hidden?: number;
  pace?: number;
  off_pace?: boolean;
  usual?: number[];
  out_of_range?: boolean;
}

interface Scorecard {
  space: string;
  metrics: MetricRow[];
  hidden: number;
  problems: { cite: string; title: string; reasons: string[] }[];
  that_week?: { note: string; items: { title: string; cite: string }[]; hidden: number };
  methods?: Record<string, string>;
}

// Signals are a row's computed signals, each with how it was worked out (SB-6905, SB-6906).
function Signals({ m, methods }: { m: MetricRow; methods?: Record<string, string> }) {
  const lines: { text: string; how?: string }[] = [];
  if (m.pace !== undefined && m.off_pace) lines.push({ text: t("On pace for {value} by the quarter's end", { value: String(m.pace) }), how: methods?.pace });
  if (m.out_of_range && m.usual?.length === 2) lines.push({ text: t("Outside its usual range of {lo} to {hi}", { lo: String(m.usual[0]), hi: String(m.usual[1]) }), how: methods?.usual });
  if (m.drivers && m.drivers.length > 0)
    lines.push({ text: t("Moved most by {drivers}", { drivers: m.drivers.map((d) => `${d.name} (${Math.round(d.share * 100)}%)`).join(", ") }), how: methods?.drivers });
  if ((m.drivers_hidden ?? 0) > 0) lines.push({ text: tn(m.drivers_hidden ?? 0, "{n} driver you can't open, so no shares are worked out", "{n} drivers you can't open, so no shares are worked out") });
  if (lines.length === 0) return null;
  return (
    <ul className="meta">
      {lines.map((l) => (
        <li key={l.text} title={l.how}>
          {l.text}
        </li>
      ))}
    </ul>
  );
}

// Scorecard: each metric's newest value against its target, and its last weeks (SB-6603).
export function ScorecardCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<Scorecard>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/scorecard`)
      .then(
        (x) =>
          live &&
          Array.isArray(x.metrics) &&
          setD({
            space,
            metrics: x.metrics as MetricRow[],
            hidden: Number(x.hidden ?? 0),
            problems: Array.isArray(x.problems) ? (x.problems as Scorecard["problems"]) : [],
            that_week: x.that_week as Scorecard["that_week"],
            methods: x.methods as Scorecard["methods"],
          }),
      )
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!d || (d.metrics.length === 0 && d.hidden === 0 && d.problems.length === 0)) return null;
  return (
    <section aria-label={t("Scorecard")} className="start">
      <h2>{t("Scorecard")}</h2>
      {d.metrics.length > 0 && (
        <table>
          <thead>
            <tr>
              <th scope="col">{t("Metric")}</th>
              <th scope="col">{t("Latest")}</th>
              <th scope="col">{t("Target")}</th>
              <th scope="col">{t("Owner")}</th>
            </tr>
          </thead>
          <tbody>
            {d.metrics.map((m) => (
              <tr key={m.cite} className={m.green === false ? "overdue" : undefined}>
                <th scope="row">
                  {m.url ? (
                    <a href={m.url} target="_blank" rel="noopener noreferrer">
                      {m.title}
                    </a>
                  ) : (
                    m.title
                  )}
                  {m.space !== space && <span className="meta"> · {m.space}</span>}
                </th>
                <td>
                  {m.latest === undefined ? t("No value yet") : `${m.latest} ${m.unit}`}
                  {m.green === false && <span className="meta"> · {t(m.red_twice ? "Off target two periods running" : "Off target")}</span>}
                  {m.green === true && <span className="meta"> · {t("On target")}</span>}
                  <Signals m={m} methods={d.methods} />
                </td>
                <td>{m.target}</td>
                <td>{m.owner}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {d.that_week && (d.that_week.items.length > 0 || d.that_week.hidden > 0) && (
        <div>
          <h3>{t("That week")}</h3>
          <p className="meta">{d.that_week.note}</p>
          <ul>
            {d.that_week.items.map((i) => (
              <li key={i.cite}>{i.title}</li>
            ))}
          </ul>
          {d.that_week.hidden > 0 && <p className="refused">{tn(d.that_week.hidden, "and {n} you can't open", "and {n} you can't open")}</p>}
        </div>
      )}
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} metric is not shown because you can't open it or what it is counted from.", "{n} metrics are not shown because you can't open them or what they are counted from.")}</p>}
      {d.problems.length > 0 && (
        <div>
          <h3>{t("Your metrics that need fixing")}</h3>
          <ul>
            {d.problems.map((p) => (
              <li key={p.cite}>
                {p.title}: <span className="meta">{p.reasons.join("; ")}</span>
              </li>
            ))}
          </ul>
        </div>
      )}
      {d.metrics.length > 0 && (
        <p>
          <a href={`/v1/spaces/${encodeURIComponent(space)}/scorecard?format=csv`} download>
            {t("Download the scorecard")}
          </a>
        </p>
      )}
    </section>
  );
}

// Raise an issue: any member adds one to the space's issues list (SB-6605).
export function RaiseIssue({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [text, setText] = useState("");
  const [status, setStatus] = useState<string>();
  async function send() {
    try {
      await call(fetcher, "POST", `/v1/spaces/${encodeURIComponent(space)}/issues`, { text: text.trim() });
      setText("");
      setStatus(t("Raised. The space's stewards will see it on the issues list."));
    } catch {
      setStatus(t("The issue couldn't be raised."));
    }
  }
  return (
    <section aria-label={t("Raise an issue")} className="start">
      <h2>{t("Raise an issue")}</h2>
      <form
        onSubmit={(e) => {
          e.preventDefault();
          if (text.trim()) void send();
        }}
      >
        <label>
          {t("What's in the way?")} <textarea value={text} onChange={(e) => setText(e.target.value)} maxLength={4000} />
        </label>
        <button type="submit" disabled={!text.trim()}>
          {t("Raise issue")}
        </button>
      </form>
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface Issue {
  id: string;
  text: string;
  rank?: number;
  raised: boolean;
  proposed?: { decision?: string };
  solved?: { decision?: string };
}

// The issues list, for the space's stewards: rank, and mark solved with a decision (SB-6605).
export function IssuesCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ open: Issue[]; solved: Issue[] }>();
  const [decision, setDecision] = useState<Record<string, string>>({});
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}/issues`;
  async function load() {
    try {
      const x = await call(fetcher, "GET", base);
      setD(Array.isArray(x.open) ? { open: x.open as Issue[], solved: Array.isArray(x.solved) ? (x.solved as Issue[]) : [] } : undefined);
    } catch {
      setD(undefined);
    }
  }
  useEffect(() => {
    void load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [space, fetcher]);
  async function change(id: string, body: Record<string, unknown>) {
    try {
      await call(fetcher, "PUT", `${base}/${encodeURIComponent(id)}`, body);
      setStatus(t("Saved."));
      await load();
    } catch (e) {
      setStatus(e instanceof Error && e.message ? e.message : t("The issue couldn't be changed."));
    }
  }
  if (!d || (d.open.length === 0 && d.solved.length === 0)) return null;
  return (
    <section aria-label={t("Issues")} className="start">
      <h2>{t("Issues")}</h2>
      <ol>
        {d.open.map((i, n) => (
          <li key={i.id}>
            {i.text}
            {!i.raised && <span className="meta"> · {t("proposed by the brain")}</span>}
            {i.proposed && <span className="meta"> · {t("a meeting says this was solved")}</span>}{" "}
            <button type="button" onClick={() => void change(i.id, { rank: n + 1 > 1 ? n : 1 })} aria-label={t("Move {issue} up", { issue: i.text })}>
              {t("Up")}
            </button>{" "}
            <label>
              {t("Decision that solved it")}{" "}
              <input value={decision[i.id] ?? i.proposed?.decision ?? ""} onChange={(e) => setDecision((x) => ({ ...x, [i.id]: e.target.value }))} />
            </label>{" "}
            <button type="button" disabled={!(decision[i.id] ?? i.proposed?.decision)} onClick={() => void change(i.id, { solved: true, decision: decision[i.id] ?? i.proposed?.decision })}>
              {t("Mark solved")}
            </button>
          </li>
        ))}
      </ol>
      {d.solved.length > 0 && <p className="meta">{tn(d.solved.length, "{n} solved in the last 4 weeks", "{n} solved in the last 4 weeks")}</p>}
      {status && <p role="status">{status}</p>}
    </section>
  );
}
