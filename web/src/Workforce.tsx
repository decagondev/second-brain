import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t } from "./i18n";

// One workforce (SB-8903 to SB-8905): every seat, person or agent, counted by role; the roles
// whose knowledge rests on their holders; and a holder's path to learn their role, whose
// progress stays in this browser alone.

const enc = encodeURIComponent;

interface Seat {
  role: string;
  people: number;
  agent?: string;
  empty: boolean;
  over_capacity?: boolean;
  people_requested?: number;
}
interface Plan {
  seats: Seat[];
  people: number;
  agents: number;
  empty: number;
}
interface Risk {
  roles: { role: string; duties: number; rests: number; flag: boolean }[];
}

export function WorkforceCard({ space, fetcher = fetch }: { space: string; fetcher?: Fetch }) {
  const [plan, setPlan] = useState<Plan>();
  const [risk, setRisk] = useState<Risk>();
  const [learn, setLearn] = useState<string>();
  useEffect(() => {
    let live = true;
    const base = `/v1/spaces/${enc(space)}`;
    call(fetcher, "GET", `${base}/workforce`)
      .then((x) => live && Array.isArray(x.seats) && setPlan(x as unknown as Plan))
      .catch(() => undefined);
    call(fetcher, "GET", `${base}/knowledge-risk`)
      .then((x) => live && Array.isArray(x.roles) && setRisk(x as unknown as Risk))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, fetcher]);
  if (!plan || plan.seats.length === 0) return null;
  const flagged = (risk?.roles ?? []).filter((r) => r.flag);
  return (
    <section aria-label={t("The workforce")} className="start">
      <h2>{t("The workforce")}</h2>
      <p className="meta">{t("{people} people, {agents} agents, {empty} empty seats", { people: plan.people, agents: plan.agents, empty: plan.empty })}</p>
      <ul>
        {plan.seats.map((s) => (
          <li key={s.role}>
            <strong>{s.role}</strong>{" "}
            <span className="meta">
              · {t("{n} people", { n: s.people })}
              {s.agent && ` · ${s.agent}`}
              {s.people_requested ? ` · ${t("{n} requested", { n: s.people_requested })}` : ""}
              {s.over_capacity ? ` · ${t("more work than hands")}` : ""}
            </span>{" "}
            <button type="button" onClick={() => setLearn(learn === s.role ? undefined : s.role)} aria-label={t("Learn the role {role}", { role: s.role })}>
              {t("Learn it")}
            </button>
            {learn === s.role && <LearnPath space={space} role={s.role} fetcher={fetcher} />}
          </li>
        ))}
      </ul>
      {flagged.length > 0 && (
        <p className="refused">
          {t("Knowledge rests on one person in: {roles}", { roles: flagged.map((r) => `${r.role} (${r.rests}/${r.duties})`).join(", ") })}
        </p>
      )}
    </section>
  );
}

interface Path {
  parts: { kind: string; title: string; cite?: string }[];
}

const doneKey = (space: string, role: string) => `sb-learn:${space}/${role}`;

function readDone(space: string, role: string): string[] {
  try {
    const v = JSON.parse(localStorage.getItem(doneKey(space, role)) || "[]");
    return Array.isArray(v) ? v : [];
  } catch {
    return [];
  }
}

// LearnPath is a holder's path through their role (SB-8905): ticking a part is kept in this
// browser only; nothing is sent until they choose to tell their manager they finished.
export function LearnPath({ space, role, fetcher = fetch }: { space: string; role: string; fetcher?: Fetch }) {
  const [path, setPath] = useState<Path>();
  const [done, setDone] = useState<string[]>(() => readDone(space, role));
  const [status, setStatus] = useState<string>();
  useEffect(() => {
    let live = true;
    call(fetcher, "GET", `/v1/spaces/${enc(space)}/roles/${enc(role)}/learn`)
      .then((x) => live && Array.isArray(x.parts) && setPath(x as unknown as Path))
      .catch(() => undefined);
    return () => {
      live = false;
    };
  }, [space, role, fetcher]);
  if (!path) return null;
  function tick(title: string) {
    const next = done.includes(title) ? done.filter((d) => d !== title) : [...done, title];
    setDone(next);
    try {
      localStorage.setItem(doneKey(space, role), JSON.stringify(next));
    } catch {
      // a browser that keeps nothing still shows the path
    }
  }
  async function finished() {
    try {
      await call(fetcher, "POST", `/v1/spaces/${enc(space)}/roles/${enc(role)}/learn/finished`);
      setStatus(t("Told: your manager knows you finished."));
    } catch {
      setStatus(t("Couldn't tell them; try again."));
    }
  }
  return (
    <section aria-label={t("Learn the role {role}", { role })} className="start">
      <h2>{t("Learn the role {role}", { role })}</h2>
      <p className="meta">{t("Your progress stays in this browser.")}</p>
      <ul>
        {path.parts.map((p) => (
          <li key={p.kind + p.title}>
            <label>
              <input type="checkbox" checked={done.includes(p.title)} onChange={() => tick(p.title)} /> {p.title}
            </label>
          </li>
        ))}
      </ul>
      <button type="button" onClick={() => void finished()}>
        {t("Tell my manager I finished")}
      </button>
      {status && <p role="status">{status}</p>}
    </section>
  );
}
