import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";

// Drill the company (SB-8601 to SB-8606): a space's drills, run sealed, with their results
// by role; who covers whom; and demand ahead. Every number is a count by role (LAW-44), and
// a drill writes nothing but its own record (LAW-46).

const enc = encodeURIComponent;

interface Scenario {
  name: string;
  title: string;
  from: string;
}

interface RoleResult {
  role: string;
  cases: number;
  done: number;
  stuck: number;
  held: number;
  promises_missed: number;
  climbs_to?: string;
  without_stuck: number;
  without_missed: number;
}

interface Run {
  scenario: Scenario;
  result: { roles: RoleResult[]; findings: { role: string; what: string; fix: string }[]; method: string };
}

interface DrillList {
  built_in: Scenario[];
  drafted: Scenario[];
  confirmed: Scenario[];
  runs: { id: string; title: string; at: string; stuck: number; promises_missed: number; findings: number }[];
}

// DrillsCard is a space's drills for its stewards and operators (SB-8601, SB-8602, SB-8606).
export function DrillsCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<DrillList>();
  const [run, setRun] = useState<Run>();
  const [status, setStatus] = useState<string>();
  const [n, setN] = useState(0);
  const base = `/v1/spaces/${enc(space)}/drills`;
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", base)
      .then((x) => live && Array.isArray(x.built_in) && setD(x as unknown as DrillList))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [base, fetcher, n]);
  if (!d) return null;
  async function start(name: string) {
    try {
      setRun((await call(fetcher, "POST", `${base}/${enc(name)}/run`)) as unknown as Run);
      setStatus(t("The drill ran sealed: nothing was sent, moved or kept but its record."));
      setN((x) => x + 1);
    } catch {
      setStatus(t("The drill couldn't run."));
    }
  }
  async function keep(name: string) {
    try {
      await call(fetcher, "POST", base, { name });
      setStatus(t("Kept. It can run now."));
      setN((x) => x + 1);
    } catch {
      setStatus(t("Only a steward keeps a drill."));
    }
  }
  const runnable = [...d.built_in, ...d.confirmed];
  return (
    <section aria-label={t("Drills")} className="start">
      <h2>{t("Drills")}</h2>
      <ul>
        {runnable.map((s) => (
          <li key={s.name}>
            {s.title}{" "}
            <button type="button" onClick={() => void start(s.name)} aria-label={t("Run the drill {name}", { name: s.title })}>
              {t("Run")}
            </button>
          </li>
        ))}
        {d.drafted.map((s) => (
          <li key={s.name}>
            {s.title} <span className="meta">· {t("drafted from what went wrong")}</span>{" "}
            <button type="button" onClick={() => void keep(s.name)} aria-label={t("Keep the drill {name}", { name: s.title })}>
              {t("Keep")}
            </button>
          </li>
        ))}
      </ul>
      {run && (
        <div role="group" aria-label={t("The drill's result")}>
          <h3>{run.scenario.title}</h3>
          <ul>
            {run.result.roles.map((r) => (
              <li key={r.role}>
                {r.role}{" "}
                <span className="meta">
                  · {t("{stuck} stuck ({without} without the drill), {missed} promises missed, {held} held for a tap", { stuck: r.stuck, without: r.without_stuck, missed: r.promises_missed, held: r.held })}
                  {r.climbs_to && ` · ${t("climbs to {to}", { to: r.climbs_to })}`}
                </span>
              </li>
            ))}
          </ul>
          {run.result.findings.map((f) => (
            <p key={f.role}>
              <strong>{f.role}</strong>: {f.what}. {t("Proposed: {fix}.", { fix: f.fix })}
            </p>
          ))}
          <p className="meta">{run.result.method}</p>
        </div>
      )}
      {d.runs.length > 0 && <h3>{t("Past drills")}</h3>}
      <ul>
        {d.runs.map((r) => (
          <li key={r.id}>
            {r.title} <span className="meta">· {r.at} · {t("{stuck} stuck, {missed} promises missed", { stuck: r.stuck, missed: r.promises_missed })} · {tn(r.findings, "{n} finding", "{n} findings")}</span>
          </li>
        ))}
      </ul>
      {status && <p role="status">{status}</p>}
    </section>
  );
}

interface CoverLine {
  role: string;
  holders: number;
  delegate: boolean;
  agent: boolean;
  reports_to?: string;
  single: boolean;
}

// CoverCard is who covers whom (SB-8603): each role's cover, and the roles one absence stops.
export function CoverCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [lines, setLines] = useState<CoverLine[]>([]);
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${enc(space)}/cover`)
      .then((x) => live && setLines(Array.isArray(x.lines) ? (x.lines as CoverLine[]) : []))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (lines.length === 0) return null;
  return (
    <section aria-label={t("Who covers whom")} className="start">
      <h2>{t("Who covers whom")}</h2>
      <ul>
        {lines.map((l) => (
          <li key={l.role}>
            {l.role}{" "}
            <span className="meta">
              · {tn(l.holders, "{n} holder", "{n} holders")} · {l.delegate ? t("a delegate") : t("no delegate")} · {l.agent ? t("an agent working") : t("no agent working")}
              {l.reports_to && ` · ${t("then {role}", { role: l.reports_to })}`}
            </span>
            {l.single && <p className="overdue">{t("One absence stops this role's work.")}</p>}
          </li>
        ))}
      </ul>
    </section>
  );
}

interface DemandLine {
  role: string;
  weekly_mean: number;
  month_end_rate: number;
  forecast: number[];
  capacity: number;
  over_capacity: boolean;
}

// DemandCard is demand ahead (SB-8605): each role's next four weeks against its hands.
export function DemandCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [d, setD] = useState<{ lines: DemandLine[]; method: string }>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${enc(space)}/demand`)
      .then((x) => live && Array.isArray(x.lines) && setD({ lines: x.lines as DemandLine[], method: String(x.method ?? "") }))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!d || d.lines.every((l) => l.weekly_mean === 0)) return null;
  return (
    <section aria-label={t("Demand ahead")} className="start">
      <h2>{t("Demand ahead")}</h2>
      <ul>
        {d.lines.map((l) => (
          <li key={l.role}>
            {l.role}{" "}
            <span className="meta">
              · {t("next four weeks: {weeks}; a week's hands: {capacity}", { weeks: l.forecast.join(", "), capacity: l.capacity })}
            </span>
            {l.over_capacity && <p className="overdue">{t("More work is coming than this role has hands for.")}</p>}
          </li>
        ))}
      </ul>
      <p className="meta">{d.method}</p>
    </section>
  );
}
