import { useEffect, useState } from "react";
import type { Fetch } from "./api";
import { call } from "./Steward";
import { t, tn } from "./i18n";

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
}

function RoleList({ roles, onAsk }: { roles: Role[]; onAsk: (r: Role) => void }) {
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
          </button>
          {r.responsibilities && r.responsibilities.length > 0 && (
            <ul aria-label={t("What {role} is responsible for", { role: r.title })}>
              {r.responsibilities.map((x) => (
                <li key={x}>{x}</li>
              ))}
            </ul>
          )}
          {r.under && r.under.length > 0 && <RoleList roles={r.under} onAsk={onAsk} />}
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
      <RoleList roles={d.roles} onAsk={setAsking} />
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
