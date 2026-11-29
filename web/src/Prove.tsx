import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { msg, t, tn } from "./i18n";

const statuses: Record<string, string> = { met: msg("met"), partial: msg("partial"), missing: msg("missing") };
const parts: Record<string, string> = {
  "metrics with an owner and a target": msg("metrics with an owner and a target"),
  "goals with key results": msg("goals with key results"),
  "goals that trace to the plan": msg("goals that trace to the plan"),
  "meeting agendas published": msg("meeting agendas published"),
  "issues solved": msg("issues solved"),
  "scheduled procedures started": msg("scheduled procedures started"),
  "roles filled": msg("roles filled"),
  "risks reviewed on time": msg("risks reviewed on time"),
  "controls met": msg("controls met"),
  "health check answered": msg("health check answered"),
};
const setups: Record<string, string> = {
  plan: msg("plan"),
  metrics: msg("metrics"),
  meeting: msg("meeting"),
  roles: msg("roles"),
  procedures: msg("procedures"),
  obligations: msg("obligations"),
  "decision-rights": msg("decision-rights"),
};

// Prove it runs (SB-7101 to SB-7106): a space's controls and how much of its operating
// system ran, on its home; questions to the records, answered by code; and, for its
// stewards, the parts it lacks with a starter for each.

interface Control {
  doc: string;
  title: string;
  period: string;
  status: "met" | "partial" | "missing";
  frameworks?: string[];
  why?: string[];
}

export function ControlsCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ controls: Control[]; hidden: number }>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/controls`)
      .then((x) => live && Array.isArray(x.controls) && setD({ controls: x.controls as Control[], hidden: Number(x.hidden ?? 0) }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!d || (d.controls.length === 0 && d.hidden === 0)) return null;
  return (
    <section aria-label={t("Controls")} className="start">
      <h2>{t("Controls")}</h2>
      <ul>
        {d.controls.map((c) => (
          <li key={c.doc} className={c.status === "met" ? undefined : "overdue"}>
            {c.title}{" "}
            <span className="meta">
              · {t(statuses[c.status] ?? c.status)} · {c.period}
              {c.frameworks && c.frameworks.length > 0 && ` · ${c.frameworks.join(", ")}`}
            </span>
            {c.why && c.why.length > 0 && <p className="meta">{c.why.join("; ")}</p>}
          </li>
        ))}
      </ul>
      {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} control is not shown because you can't open it.", "{n} controls are not shown because you can't open them.")}</p>}
    </section>
  );
}

interface Row {
  space: string;
  parts: { part: string; count: number; total: number; share: number }[];
}

export function OperatingCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [rows, setRows] = useState<Row[]>([]);
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${encodeURIComponent(space)}/operating`)
      .then((x) => live && Array.isArray(x.rows) && setRows(x.rows as Row[]))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (rows.every((r) => r.parts.length === 0)) return null;
  return (
    <section aria-label={t("Is the system running?")} className="start">
      <h2>{t("Is the system running?")}</h2>
      {rows.map((r) => (
        <table key={r.space}>
          <caption>{r.space}</caption>
          <tbody>
            {r.parts.map((p) => (
              <tr key={p.part} className={p.share < 50 ? "overdue" : undefined}>
                <th scope="row">{t(parts[p.part] ?? p.part)}</th>
                <td>{t("{count} of {total}", { count: p.count, total: p.total })}</td>
              </tr>
            ))}
          </tbody>
        </table>
      ))}
    </section>
  );
}

interface Records {
  filter: string;
  columns: string[];
  rows: { cite: string; title: string; space: string; values: Record<string, string> }[];
  hidden: number;
  unknown?: string[];
  by_code: string;
}

export function AskRecords({ fetcher = fetch }: { fetcher?: Fetch }) {
  const [q, setQ] = useState("");
  const [d, setD] = useState<Records>();
  const [err, setErr] = useState<string>();
  async function ask() {
    try {
      setErr(undefined);
      setD((await call(fetcher, "POST", "/v1/records/ask", { question: q.trim() })) as unknown as Records);
    } catch (e) {
      setD(undefined);
      setErr(e instanceof Error ? e.message : String(e));
    }
  }
  return (
    <section aria-label={t("Ask the records")} className="start">
      <h2>{t("Ask the records")}</h2>
      <label>
        {t("A question about vendors, risks, dates, roles or metrics")}
        <input value={q} onChange={(e) => setQ(e.target.value)} />
      </label>
      <button type="button" onClick={() => void ask()} disabled={!q.trim()}>
        {t("Search the records")}
      </button>
      {err && <p role="alert">{err}</p>}
      {d && (
        <div>
          <p className="meta">
            {t("Filter")}: {d.filter} · {d.by_code}
          </p>
          {d.unknown && d.unknown.length > 0 && <p className="refused">{t("No record has {fields}, so the filter may not be what you meant.", { fields: d.unknown.join(", ") })}</p>}
          <table>
            <thead>
              <tr>
                <th scope="col">{t("Record")}</th>
                {d.columns.map((c) => (
                  <th key={c} scope="col">
                    {c}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {d.rows.map((r) => (
                <tr key={r.cite}>
                  <th scope="row">{r.title}</th>
                  {d.columns.map((c) => (
                    <td key={c}>{r.values[c] ?? ""}</td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
          {d.hidden > 0 && <p className="refused">{tn(d.hidden, "{n} record you can't open is not shown.", "{n} records you can't open are not shown.")}</p>}
        </div>
      )}
    </section>
  );
}

export function SetupCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [parts, setParts] = useState<{ part: string; has: boolean }[]>([]);
  const [status, setStatus] = useState<string>();
  const base = `/v1/spaces/${encodeURIComponent(space)}/setup`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", base)
      .then((x) => live && Array.isArray(x.parts) && setParts(x.parts as { part: string; has: boolean }[]))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher]);
  const missing = parts.filter((p) => !p.has);
  if (missing.length === 0) return null;
  async function draft(part: string) {
    try {
      await call(fetcher, "POST", `${base}/${encodeURIComponent(part)}`);
      setStatus(t("Drafted by the brain from what you can open. It waits in your queue to edit and publish."));
    } catch (e) {
      setStatus(e instanceof Error ? e.message : String(e));
    }
  }
  return (
    <section aria-label={t("Get set up")} className="start">
      <h2>{t("Get set up")}</h2>
      <ul>
        {missing.map((p) => (
          <li key={p.part}>
            {t(setups[p.part] ?? p.part)}{" "}
            <button type="button" onClick={() => void draft(p.part)} aria-label={t("Draft {part}", { part: p.part })}>
              {t("Draft it")}
            </button>
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}
